package utils

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateAndParseJWT(t *testing.T) {
	m := NewJWTManager("secret", time.Hour)
	token, err := m.Generate(7, "maria@exemplo.com")
	if err != nil {
		t.Fatalf("erro ao gerar token: %v", err)
	}

	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("erro ao validar token: %v", err)
	}
	if claims.UserID != 7 {
		t.Errorf("UserID esperado 7, obtido %d", claims.UserID)
	}
	if claims.Email != "maria@exemplo.com" {
		t.Errorf("Email inesperado: %q", claims.Email)
	}
	if claims.ExpiresAt == nil || time.Until(claims.ExpiresAt.Time) <= 0 {
		t.Error("token deveria ter expiração futura")
	}
	if claims.IssuedAt == nil || claims.Subject != "user" {
		t.Errorf("claims padrão inesperadas: %+v", claims.RegisteredClaims)
	}
}

func TestParseInvalidJWT(t *testing.T) {
	m := NewJWTManager("secret", time.Hour)

	tests := []struct {
		name  string
		token string
	}{
		{"vazio", ""},
		{"formato inválido", "abc"},
		{"lixo", "a.b.c"},
		{"token de outro segredo", func() string {
			other := NewJWTManager("outro", time.Hour)
			token, _ := other.Generate(1, "maria@exemplo.com")
			return token
		}()},
		{"expirado", func() string {
			expired := NewJWTManager("secret", -time.Hour)
			token, _ := expired.Generate(1, "maria@exemplo.com")
			return token
		}()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := m.Parse(tt.token); err == nil {
				t.Fatal("esperado erro ao validar token")
			}
		})
	}
}

func TestParseJWTRejectsNonHMAC(t *testing.T) {
	m := NewJWTManager("secret", time.Hour)
	claims := Claims{
		UserID: 1,
		Email:  "maria@exemplo.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	signed, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("erro ao montar token de teste: %v", err)
	}

	if _, err := m.Parse(signed); err == nil {
		t.Fatal("token sem assinatura HMAC deveria ser rejeitado")
	}
}
