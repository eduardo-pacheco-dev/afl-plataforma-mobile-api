package handler

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var emailValidator = validator.New()

// Normaliza o e-mail antes de validar o formato, aceitando espaços nas extremidades.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func isValidEmail(email string) bool {
	return emailValidator.Var(email, "email") == nil
}

const invalidEmailMessage = "campo 'email' deve ser um e-mail válido"

func validationMessage(err error) string {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) && len(ve) > 0 {
		fe := ve[0]
		field := strings.ToLower(fe.Field())
		switch fe.Tag() {
		case "required":
			return fmt.Sprintf("campo '%s' é obrigatório", field)
		case "email":
			return fmt.Sprintf("campo '%s' deve ser um e-mail válido", field)
		case "min":
			return fmt.Sprintf("campo '%s' deve ter no mínimo %s caracteres", field, fe.Param())
		case "max":
			return fmt.Sprintf("campo '%s' deve ter no máximo %s caracteres", field, fe.Param())
		default:
			return fmt.Sprintf("campo '%s' inválido", field)
		}
	}
	return "dados inválidos"
}

func isDuplicateKeyError(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "duplicate")
}

func getUserID(c *gin.Context) (uint, bool) {
	value, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}
	id, ok := value.(uint)
	return id, ok
}
