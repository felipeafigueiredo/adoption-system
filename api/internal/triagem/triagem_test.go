package triagem

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"adocao/internal/domain"
)

func adotanteOK() domain.Adotante {
	return domain.Adotante{
		Nome: "Ana", Telefone: "84999990000", Cidade: "Natal",
		TipoMoradia: domain.MoradiaCasa, StatusTriagem: domain.TriagemAprovado,
	}
}

func caoAdulto() domain.Animal { return domain.Animal{Especie: domain.EspecieCao, Filhote: false} }

// ---------- Cada regra isolada ----------

func TestRegras(t *testing.T) {
	casos := []struct {
		nome   string
		regra  Regra
		caso   func() Caso
		aceita bool
	}{
		{"triagem aprovada passa", TriagemAprovada{}, func() Caso {
			return Caso{Adotante: adotanteOK(), Animal: caoAdulto()}
		}, true},
		{"triagem pendente não passa (RN06)", TriagemAprovada{}, func() Caso {
			a := adotanteOK()
			a.StatusTriagem = domain.TriagemPendente
			return Caso{Adotante: a, Animal: caoAdulto()}
		}, false},
		{"cadastro completo passa", CadastroCompleto{}, func() Caso {
			return Caso{Adotante: adotanteOK()}
		}, true},
		{"sem telefone não passa", CadastroCompleto{}, func() Caso {
			a := adotanteOK()
			a.Telefone = ""
			return Caso{Adotante: a}
		}, false},
		{"cão adulto em casa passa", MoradiaCompativel{}, func() Caso {
			return Caso{Adotante: adotanteOK(), Animal: caoAdulto()}
		}, true},
		{"cão adulto em apartamento não passa", MoradiaCompativel{}, func() Caso {
			a := adotanteOK()
			a.TipoMoradia = domain.MoradiaApartamento
			return Caso{Adotante: a, Animal: caoAdulto()}
		}, false},
		{"filhote em apartamento passa", MoradiaCompativel{}, func() Caso {
			a := adotanteOK()
			a.TipoMoradia = domain.MoradiaApartamento
			return Caso{Adotante: a, Animal: domain.Animal{Especie: domain.EspecieCao, Filhote: true}}
		}, true},
		{"gato em apartamento passa", MoradiaCompativel{}, func() Caso {
			a := adotanteOK()
			a.TipoMoradia = domain.MoradiaApartamento
			return Caso{Adotante: a, Animal: domain.Animal{Especie: domain.EspecieGato}}
		}, true},
		{"uma devolução anterior passa", LimiteDevolucoes{Maximo: 2}, func() Caso {
			return Caso{Adotante: adotanteOK(), DevolucoesAnteriores: 1}
		}, true},
		{"duas devoluções anteriores não passam", LimiteDevolucoes{Maximo: 2}, func() Caso {
			return Caso{Adotante: adotanteOK(), DevolucoesAnteriores: 2}
		}, false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			err := c.regra.Avaliar(c.caso())
			if c.aceita {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

// ---------- O avaliador com várias regras ----------

func TestAvaliador_TodasAsRegrasPassam(t *testing.T) {
	r := Padrao().Avaliar(Caso{Adotante: adotanteOK(), Animal: caoAdulto()})

	assert.True(t, r.Aprovado)
	assert.Empty(t, r.Motivos)
}

func TestAvaliador_JuntaTodosOsMotivos(t *testing.T) {
	a := adotanteOK()
	a.StatusTriagem = domain.TriagemPendente
	a.TipoMoradia = domain.MoradiaApartamento

	r := Padrao().Avaliar(Caso{Adotante: a, Animal: caoAdulto()})

	assert.False(t, r.Aprovado)
	assert.Len(t, r.Motivos, 2, "roda todas as regras, não para na primeira")
}

// regraDeTeste mostra o Aberto/Fechado: uma regra nova entra sem mudar o Avaliador.
type regraDeTeste struct{ chamada *bool }

func (r regraDeTeste) Avaliar(Caso) error {
	*r.chamada = true
	return errors.New("regra nova recusou")
}

func TestAvaliador_AceitaRegraNovaSemMudarCodigo(t *testing.T) {
	chamada := false
	av := NovoAvaliador(TriagemAprovada{}, regraDeTeste{chamada: &chamada})

	r := av.Avaliar(Caso{Adotante: adotanteOK()})

	assert.True(t, chamada)
	assert.Equal(t, []string{"regra nova recusou"}, r.Motivos)
}

func TestAvaliador_SemRegrasAprova(t *testing.T) {
	assert.True(t, NovoAvaliador().Avaliar(Caso{}).Aprovado)
}
