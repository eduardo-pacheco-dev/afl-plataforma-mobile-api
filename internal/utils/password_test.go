package utils

import (
	"strings"
	"testing"
)

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("secret123")
	if err != nil {
		t.Fatalf("erro ao gerar hash: %v", err)
	}
	if hash == "secret123" {
		t.Fatal("hash não pode ser igual à senha")
	}
	if strings.Contains(hash, "secret123") {
		t.Fatal("hash não pode conter a senha")
	}
	if !CheckPassword(hash, "secret123") {
		t.Fatal("senha correta deveria ser aceita")
	}
	if CheckPassword(hash, "outra-senha") {
		t.Fatal("senha incorreta deveria ser rejeitada")
	}
	if CheckPassword("nao-e-um-hash", "secret123") {
		t.Fatal("hash inválido deveria ser rejeitado")
	}
}

func TestHashPasswordIsSalted(t *testing.T) {
	first, err := HashPassword("secret123")
	if err != nil {
		t.Fatalf("erro ao gerar primeiro hash: %v", err)
	}
	second, err := HashPassword("secret123")
	if err != nil {
		t.Fatalf("erro ao gerar segundo hash: %v", err)
	}
	if first == second {
		t.Fatal("hashes da mesma senha deveriam ser diferentes (salt aleatório)")
	}
	if !CheckPassword(first, "secret123") || !CheckPassword(second, "secret123") {
		t.Fatal("ambos os hashes deveriam validar a senha original")
	}
}
