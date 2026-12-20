package handler

import (
	"errors"
	"net/http"
	"strings"

	"afl-plataforma-mobile-api/internal/dto"
	"afl-plataforma-mobile-api/internal/models"
	"afl-plataforma-mobile-api/internal/repository"
	"afl-plataforma-mobile-api/internal/utils"

	"github.com/gin-gonic/gin"
)

type UserRepository interface {
	Create(user *models.User) error
	FindByEmail(email string) (*models.User, error)
	FindByID(id uint) (*models.User, error)
	ExistsByEmail(email string) (bool, error)
	Update(user *models.User) error
	List(page, limit int) ([]models.User, int64, error)
}

type AuthHandler struct {
	users UserRepository
	jwt   *utils.JWTManager
}

func NewAuthHandler(users UserRepository, jwt *utils.JWTManager) *AuthHandler {
	return &AuthHandler{users: users, jwt: jwt}
}

// Signup godoc
// @Summary      Cadastro de usuário
// @Description  Cria uma nova conta e retorna um token JWT.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body dto.SignupRequest true "Dados do novo usuário"
// @Success      201 {object} dto.AuthResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      409 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /auth/signup [post]
func (h *AuthHandler) Signup(c *gin.Context) {
	var req dto.SignupRequest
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

	exists, err := h.users.ExistsByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao verificar e-mail"})
		return
	}
	if exists {
		c.JSON(http.StatusConflict, dto.ErrorResponse{Success: false, Message: "e-mail já cadastrado"})
		return
	}

	hashed, err := utils.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao processar senha"})
		return
	}

	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashed,
	}
	if err := h.users.Create(user); err != nil {
		if isDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, dto.ErrorResponse{Success: false, Message: "e-mail já cadastrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao criar usuário"})
		return
	}

	token, err := h.jwt.Generate(user.ID, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao gerar token"})
		return
	}

	c.JSON(http.StatusCreated, dto.AuthResponse{
		Success: true,
		Message: "Usuário cadastrado com sucesso",
		Data: dto.AuthData{
			Token: token,
			User:  dto.UserToData(user),
		},
	})
}

// Login godoc
// @Summary      Autenticação de usuário
// @Description  Valida e-mail e senha e retorna um token JWT.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body dto.LoginRequest true "Credenciais"
// @Success      200 {object} dto.AuthResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      401 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: validationMessage(err)})
		return
	}

	req.Email = normalizeEmail(req.Email)
	if !isValidEmail(req.Email) {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Success: false, Message: invalidEmailMessage})
		return
	}

	user, err := h.users.FindByEmail(req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Success: false, Message: "e-mail ou senha inválidos"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao buscar usuário"})
		return
	}

	if !utils.CheckPassword(user.Password, req.Password) {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Success: false, Message: "e-mail ou senha inválidos"})
		return
	}

	token, err := h.jwt.Generate(user.ID, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Success: false, Message: "erro ao gerar token"})
		return
	}

	c.JSON(http.StatusOK, dto.AuthResponse{
		Success: true,
		Message: "Autenticado com sucesso",
		Data: dto.AuthData{
			Token: token,
			User:  dto.UserToData(user),
		},
	})
}
