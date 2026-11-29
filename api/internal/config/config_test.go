package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// definirValidas preenche as variáveis obrigatórias. t.Setenv desfaz tudo ao fim do teste.
func definirValidas(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "segredo-de-teste-com-mais-de-32-bytes!!")
	t.Setenv("ADMIN_EMAIL", "admin@abrigo.com")
	t.Setenv("ADMIN_PASSWORD", "senha-admin-123")
}

func TestCarregar_ComTudoCertoUsaPadroes(t *testing.T) {
	definirValidas(t)
	t.Setenv("PORT", "")
	t.Setenv("TRUSTED_PROXIES", " 10.0.0.1 , 10.0.0.2 ")
	t.Setenv("FEATURE_INDICADORES", "true")

	c, err := Carregar()

	require.NoError(t, err)
	assert.Equal(t, "8080", c.Porta)
	assert.Equal(t, []string{"10.0.0.1", "10.0.0.2"}, c.ProxiesConfiaveis)
	assert.True(t, c.FeatureIndicadores)
}

func TestCarregar_FeatureFlagDesligadaPorPadrao(t *testing.T) {
	definirValidas(t)
	t.Setenv("FEATURE_INDICADORES", "")

	c, _ := Carregar()

	assert.False(t, c.FeatureIndicadores)
}

func TestCarregar_RecusaConfiguracaoInsegura(t *testing.T) {
	casos := []struct{ nome, chave, valor string }{
		{"sem banco", "DATABASE_URL", ""},
		{"segredo JWT curto", "JWT_SECRET", "curto"},
		{"sem senha do admin", "ADMIN_PASSWORD", ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			definirValidas(t)
			t.Setenv(c.chave, c.valor)

			_, err := Carregar()

			assert.Error(t, err)
		})
	}
}
