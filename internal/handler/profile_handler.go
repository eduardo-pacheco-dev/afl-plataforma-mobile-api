package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"afl-plataforma-mobile-api/internal/dto"
	"afl-plataforma-mobile-api/internal/models"
	"afl-plataforma-mobile-api/internal/repository"

	"github.com/gin-gonic/gin"
)

type ProfileRepository interface {
	Create(profile *models.Profile) error
	FindByUserID(userID uint) (*models.Profile, error)
	ExistsByUserID(userID uint) (bool, error)
	Update(profile *models.Profile) error
	DeleteByUserID(userID uint) error
}

type ProfileHandler struct {
	profiles ProfileRepository
}

func NewProfileHandler(profiles ProfileRepository) *ProfileHandler {
	return &ProfileHandler{profiles: profiles}
}

const invalidBirthDateMessage = "campo 'birth_date' deve estar no formato YYYY-MM-DD"

// normalizeProfileFields normaliza os campos e retorna uma mensagem de validação, se houver.
func normalizeProfileFields(phone, document, birthDate, avatarURL, bio, street, number, complement, neighborhood, city, state, zipCode string) (models.Profile, string) {
	p := models.Profile{
		Phone:        strings.TrimSpace(phone),
		Document:     strings.TrimSpace(document),
		BirthDate:    strings.TrimSpace(birthDate),
		AvatarURL:    strings.TrimSpace(avatarURL),
		Bio:          strings.TrimSpace(bio),
		Street:       strings.TrimSpace(street),
		Number:       strings.TrimSpace(number),
		Complement:   strings.TrimSpace(complement),
		Neighborhood: strings.TrimSpace(neighborhood),
		City:         strings.TrimSpace(city),
		State:        strings.ToUpper(strings.TrimSpace(state)),
		ZipCode:      strings.TrimSpace(zipCode),
	}

	if p.BirthDate != "" {
		if _, err := time.Parse("2006-01-02", p.BirthDate); err != nil {
			return p, invalidBirthDateMessage
		}
	}
	if len([]rune(p.State)) > 2 {
		return p, "campo 'state' deve ter no máximo 2 caracteres"
	}
	if len([]rune(p.ZipCode)) > 10 {
		return p, "campo 'zip_code' deve ter no máximo 10 caracteres"
	}
	return p, ""
}

// Create godoc
// @Summary      Cria o perfil do usuário autenticado
// @Description  Cria o perfil (dados complementares) do usuário autenticado. Cada usuário possui no máximo um perfil.
// @Tags         Profiles
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body dto.CreateProfileRequest true "Dados do perfil"
// @Success      201 {object} dto.ProfileResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      409 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /profiles/me [post]
func (h *ProfileHandler) Create(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Success: false, Message: "usuário não autenticado"})
		return
	}

	var req dto.CreateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: validationMessage(err)})
		return
	}

	profile, msg := normalizeProfileFields(
		req.Phone, req.Document, req.BirthDate, req.AvatarURL, req.Bio,
		req.Street, req.Number, req.Complement, req.Neighborhood, req.City, req.State, req.ZipCode,
	)
	if msg != "" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: msg})
		return
	}

	exists, err := h.profiles.ExistsByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao verificar perfil"})
		return
	}
	if exists {
		c.JSON(http.StatusConflict, dto.ErrorResponse{Success: false, Message: "perfil já cadastrado"})
		return
	}

	profile.UserID = userID
	if err := h.profiles.Create(&profile); err != nil {
		if isDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, dto.ErrorResponse{Success: false, Message: "perfil já cadastrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao criar perfil"})
		return
	}

	c.JSON(http.StatusCreated, dto.ProfileResponse{
		Success: true,
		Message: "Perfil criado com sucesso",
		Data:    dto.ProfileToData(&profile),
	})
}

// Get godoc
// @Summary      Retorna o perfil do usuário autenticado
// @Tags         Profiles
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} dto.ProfileResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /profiles/me [get]
func (h *ProfileHandler) Get(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Success: false, Message: "usuário não autenticado"})
		return
	}

	profile, err := h.profiles.FindByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrProfileNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "perfil não encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao buscar perfil"})
		return
	}

	c.JSON(http.StatusOK, dto.ProfileResponse{
		Success: true,
		Message: "Perfil carregado com sucesso",
		Data:    dto.ProfileToData(profile),
	})
}

// Update godoc
// @Summary      Atualiza o perfil do usuário autenticado
// @Tags         Profiles
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body dto.UpdateProfileRequest true "Dados do perfil"
// @Success      200 {object} dto.ProfileResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /profiles/me [put]
func (h *ProfileHandler) Update(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Success: false, Message: "usuário não autenticado"})
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: validationMessage(err)})
		return
	}

	normalized, msg := normalizeProfileFields(
		req.Phone, req.Document, req.BirthDate, req.AvatarURL, req.Bio,
		req.Street, req.Number, req.Complement, req.Neighborhood, req.City, req.State, req.ZipCode,
	)
	if msg != "" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: msg})
		return
	}

	profile, err := h.profiles.FindByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrProfileNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "perfil não encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao buscar perfil"})
		return
	}

	profile.Phone = normalized.Phone
	profile.Document = normalized.Document
	profile.BirthDate = normalized.BirthDate
	profile.AvatarURL = normalized.AvatarURL
	profile.Bio = normalized.Bio
	profile.Street = normalized.Street
	profile.Number = normalized.Number
	profile.Complement = normalized.Complement
	profile.Neighborhood = normalized.Neighborhood
	profile.City = normalized.City
	profile.State = normalized.State
	profile.ZipCode = normalized.ZipCode

	if err := h.profiles.Update(profile); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao atualizar perfil"})
		return
	}

	c.JSON(http.StatusOK, dto.ProfileResponse{
		Success: true,
		Message: "Perfil atualizado com sucesso",
		Data:    dto.ProfileToData(profile),
	})
}

// Delete godoc
// @Summary      Remove o perfil do usuário autenticado
// @Tags         Profiles
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} dto.MessageResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /profiles/me [delete]
func (h *ProfileHandler) Delete(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Success: false, Message: "usuário não autenticado"})
		return
	}

	if err := h.profiles.DeleteByUserID(userID); err != nil {
		if errors.Is(err, repository.ErrProfileNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "perfil não encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao remover perfil"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Success: true, Message: "Perfil removido com sucesso"})
}
