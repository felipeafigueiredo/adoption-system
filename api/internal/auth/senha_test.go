package auth

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGerarHash_NaoGuardaASenhaEmTextoPuro(t *testing.T) {
	hash, err := GerarHash("minha-senha-123")

	require.NoError(t, err)
	assert.NotEqual(t, "minha-senha-123", hash)
	assert.True(t, strings.HasPrefix(hash, "$2a$"), "deve ser um hash bcrypt")
}

func TestGerarHash_MesmaSenhaGeraHashesDiferentes(t *testing.T) {
	// O salt aleatório faz duas pessoas com a mesma senha terem hashes diferentes.
	h1, _ := GerarHash("mesma-senha")
	h2, _ := GerarHash("mesma-senha")

	assert.NotEqual(t, h1, h2)
}

func TestConferirSenha(t *testing.T) {
	hash, _ := GerarHash("senha-certa")

	casos := []struct {
		nome   string
		senha  string
		espera bool
	}{
		{"senha certa", "senha-certa", true},
		{"senha errada", "senha-errada", false},
		{"senha vazia", "", false},
		{"diferença de maiúscula", "Senha-certa", false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			assert.Equal(t, c.espera, ConferirSenha(hash, c.senha))
		})
	}
}
