package events

import (
	"bytes"
	"log"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// coletor é um assinante de teste que guarda o que recebeu.
type coletor struct{ recebidos []Evento }

func (c *coletor) Receber(e Evento) { c.recebidos = append(c.recebidos, e) }

func TestPublicador_EventoChegaATodosOsAssinantes(t *testing.T) {
	p := NovoPublicador()
	a, b := &coletor{}, &coletor{}
	p.Registrar(a)
	p.Registrar(b)

	p.Notificar(Evento{Tipo: AdocaoAprovada, AnimalID: 7})

	assert.Len(t, a.recebidos, 1)
	assert.Len(t, b.recebidos, 1)
	assert.Equal(t, int64(7), b.recebidos[0].AnimalID)
}

func TestPublicador_SemAssinantesNaoQuebra(t *testing.T) {
	assert.NotPanics(t, func() { NovoPublicador().Notificar(Evento{Tipo: PedidoRecusado}) })
}

func TestAssinantesEscrevemNoLog(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)
	p := NovoPublicador()
	p.Registrar(LogAuditoria{Log: logger})
	p.Registrar(NotificadorAdotante{Log: logger})

	for _, tipo := range []Tipo{AdocaoAprovada, PedidoRecusado, DevolucaoRegistrada} {
		p.Notificar(Evento{Tipo: tipo, AnimalID: 3, AdotanteID: 9, Momento: time.Now(), Detalhe: "sem quintal"})
	}

	saida := buf.String()
	assert.Contains(t, saida, "[auditoria] adocao_aprovada animal=3 adotante=9")
	assert.Contains(t, saida, "[aviso ao adotante 9] Seu pedido foi aprovado!")
	assert.Contains(t, saida, "recusado: sem quintal")
	assert.Contains(t, saida, "devolução do animal 3")
}
