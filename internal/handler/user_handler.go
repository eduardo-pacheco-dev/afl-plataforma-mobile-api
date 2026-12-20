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
// @Summary      Dados do usuÃ¡rio autenticado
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
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Success: false, Message: "usuÃ¡rio nÃ£o autenticado"})
		return
	}

	user, err := h.users.FindByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "usuÃ¡rio nÃ£o encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao buscar usuÃ¡rio"})
		return
	}

	c.JSON(http.StatusOK, dto.UserResponse{
		Success: true,
		Message: "UsuÃ¡rio carregado com sucesso",
		Data:    dto.UserToData(user),
	})
}

// UpdateMe godoc
// @Summary      Atualiza dados do usuÃ¡rio autenticado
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
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Success: false, Message: "usuÃ¡rio nÃ£o autenticado"})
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
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "usuÃ¡rio nÃ£o encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao buscar usuÃ¡rio"})
		return
	}

	if req.Email != user.Email {
		exists, err := h.users.ExistsByEmail(req.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao verificar e-mail"})
			return
		}
		if exists {
			c.JSON(http.StatusConflict, dto.ErrorResponse{Success: false, Message: "e-mail jÃ¡ cadastrado"})
			return
		}
	}

	user.Name = req.Name
	user.Email = req.Email
	if err := h.users.Update(user); err != nil {
		if isDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, dto.ErrorResponse{Success: false, Message: "e-mail jÃ¡ cadastrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao atualizar usuÃ¡rio"})
		return
	}

	c.JSON(http.StatusOK, dto.UserResponse{
		Success: true,
		Message: "UsuÃ¡rio atualizado com sucesso",
		Data:    dto.UserToData(user),
	})
}

// ChangePassword godoc
// @Summary      Altera a senha do usuÃ¡rio autenticado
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
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Success: false, Message: "usuÃ¡rio nÃ£o autenticado"})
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
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "usuÃ¡rio nÃ£o encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao buscar usuÃ¡rio"})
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

var validUserRoles = map[string]bool{
	models.UserRoleUser:  true,
	models.UserRoleAdmin: true,
}

// List godoc
// @Summary      Lista usuarios
// @Description  Lista usuarios cadastrados com paginacao e filtros opcionais por status e role.
// @Tags         Users
// @Produce      json
// @Security     BearerAuth
// @Param        page   query int false "Pagina" default(1) minimum(1)
// @Param        limit  query int false "Itens por pagina" default(10) minimum(1) maximum(100)
// @Param        status query string false "Filtra por status" Enums(pending, active, rejected)
// @Param        role   query string false "Filtra por papel" Enums(user, admin)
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

	role := strings.ToLower(strings.TrimSpace(c.Query("role")))
	if role != "" && !validUserRoles[role] {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: "campo 'role' deve ser um de: user, admin"})
		return
	}

	users, total, err := h.users.List(page, limit, status, role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao listar usuários"})
		return
	}

	c.JSON(http.StatusOK, dto.UsersResponse{
		Success: true,
		Message: "UsuÃ¡rios listados com sucesso",
		Data:    dto.UsersToData(users),
		Meta:    dto.Pagination{Page: page, Limit: limit, Total: total},
	})
}

// Approve godoc
// @Summary      Aprova um usuÃ¡rio
// @Description  Define o status do usuÃ¡rio como active, liberando o login. Apenas administradores.
// @Tags         Users
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do usuÃ¡rio"
// @Success      200 {object} dto.UserResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      403 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /users/{id}/approve [put]
func (h *UserHandler) Approve(c *gin.Context) {
	h.setStatus(c, models.UserStatusActive, "UsuÃ¡rio aprovado com sucesso")
}

// Reject godoc
// @Summary      Rejeita um usuÃ¡rio
// @Description  Define o status do usuÃ¡rio como rejected, bloqueando o login. Apenas administradores.
// @Tags         Users
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do usuÃ¡rio"
// @Success      200 {object} dto.UserResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      403 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /users/{id}/reject [put]
func (h *UserHandler) Reject(c *gin.Context) {
	h.setStatus(c, models.UserStatusRejected, "UsuÃ¡rio rejeitado com sucesso")
}

// SetRole godoc
// @Summary      Define o papel (role) de um usuÃ¡rio
// @Description  Atualiza o papel do usuÃ¡rio para user ou admin. Apenas administradores.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do usuÃ¡rio"
// @Param        request body dto.UpdateUserRoleRequest true "Novo papel"
// @Success      200 {object} dto.UserResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      403 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /users/{id}/role [put]
func (h *UserHandler) SetRole(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var req dto.UpdateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: validationMessage(err)})
		return
	}

	req.Role = strings.ToLower(strings.TrimSpace(req.Role))
	if !validUserRoles[req.Role] {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: "campo 'role' deve ser um de: user, admin"})
		return
	}

	user, err := h.users.FindByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "usuÃ¡rio nÃ£o encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao buscar usuÃ¡rio"})
		return
	}

	currentUserID, _ := getUserID(c)
	if currentUserID == user.ID && user.Role == models.UserRoleAdmin && req.Role != models.UserRoleAdmin {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: "nÃ£o Ã© possÃ­vel remover o prÃ³prio papel de administrador"})
		return
	}

	user.Role = req.Role
	if err := h.users.Update(user); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao atualizar usuÃ¡rio"})
		return
	}

	c.JSON(http.StatusOK, dto.UserResponse{
		Success: true,
		Message: "Papel do usuÃ¡rio atualizado com sucesso",
		Data:    dto.UserToData(user),
	})
}

func (h *UserHandler) setStatus(c *gin.Context, status, message string) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	user, err := h.users.FindByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Success: false, Message: "usuÃ¡rio nÃ£o encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao buscar usuÃ¡rio"})
		return
	}

	if status == models.UserStatusRejected && user.Role == models.UserRoleAdmin {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: "nÃ£o Ã© possÃ­vel rejeitar um administrador"})
		return
	}

	user.Status = status
	if err := h.users.Update(user); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao atualizar usuÃ¡rio"})
		return
	}

	c.JSON(http.StatusOK, dto.UserResponse{
		Success: true,
		Message: message,
		Data:    dto.UserToData(user),
	})
}
