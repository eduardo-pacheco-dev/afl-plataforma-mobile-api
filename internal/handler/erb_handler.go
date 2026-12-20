package handler

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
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
	ExistsByCode(code string) (bool, error)
	Update(erb *models.ERB) error
	Delete(id uint) error
	List(page, limit int) ([]models.ERB, int64, error)
}

type ERBHandler struct {
	erbs ERBRepository
}

func NewERBHandler(erbs ERBRepository) *ERBHandler {
	return &ERBHandler{erbs: erbs}
}

const (
	erbCodePrefix     = "ERB-"
	erbCodeMaxRetries = 5
)

var validTechnologies = map[string]bool{"2G": true, "3G": true, "4G": true, "5G": true}
var validStatuses = map[string]bool{"active": true, "inactive": true, "maintenance": true}

// generateERBCode gera um código único no formato ERB-XXXXXXXX (8 caracteres hexadecimais).
func generateERBCode() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return erbCodePrefix + strings.ToUpper(hex.EncodeToString(b)), nil
}

func normalizeERBFields(siteID, endID, name, operator, technology, status, address, city, state string) (string, string, string, string, string, string, string, string, string) {
	return strings.TrimSpace(siteID),
		strings.TrimSpace(endID),
		strings.TrimSpace(name),
		strings.TrimSpace(operator),
		strings.ToUpper(strings.TrimSpace(technology)),
		strings.ToLower(strings.TrimSpace(status)),
		strings.TrimSpace(address),
		strings.TrimSpace(city),
		strings.ToUpper(strings.TrimSpace(state))
}

func validateERBFields(technology, status, state string) string {
	if !validTechnologies[technology] {
		return "campo 'technology' deve ser um de: 2G, 3G, 4G, 5G"
	}
	if status != "" && !validStatuses[status] {
		return "campo 'status' deve ser um de: active, inactive, maintenance"
	}
	if len([]rune(state)) > 2 {
		return "campo 'state' deve ter no máximo 2 caracteres"
	}
	return ""
}

// Create godoc
// @Summary      Cadastra uma ERB
// @Description  Cria uma nova Estação Rádio Base. O código (code) é gerado automaticamente pela API no formato ERB-XXXXXXXX.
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

	siteID, endID, name, operator, technology, status, address, city, state := normalizeERBFields(
		req.SiteID, req.EndID, req.Name, req.Operator, req.Technology, req.Status, req.Address, req.City, req.State,
	)
	if status == "" {
		status = "active"
	}
	if msg := validateERBFields(technology, status, state); msg != "" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: msg})
		return
	}

	erb := &models.ERB{
		SiteID:     siteID,
		EndID:      endID,
		Name:       name,
		Operator:   operator,
		Technology: technology,
		Latitude:   *req.Latitude,
		Longitude:  *req.Longitude,
		Address:    address,
		City:       city,
		State:      state,
		Status:     status,
	}

	created := false
	for attempt := 0; attempt < erbCodeMaxRetries; attempt++ {
		code, err := generateERBCode()
		if err != nil {
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao gerar código da ERB"})
			return
		}

		exists, err := h.erbs.ExistsByCode(code)
		if err != nil {
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao verificar código da ERB"})
			return
		}
		if exists {
			continue
		}

		erb.ID = 0
		erb.Code = code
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
// @Description  Lista ERBs cadastradas com paginação.
// @Tags         ERBs
// @Produce      json
// @Security     BearerAuth
// @Param        page  query int false "Página" default(1) minimum(1)
// @Param        limit query int false "Itens por página" default(10) minimum(1) maximum(100)
// @Success      200 {object} dto.ERBsResponse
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

	erbs, total, err := h.erbs.List(page, limit)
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
// @Description  Atualiza os dados de uma ERB. O código (code) é gerado automaticamente e não pode ser alterado.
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

	siteID, endID, name, operator, technology, status, address, city, state := normalizeERBFields(
		req.SiteID, req.EndID, req.Name, req.Operator, req.Technology, req.Status, req.Address, req.City, req.State,
	)
	if msg := validateERBFields(technology, status, state); msg != "" {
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

	erb.SiteID = siteID
	erb.EndID = endID
	erb.Name = name
	erb.Operator = operator
	erb.Technology = technology
	erb.Latitude = *req.Latitude
	erb.Longitude = *req.Longitude
	erb.Address = address
	erb.City = city
	erb.State = state
	if status != "" {
		erb.Status = status
	}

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
