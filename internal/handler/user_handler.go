package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"afl-plataforma-mobile-api/internal/dto"
	"afl-plataforma-mobile-api/internal/models"
	"afl-plataforma-mobile-api/internal/repository"
	"afl-plataforma-mobile-api/internal/utils"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	users UserRepository
}

func NewUserHandler(users UserRepository) *UserHandler {
	return &UserHandler{users: users}
}

// Me godoc
// @Summary      Dados do usuário autenticado
// @Tags         Users
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} dto.UserResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Router       /users/me [get]
func (h *UserHandler) Me(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Success: false, Message: "usuário não autenticado"})
		return
	}

	user, err := h.users.FindByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "usuário não encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao buscar usuário"})
		return
	}

	c.JSON(http.StatusOK, dto.UserResponse{
		Success: true,
		Message: "Usuário carregado com sucesso",
		Data:    dto.UserToData(user),
	})
}

// UpdateMe godoc
// @Summary      Atualiza dados do usuário autenticado
// @Tags         Users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body dto.UpdateUserRequest true "Dados a atualizar"
// @Success      200 {object} dto.UserResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      409 {object} dto.ErrorResponse
// @Router       /users/me [put]
func (h *UserHandler) UpdateMe(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Success: false, Message: "usuário não autenticado"})
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: validationMessage(err)})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = normalizeEmail(req.Email)
	if !isValidEmail(req.Email) {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: invalidEmailMessage})
		return
	}

	user, err := h.users.FindByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "usuário não encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao buscar usuário"})
		return
	}

	if req.Email != user.Email {
		exists, err := h.users.ExistsByEmail(req.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao verificar e-mail"})
			return
		}
		if exists {
			c.JSON(http.StatusConflict, dto.ErrorResponse{Success: false, Message: "e-mail já cadastrado"})
			return
		}
	}

	user.Name = req.Name
	user.Email = req.Email
	if err := h.users.Update(user); err != nil {
		if isDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, dto.ErrorResponse{Success: false, Message: "e-mail já cadastrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao atualizar usuário"})
		return
	}

	c.JSON(http.StatusOK, dto.UserResponse{
		Success: true,
		Message: "Usuário atualizado com sucesso",
		Data:    dto.UserToData(user),
	})
}

// ChangePassword godoc
// @Summary      Altera a senha do usuário autenticado
// @Tags         Users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body dto.ChangePasswordRequest true "Senha atual e nova senha"
// @Success      200 {object} dto.MessageResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Router       /users/me/password [put]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Success: false, Message: "usuário não autenticado"})
		return
	}

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: validationMessage(err)})
		return
	}

	user, err := h.users.FindByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "usuário não encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao buscar usuário"})
		return
	}

	if !utils.CheckPassword(user.Password, req.CurrentPassword) {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Success: false, Message: "senha atual incorreta"})
		return
	}
	if req.CurrentPassword == req.NewPassword {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: "a nova senha deve ser diferente da atual"})
		return
	}

	hashed, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao processar senha"})
		return
	}

	user.Password = hashed
	if err := h.users.Update(user); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao atualizar senha"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Success: true, Message: "Senha alterada com sucesso"})
}

var validUserStatuses = map[string]bool{
	models.UserStatusPending:  true,
	models.UserStatusActive:   true,
	models.UserStatusRejected: true,
}

// List godoc
// @Summary      Lista usuários
// @Description  Lista usuários cadastrados com paginação e filtro opcional por status.
// @Tags         Users
// @Produce      json
// @Security     BearerAuth
// @Param        page   query int false "Página" default(1) minimum(1)
// @Param        limit  query int false "Itens por página" default(10) minimum(1) maximum(100)
// @Param        status query string false "Filtra por status" Enums(pending, active, rejected)
// @Success      200 {object} dto.UsersResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /users [get]
func (h *UserHandler) List(c *gin.Context) {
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

	status := strings.ToLower(strings.TrimSpace(c.Query("status")))
	if status != "" && !validUserStatuses[status] {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: "campo 'status' deve ser um de: pending, active, rejected"})
		return
	}

	users, total, err := h.users.List(page, limit, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao listar usuários"})
		return
	}

	c.JSON(http.StatusOK, dto.UsersResponse{
		Success: true,
		Message: "Usuários listados com sucesso",
		Data:    dto.UsersToData(users),
		Meta:    dto.Pagination{Page: page, Limit: limit, Total: total},
	})
}

// Approve godoc
// @Summary      Aprova um usuário
// @Description  Define o status do usuário como active, liberando o login. Apenas administradores.
// @Tags         Users
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do usuário"
// @Success      200 {object} dto.UserResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      403 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /users/{id}/approve [put]
func (h *UserHandler) Approve(c *gin.Context) {
	h.setStatus(c, models.UserStatusActive, "Usuário aprovado com sucesso")
}

// Reject godoc
// @Summary      Rejeita um usuário
// @Description  Define o status do usuário como rejected, bloqueando o login. Apenas administradores.
// @Tags         Users
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do usuário"
// @Success      200 {object} dto.UserResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      403 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /users/{id}/reject [put]
func (h *UserHandler) Reject(c *gin.Context) {
	h.setStatus(c, models.UserStatusRejected, "Usuário rejeitado com sucesso")
}

func (h *UserHandler) setStatus(c *gin.Context, status, message string) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	user, err := h.users.FindByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "usuário não encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao buscar usuário"})
		return
	}

	if status == models.UserStatusRejected && user.Role == models.UserRoleAdmin {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: "não é possível rejeitar um administrador"})
		return
	}

	user.Status = status
	if err := h.users.Update(user); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao atualizar usuário"})
		return
	}

	c.JSON(http.StatusOK, dto.UserResponse{
		Success: true,
		Message: message,
		Data:    dto.UserToData(user),
	})
}
