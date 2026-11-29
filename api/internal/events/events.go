// Package events avisa outras partes do sistema quando algo importante acontece.
//
// Padrão Observer: o Publicador mantém uma lista de assinantes e, a cada evento,
// chama todos. Quem publica (o AdocaoService) não sabe quem está ouvindo: para
// acrescentar um aviso por e-mail, por exemplo, basta registrar um assinante novo.
// Mesmo desenho do ObservadorTabuleiro dos slides.
package events

import (
	"fmt"
	"log"
	"sync"
	"time"
)

type Tipo string

const (
	AdocaoAprovada      Tipo = "adocao_aprovada"
	PedidoRecusado      Tipo = "pedido_recusado"
	DevolucaoRegistrada Tipo = "devolucao_registrada"
)

// Evento é o que aconteceu, com o mínimo para quem ouve entender.
type Evento struct {
	Tipo       Tipo
	Momento    time.Time
	AnimalID   int64
	AdotanteID int64
	Detalhe    string
}

// Assinante é quem quer ser avisado. Interface de um método só.
type Assinante interface {
	Receber(e Evento)
}

// Publicador guarda os assinantes e repassa cada evento a todos eles.
type Publicador struct {
	mu         sync.Mutex
	assinantes []Assinante
}

func NovoPublicador() *Publicador { return &Publicador{} }

func (p *Publicador) Registrar(a Assinante) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.assinantes = append(p.assinantes, a)
}

func (p *Publicador) Notificar(e Evento) {
	p.mu.Lock()
	lista := append([]Assinante(nil), p.assinantes...) // cópia: um assinante lento não trava Registrar
	p.mu.Unlock()
	for _, a := range lista {
		a.Receber(e)
	}
}

// ---------- Assinantes ----------

// LogAuditoria escreve cada evento no log: quem, o quê, quando.
type LogAuditoria struct {
	Log *log.Logger
}

func (l LogAuditoria) Receber(e Evento) {
	l.Log.Printf("[auditoria] %s animal=%d adotante=%d em=%s %s",
		e.Tipo, e.AnimalID, e.AdotanteID, e.Momento.Format(time.RFC3339), e.Detalhe)
}

// NotificadorAdotante "avisa" o adotante. Num sistema real, mandaria um e-mail;
// aqui só escreve a mensagem no log, o que basta para mostrar o padrão.
type NotificadorAdotante struct {
	Log *log.Logger
}

func (n NotificadorAdotante) Receber(e Evento) {
	n.Log.Printf("[aviso ao adotante %d] %s", e.AdotanteID, mensagemParaAdotante(e))
}

func mensagemParaAdotante(e Evento) string {
	switch e.Tipo {
	case AdocaoAprovada:
		return fmt.Sprintf("Seu pedido foi aprovado! O animal %d é seu.", e.AnimalID)
	case PedidoRecusado:
		return fmt.Sprintf("Seu pedido pelo animal %d foi recusado: %s", e.AnimalID, e.Detalhe)
	case DevolucaoRegistrada:
		return fmt.Sprintf("Registramos a devolução do animal %d.", e.AnimalID)
	}
	return string(e.Tipo)
}
