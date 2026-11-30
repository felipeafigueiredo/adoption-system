package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Escrito ANTES de status.go (TDD): o teste descreve as transições permitidas.
func TestStatus_TransicoesPermitidas(t *testing.T) {
	permitidas := []struct{ de, para StatusAnimal }{
		{StatusDisponivel, StatusEmTratamento},   // adoeceu no abrigo
		{StatusDisponivel, StatusReservado},      // reserva (status da especificação)
		{StatusDisponivel, StatusAdotado},        // pedido aprovado (o pedido não reserva)
		{StatusDisponivel, StatusForaDoAbrigo},   // transferência, óbito, devolução ao tutor
		{StatusEmTratamento, StatusDisponivel},   // recuperou
		{StatusEmTratamento, StatusForaDoAbrigo}, // óbito durante tratamento
		{StatusReservado, StatusDisponivel},      // reserva desfeita
		{StatusReservado, StatusAdotado},         // reserva vira adoção
		{StatusAdotado, StatusDisponivel},        // devolvido, saudável
		{StatusAdotado, StatusEmTratamento},      // devolvido, precisando de cuidado
		{StatusForaDoAbrigo, StatusDisponivel},   // reentrada, saudável
		{StatusForaDoAbrigo, StatusEmTratamento}, // reentrada, precisando de cuidado
	}
	for _, p := range permitidas {
		t.Run(string(p.de)+"→"+string(p.para), func(t *testing.T) {
			assert.True(t, p.de.PodeIrPara(p.para))
		})
	}
}

func TestStatus_TransicoesProibidas(t *testing.T) {
	proibidas := []struct{ de, para StatusAnimal }{
		{StatusEmTratamento, StatusReservado},  // não se adota animal em tratamento
		{StatusEmTratamento, StatusAdotado},    // idem
		{StatusReservado, StatusForaDoAbrigo},  // há um pedido em aberto
		{StatusReservado, StatusEmTratamento},  // idem
		{StatusAdotado, StatusReservado},       // já foi adotado
		{StatusForaDoAbrigo, StatusAdotado},    // não está no abrigo
		{StatusDisponivel, StatusDisponivel},   // não é transição
		{StatusDisponivel, StatusAnimal("xx")}, // status inexistente
	}
	for _, p := range proibidas {
		t.Run(string(p.de)+"→"+string(p.para), func(t *testing.T) {
			assert.False(t, p.de.PodeIrPara(p.para))
		})
	}
}

func TestStatus_IrParaDevolveErroDeConflitoQuandoProibido(t *testing.T) {
	_, err := StatusEmTratamento.IrPara(StatusReservado)

	var conflito ErrConflito
	assert.ErrorAs(t, err, &conflito)
}

func TestStatus_IrParaDevolveONovoStatusQuandoPermitido(t *testing.T) {
	novo, err := StatusDisponivel.IrPara(StatusReservado)

	assert.NoError(t, err)
	assert.Equal(t, StatusReservado, novo)
}

func TestStatusInicial_DependeDaSaude(t *testing.T) {
	assert.Equal(t, StatusDisponivel, StatusInicial(SaudeSaudavel))
	assert.Equal(t, StatusEmTratamento, StatusInicial(SaudeFerido))
	assert.Equal(t, StatusEmTratamento, StatusInicial(SaudeDoente))
	assert.Equal(t, StatusEmTratamento, StatusInicial(SaudeGestante))
}

func TestStatus_NoAbrigo(t *testing.T) {
	assert.True(t, StatusDisponivel.NoAbrigo())
	assert.True(t, StatusEmTratamento.NoAbrigo())
	assert.True(t, StatusReservado.NoAbrigo())
	assert.False(t, StatusAdotado.NoAbrigo())
	assert.False(t, StatusForaDoAbrigo.NoAbrigo())
}
