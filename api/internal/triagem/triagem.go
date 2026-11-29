// Package triagem decide se um adotante pode levar um animal.
//
// Padrão Strategy: cada regra é um tipo separado com o mesmo método Avaliar.
// O Avaliador guarda uma lista de regras e roda todas. Para mudar a política
// do abrigo, troca-se a lista; o Avaliador e o AdocaoService não mudam.
// É o mesmo desenho do slide da Peça com sua lista de MovimentoStrategy.
package triagem

import (
	"fmt"
	"strings"

	"adocao/internal/domain"
)

// Caso é tudo o que as regras podem olhar.
type Caso struct {
	Adotante             domain.Adotante
	Animal               domain.Animal
	DevolucoesAnteriores int
}

// Regra é a "estratégia": devolve nil se o caso passa, ou um erro com o motivo.
// Interface de um método só (segregação de interface).
type Regra interface {
	Avaliar(c Caso) error
}

// Resultado da triagem: aprovado só se nenhuma regra recusou.
type Resultado struct {
	Aprovado bool     `json:"aprovado"`
	Motivos  []string `json:"motivos"`
}

// Avaliador roda uma lista de regras (composição em vez de herança).
type Avaliador struct {
	regras []Regra
}

func NovoAvaliador(regras ...Regra) *Avaliador {
	return &Avaliador{regras: regras}
}

// Padrao é a política atual do abrigo.
func Padrao() *Avaliador {
	return NovoAvaliador(
		TriagemAprovada{},
		CadastroCompleto{},
		MoradiaCompativel{},
		LimiteDevolucoes{Maximo: 2},
	)
}

// Avaliar roda TODAS as regras (não para na primeira), para a equipe ver todos os motivos.
func (a *Avaliador) Avaliar(c Caso) Resultado {
	r := Resultado{Aprovado: true, Motivos: []string{}}
	for _, regra := range a.regras {
		if err := regra.Avaliar(c); err != nil {
			r.Aprovado = false
			r.Motivos = append(r.Motivos, err.Error())
		}
	}
	return r
}

// ---------- As regras ----------

// TriagemAprovada: só adotante com triagem aprovada tem pedido aprovado (RN06).
type TriagemAprovada struct{}

func (TriagemAprovada) Avaliar(c Caso) error {
	if c.Adotante.StatusTriagem != domain.TriagemAprovado {
		return fmt.Errorf("a triagem do adotante está '%s', precisa estar 'aprovado'", c.Adotante.StatusTriagem)
	}
	return nil
}

// CadastroCompleto: o abrigo precisa conseguir falar com o adotante depois da adoção.
type CadastroCompleto struct{}

func (CadastroCompleto) Avaliar(c Caso) error {
	if strings.TrimSpace(c.Adotante.Telefone) == "" || strings.TrimSpace(c.Adotante.Cidade) == "" {
		return fmt.Errorf("o cadastro do adotante precisa de telefone e cidade")
	}
	return nil
}

// MoradiaCompativel: cão adulto não vai para apartamento. Filhotes e gatos podem.
type MoradiaCompativel struct{}

func (MoradiaCompativel) Avaliar(c Caso) error {
	if c.Adotante.TipoMoradia == domain.MoradiaApartamento &&
		c.Animal.Especie == domain.EspecieCao && !c.Animal.Filhote {
		return fmt.Errorf("cão adulto não é indicado para apartamento")
	}
	return nil
}

// LimiteDevolucoes: a partir de Maximo devoluções, o adotante não adota de novo sem conversa.
type LimiteDevolucoes struct {
	Maximo int
}

func (r LimiteDevolucoes) Avaliar(c Caso) error {
	if c.DevolucoesAnteriores >= r.Maximo {
		return fmt.Errorf("o adotante já devolveu %d animais; a partir de %d, a adoção precisa de conversa com a equipe",
			c.DevolucoesAnteriores, r.Maximo)
	}
	return nil
}
