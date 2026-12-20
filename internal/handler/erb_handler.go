package handler

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"afl-plataforma-mobile-api/internal/dto"
	"afl-plataforma-mobile-api/internal/models"
	"afl-plataforma-mobile-api/internal/repository"

	"github.com/gin-gonic/gin"
)

type ERBRepository interface {
	Create(erb *models.ERB) error
	FindByID(id uint) (*models.ERB, error)
	Update(erb *models.ERB) error
	Delete(id uint) error
	ListCodesByUF(uf string) ([]string, error)
	List(filter repository.ERBListFilter) ([]models.ERB, int64, error)
}

type ERBHandler struct {
	erbs ERBRepository
}

func NewERBHandler(erbs ERBRepository) *ERBHandler {
	return &ERBHandler{erbs: erbs}
}

const erbCodeMaxRetries = 5

var validTechnologies = map[string]bool{"2G": true, "3G": true, "4G": true, "5G": true}

var validUFs = map[string]bool{
	"AC": true, "AL": true, "AP": true, "AM": true, "BA": true, "CE": true, "DF": true,
	"ES": true, "GO": true, "MA": true, "MT": true, "MS": true, "MG": true, "PA": true,
	"PB": true, "PR": true, "PE": true, "PI": true, "RJ": true, "RN": true, "RS": true,
	"RO": true, "RR": true, "SC": true, "SP": true, "SE": true, "TO": true,
}

// normalizeERBStatus aceita os valores canônicos e também os nomes usados pelo app mobile.
func normalizeERBStatus(status string) (string, bool) {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "":
		return "", true
	case "ACTIVE", "ATIVA":
		return models.ERBStatusActive, true
	case "MAINTENANCE", "MANUTENCAO", "MANUTENÇÃO":
		return models.ERBStatusMaintenance, true
	case "INACTIVE", "INATIVA":
		return models.ERBStatusInactive, true
	case "PLANNED", "PLANEJADA":
		return models.ERBStatusPlanned, true
	default:
		return "", false
	}
}

const invalidERBStatusMessage = "campo 'status' deve ser um de: active, maintenance, inactive, planned"

func normalizeTechnologies(technologies []string) ([]string, string) {
	if len(technologies) == 0 {
		return nil, "campo 'technologies' deve conter ao menos uma tecnologia"
	}
	seen := make(map[string]bool, len(technologies))
	result := make([]string, 0, len(technologies))
	for _, technology := range technologies {
		value := strings.ToUpper(strings.TrimSpace(technology))
		if !validTechnologies[value] {
			return nil, "campo 'technologies' deve conter apenas: 2G, 3G, 4G, 5G"
		}
		if !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	sort.Strings(result)
	return result, ""
}

// nextERBCode gera o próximo código no formato ERB-UF-0000, sequencial por UF.
func nextERBCode(uf string, existingCodes []string) string {
	state := strings.ToUpper(strings.TrimSpace(uf))
	if state == "" {
		state = "BR"
	}
	prefix := "ERB-" + state + "-"
	highest := 0
	for _, code := range existingCodes {
		if !strings.HasPrefix(code, prefix) {
			continue
		}
		if n, err := strconv.Atoi(strings.TrimPrefix(code, prefix)); err == nil && n > highest {
			highest = n
		}
	}
	return fmt.Sprintf("%s%04d", prefix, highest+1)
}

func normalizeERBRequest(siteID, endID, operatorName, status, municipality, uf, address, notes string, technologies []string) (*models.ERB, string) {
	normalizedStatus, statusOK := normalizeERBStatus(status)
	if !statusOK {
		return nil, invalidERBStatusMessage
	}
	normalizedTechnologies, techMsg := normalizeTechnologies(technologies)
	if techMsg != "" {
		return nil, techMsg
	}

	normalizedUF := strings.ToUpper(strings.TrimSpace(uf))
	if !validUFs[normalizedUF] {
		return nil, "campo 'uf' deve ser uma UF válida (ex.: SP)"
	}

	return &models.ERB{
		SiteID:       strings.TrimSpace(siteID),
		EndID:        strings.ToUpper(strings.TrimSpace(endID)),
		OperatorName: strings.TrimSpace(operatorName),
		Technologies: normalizedTechnologies,
		Status:       normalizedStatus,
		Municipality: strings.TrimSpace(municipality),
		UF:           normalizedUF,
		Address:      strings.TrimSpace(address),
		Notes:        strings.TrimSpace(notes),
	}, ""
}

func applyCoordinates(erb *models.ERB, latitude, longitude *float64) {
	erb.Latitude = latitude
	erb.Longitude = longitude
}

// Create godoc
// @Summary      Cadastra uma ERB
// @Description  Cria uma nova Estação Rádio Base. O código (code) é gerado automaticamente no formato ERB-UF-0000, sequencial por UF.
// @Tags         ERBs
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body dto.CreateERBRequest true "Dados da ERB"
// @Success      201 {object} dto.ERBResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /erbs [post]
func (h *ERBHandler) Create(c *gin.Context) {
	var req dto.CreateERBRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: validationMessage(err)})
		return
	}

	erb, msg := normalizeERBRequest(
		req.SiteID, req.EndID, req.OperatorName, req.Status, req.Municipality, req.UF, req.Address, req.Notes, req.Technologies,
	)
	if msg != "" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: msg})
		return
	}
	if erb.Status == "" {
		erb.Status = models.ERBStatusActive
	}
	applyCoordinates(erb, req.Latitude, req.Longitude)

	created := false
	for attempt := 0; attempt < erbCodeMaxRetries; attempt++ {
		codes, err := h.erbs.ListCodesByUF(erb.UF)
		if err != nil {
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao gerar código da ERB"})
			return
		}
		erb.ID = 0
		erb.Code = nextERBCode(erb.UF, codes)

		if err := h.erbs.Create(erb); err != nil {
			if isDuplicateKeyError(err) {
				continue
			}
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao criar ERB"})
			return
		}
		created = true
		break
	}

	if !created {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "não foi possível gerar um código único para a ERB"})
		return
	}

	c.JSON(http.StatusCreated, dto.ERBResponse{
		Success: true,
		Message: "ERB criada com sucesso",
		Data:    dto.ERBToData(erb),
	})
}

// List godoc
// @Summary      Lista ERBs
// @Description  Lista ERBs cadastradas com paginação, busca textual e filtros por status, UF e tecnologia.
// @Tags         ERBs
// @Produce      json
// @Security     BearerAuth
// @Param        page       query int false "Página" default(1) minimum(1)
// @Param        limit      query int false "Itens por página" default(10) minimum(1) maximum(100)
// @Param        q          query string false "Busca por código, Site ID, End ID, operadora, município ou UF"
// @Param        status     query string false "Filtra por status" Enums(active, maintenance, inactive, planned)
// @Param        uf         query string false "Filtra por UF" example(SP)
// @Param        technology query string false "Filtra por tecnologia" Enums(2G, 3G, 4G, 5G)
// @Success      200 {object} dto.ERBsResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /erbs [get]
func (h *ERBHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	status, statusOK := normalizeERBStatus(c.Query("status"))
	if !statusOK {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: invalidERBStatusMessage})
		return
	}

	uf := strings.ToUpper(strings.TrimSpace(c.Query("uf")))
	if uf != "" && !validUFs[uf] {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: "campo 'uf' deve ser uma UF válida (ex.: SP)"})
		return
	}

	technology := strings.ToUpper(strings.TrimSpace(c.Query("technology")))
	if technology != "" && !validTechnologies[technology] {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: "campo 'technology' deve ser um de: 2G, 3G, 4G, 5G"})
		return
	}

	erbs, total, err := h.erbs.List(repository.ERBListFilter{
		Page:       page,
		Limit:      limit,
		Query:      strings.TrimSpace(c.Query("q")),
		Status:     status,
		UF:         uf,
		Technology: technology,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao listar ERBs"})
		return
	}

	c.JSON(http.StatusOK, dto.ERBsResponse{
		Success: true,
		Message: "ERBs listadas com sucesso",
		Data:    dto.ERBsToData(erbs),
		Meta:    dto.Pagination{Page: page, Limit: limit, Total: total},
	})
}

// Get godoc
// @Summary      Busca uma ERB por ID
// @Tags         ERBs
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID da ERB"
// @Success      200 {object} dto.ERBResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Router       /erbs/{id} [get]
func (h *ERBHandler) Get(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	erb, err := h.erbs.FindByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrERBNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "ERB não encontrada"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao buscar ERB"})
		return
	}

	c.JSON(http.StatusOK, dto.ERBResponse{
		Success: true,
		Message: "ERB carregada com sucesso",
		Data:    dto.ERBToData(erb),
	})
}

// Update godoc
// @Summary      Atualiza uma ERB
// @Description  Atualiza os dados de uma ERB. O código (code) é gerado na criação e não pode ser alterado.
// @Tags         ERBs
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID da ERB"
// @Param        request body dto.UpdateERBRequest true "Dados da ERB"
// @Success      200 {object} dto.ERBResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /erbs/{id} [put]
func (h *ERBHandler) Update(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var req dto.UpdateERBRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: validationMessage(err)})
		return
	}

	normalized, msg := normalizeERBRequest(
		req.SiteID, req.EndID, req.OperatorName, req.Status, req.Municipality, req.UF, req.Address, req.Notes, req.Technologies,
	)
	if msg != "" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: msg})
		return
	}

	erb, err := h.erbs.FindByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrERBNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "ERB não encontrada"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao buscar ERB"})
		return
	}

	erb.SiteID = normalized.SiteID
	erb.EndID = normalized.EndID
	erb.OperatorName = normalized.OperatorName
	erb.Technologies = normalized.Technologies
	if normalized.Status != "" {
		erb.Status = normalized.Status
	}
	erb.Municipality = normalized.Municipality
	erb.UF = normalized.UF
	if req.Latitude != nil {
		erb.Latitude = req.Latitude
	}
	if req.Longitude != nil {
		erb.Longitude = req.Longitude
	}
	erb.Address = normalized.Address
	erb.Notes = normalized.Notes

	if err := h.erbs.Update(erb); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao atualizar ERB"})
		return
	}

	c.JSON(http.StatusOK, dto.ERBResponse{
		Success: true,
		Message: "ERB atualizada com sucesso",
		Data:    dto.ERBToData(erb),
	})
}

// Delete godoc
// @Summary      Remove uma ERB
// @Tags         ERBs
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID da ERB"
// @Success      200 {object} dto.MessageResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /erbs/{id} [delete]
func (h *ERBHandler) Delete(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	if err := h.erbs.Delete(id); err != nil {
		if errors.Is(err, repository.ErrERBNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "ERB não encontrada"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao remover ERB"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Success: true, Message: "ERB removida com sucesso"})
}

func parseIDParam(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: "id inválido"})
		return 0, false
	}
	return uint(id), true
}
