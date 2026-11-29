package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCPFValido(t *testing.T) {
	casos := []struct {
		cpf    string
		valido bool
	}{
		{"52998224725", true},  // CPF de exemplo, válido pelo cálculo
		{"11144477735", true},  // outro válido
		{"52998224724", false}, // último dígito errado
		{"52998224715", false}, // penúltimo dígito errado
		{"11111111111", false}, // todos iguais
		{"5299822472", false},  // 10 dígitos
		{"", false},
	}
	for _, c := range casos {
		t.Run(c.cpf, func(t *testing.T) {
			assert.Equal(t, c.valido, CPFValido(c.cpf))
		})
	}
}

func TestNormalizarCPF(t *testing.T) {
	assert.Equal(t, "52998224725", NormalizarCPF(" 529.982.247-25 "))
}

func TestEnumsDaAdocao(t *testing.T) {
	assert.True(t, MoradiaApartamento.Valido())
	assert.False(t, TipoMoradia("barco").Valido())
	assert.True(t, TriagemAprovado.Valido())
	assert.False(t, StatusTriagem("talvez").Valido())
	assert.True(t, PedidoRecusado.Valido())
	assert.False(t, StatusPedido("").Valido())
	assert.True(t, MotivoMudanca.Valido())
	assert.False(t, MotivoDevolucao("tedio").Valido())
}
