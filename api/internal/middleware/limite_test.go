package middleware

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func novoLimiteComRelogio(maximo int) (*LimiteTentativas, *time.Time) {
	l := NovoLimiteTentativas(maximo, time.Minute)
	agora := time.Now()
	l.agora = func() time.Time { return agora }
	return l, &agora
}

func TestLimite_BloqueiaDepoisDoMaximoDeFalhas(t *testing.T) {
	l, _ := novoLimiteComRelogio(5)

	for i := 1; i <= 4; i++ {
		l.registrarFalha("1.2.3.4")
	}
	assert.False(t, l.bloqueado("1.2.3.4"), "4 falhas ainda não bloqueiam")

	l.registrarFalha("1.2.3.4")
	assert.True(t, l.bloqueado("1.2.3.4"), "a 5ª falha bloqueia")
}

func TestLimite_ContaCadaIPSeparado(t *testing.T) {
	l, _ := novoLimiteComRelogio(1)

	l.registrarFalha("1.1.1.1")

	assert.True(t, l.bloqueado("1.1.1.1"))
	assert.False(t, l.bloqueado("2.2.2.2"))
}

func TestLimite_LiberaDepoisQueAJanelaPassa(t *testing.T) {
	l, agora := novoLimiteComRelogio(1)
	l.registrarFalha("1.2.3.4")
	assert.True(t, l.bloqueado("1.2.3.4"))

	// Avança o relógio falso em 1 minuto: nada de time.Sleep (teste rápido e não-flaky).
	*agora = agora.Add(time.Minute)

	assert.False(t, l.bloqueado("1.2.3.4"))
}
