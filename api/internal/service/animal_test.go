package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"adocao/internal/domain"
	"adocao/internal/repository"
)

// Relógio fixo: todos os testes "acontecem" no mesmo instante. Testes de data determinísticos.
var agoraFixo = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

func novoAnimalServico() (*AnimalService, *repository.AnimalMemoria) {
	repo := repository.NovoAnimalMemoria()
	svc := NovoAnimalService(repo, "Rua do Abrigo, 100")
	svc.agora = func() time.Time { return agoraFixo }
	return svc, repo
}

func animalValido() domain.Animal {
	return domain.Animal{Nome: "Rex", Especie: domain.EspecieCao, NascimentoEstimado: true}
}

func entradaValida() domain.Entrada {
	return domain.Entrada{
		Origem:        domain.OrigemRua,
		CondicaoSaude: domain.SaudeSaudavel,
		Endereco:      domain.Endereco{Logradouro: "Av. Brasil", Numero: "50", CEP: "59000-000", UF: "rn"},
	}
}

// cadastrarFora cria um animal e encerra a entrada (transferência), deixando-o fora do abrigo.
func cadastrarFora(t *testing.T, svc *AnimalService) domain.Animal {
	t.Helper()
	a, e, err := svc.Cadastrar(ctx, animalValido(), entradaValida())
	require.NoError(t, err)
	_, err = svc.RegistrarDesfecho(ctx, e.ID, domain.DesfechoTransferencia, time.Time{})
	require.NoError(t, err)
	a, _ = svc.Buscar(ctx, a.ID, true)
	return a
}

// ---------- Cadastro ----------

func TestCadastrar_AnimalSaudavelFicaDisponivel(t *testing.T) {
	svc, _ := novoAnimalServico()

	a, e, err := svc.Cadastrar(ctx, animalValido(), entradaValida())

	require.NoError(t, err)
	assert.Equal(t, domain.StatusDisponivel, a.Status)
	assert.Equal(t, a.ID, e.AnimalID)
	assert.Equal(t, agoraFixo, e.DataHora, "sem data, a entrada é registrada agora")
}

func TestCadastrar_AnimalFeridoVaiParaTratamento(t *testing.T) {
	svc, _ := novoAnimalServico()
	e := entradaValida()
	e.CondicaoSaude = domain.SaudeFerido

	a, _, err := svc.Cadastrar(ctx, animalValido(), e)

	require.NoError(t, err)
	assert.Equal(t, domain.StatusEmTratamento, a.Status)
}

func TestCadastrar_CompletaPadroesENormaliza(t *testing.T) {
	svc, _ := novoAnimalServico()

	a, e, err := svc.Cadastrar(ctx, animalValido(), entradaValida())

	require.NoError(t, err)
	assert.Equal(t, domain.CastracaoDesconhecida, a.Castracao, "RN04: sem informação = desconhecido, nunca 'nao'")
	assert.Equal(t, domain.SexoDesconhecido, a.Sexo)
	assert.Equal(t, "59000000", e.Endereco.CEP, "RN03: CEP só com dígitos")
	assert.Equal(t, "RN", e.Endereco.UF)
}

func TestCadastrar_RegrasDaEntrada(t *testing.T) {
	casos := []struct {
		nome     string
		mudar    func(*domain.Entrada)
		esperado error
	}{
		{"RN01: sem condição de saúde", func(e *domain.Entrada) { e.CondicaoSaude = "" }, domain.ErrValidacao{}},
		{"condição de saúde fora da lista", func(e *domain.Entrada) { e.CondicaoSaude = "resfriado" }, domain.ErrValidacao{}},
		{"origem fora da lista", func(e *domain.Entrada) { e.Origem = "achado" }, domain.ErrValidacao{}},
		{"RN03: CEP com 7 dígitos", func(e *domain.Entrada) { e.Endereco.CEP = "5900000" }, domain.ErrValidacao{}},
		{"UF com 3 letras", func(e *domain.Entrada) { e.Endereco.UF = "RNN" }, domain.ErrValidacao{}},
		{"entrada no futuro", func(e *domain.Entrada) { e.DataHora = agoraFixo.Add(24 * time.Hour) }, domain.ErrValidacao{}},
		{"RN02: endereço do abrigo", func(e *domain.Entrada) {
			e.Endereco.Logradouro, e.Endereco.Numero = "  RUA do   abrigo ", "100"
		}, domain.ErrRegra{}},
		{"RN02: endereço do abrigo escrito sem vírgula, tudo no logradouro", func(e *domain.Entrada) {
			e.Endereco.Logradouro, e.Endereco.Numero = "Rua do Abrigo 100", ""
		}, domain.ErrRegra{}},
		{"origem devolução só pelo fluxo de devolução", func(e *domain.Entrada) { e.Origem = domain.OrigemDevolucao }, domain.ErrRegra{}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			svc, _ := novoAnimalServico()
			e := entradaValida()
			c.mudar(&e)

			_, _, err := svc.Cadastrar(ctx, animalValido(), e)

			require.Error(t, err)
			assert.IsType(t, c.esperado, err)
		})
	}
}

func TestCadastrar_RegrasDoAnimal(t *testing.T) {
	casos := []struct {
		nome  string
		mudar func(*domain.Animal)
	}{
		{"espécie fora da lista", func(a *domain.Animal) { a.Especie = "papagaio" }},
		{"sexo fora da lista", func(a *domain.Animal) { a.Sexo = "x" }},
		{"castração fora da lista", func(a *domain.Animal) { a.Castracao = "talvez" }},
		{"nascimento no futuro", func(a *domain.Animal) { a.DataNascimento = domain.NovaData(2030, 1, 1) }},
		{"foto que não é link", func(a *domain.Animal) { a.FotoURL = "C:/fotos/rex.jpg" }},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			svc, _ := novoAnimalServico()
			a := animalValido()
			c.mudar(&a)

			_, _, err := svc.Cadastrar(ctx, a, entradaValida())

			assert.IsType(t, domain.ErrValidacao{}, err)
		})
	}
}

// ---------- Catálogo ----------

func TestListar_VisitanteSoVeDisponiveis(t *testing.T) {
	svc, _ := novoAnimalServico()
	_, _, _ = svc.Cadastrar(ctx, animalValido(), entradaValida()) // disponível
	ferido := entradaValida()
	ferido.CondicaoSaude = domain.SaudeFerido
	_, _, _ = svc.Cadastrar(ctx, animalValido(), ferido) // em tratamento

	publico, _ := svc.Listar(ctx, repository.FiltroAnimais{}, false)
	equipe, _ := svc.Listar(ctx, repository.FiltroAnimais{}, true)
	tentouBurlar, _ := svc.Listar(ctx, repository.FiltroAnimais{Status: domain.StatusEmTratamento}, false)

	assert.Len(t, publico, 1)
	assert.Len(t, equipe, 2)
	assert.Len(t, tentouBurlar, 1, "visitante pedindo ?status=em_tratamento continua vendo só disponíveis")
	assert.Equal(t, domain.StatusDisponivel, tentouBurlar[0].Status)
}

func TestListar_FiltroInvalido(t *testing.T) {
	svc, _ := novoAnimalServico()

	_, err := svc.Listar(ctx, repository.FiltroAnimais{Especie: "papagaio"}, true)

	assert.IsType(t, domain.ErrValidacao{}, err)
}

func TestBuscar_VisitanteNaoVeAnimalIndisponivel(t *testing.T) {
	svc, _ := novoAnimalServico()
	e := entradaValida()
	e.CondicaoSaude = domain.SaudeDoente
	a, _, _ := svc.Cadastrar(ctx, animalValido(), e)

	_, errPublico := svc.Buscar(ctx, a.ID, false)
	_, errEquipe := svc.Buscar(ctx, a.ID, true)

	assert.ErrorIs(t, errPublico, domain.ErrNaoEncontrado)
	assert.NoError(t, errEquipe)
}

// ---------- Alteração e status ----------

func TestAtualizar_SoMudaOQueFoiEnviado(t *testing.T) {
	svc, _ := novoAnimalServico()
	a, _, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())
	novoNome := "Rex Segundo"

	alterado, err := svc.Atualizar(ctx, a.ID, AlteracaoAnimal{Nome: &novoNome})

	require.NoError(t, err)
	assert.Equal(t, "Rex Segundo", alterado.Nome)
	assert.Equal(t, domain.EspecieCao, alterado.Especie, "campo não enviado continua igual")
}

func TestAtualizar_ValidaOResultado(t *testing.T) {
	svc, _ := novoAnimalServico()
	a, _, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())
	invalida := domain.Especie("papagaio")

	_, err := svc.Atualizar(ctx, a.ID, AlteracaoAnimal{Especie: &invalida})

	assert.IsType(t, domain.ErrValidacao{}, err)
}

func TestMudarStatusManual(t *testing.T) {
	svc, _ := novoAnimalServico()
	a, _, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())

	t.Run("disponível → em tratamento", func(t *testing.T) {
		atual, err := svc.MudarStatusManual(ctx, a.ID, domain.StatusEmTratamento)
		require.NoError(t, err)
		assert.Equal(t, domain.StatusEmTratamento, atual.Status)
	})

	t.Run("adotado não pode ser escolhido à mão", func(t *testing.T) {
		_, err := svc.MudarStatusManual(ctx, a.ID, domain.StatusAdotado)
		assert.IsType(t, domain.ErrValidacao{}, err)
	})

	t.Run("animal reservado não muda à mão (há pedido em aberto)", func(t *testing.T) {
		svc, repo := novoAnimalServico()
		r, _, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())
		_ = repo.MudarStatus(ctx, r.ID, domain.StatusDisponivel, domain.StatusReservado)
		_, err := svc.MudarStatusManual(ctx, r.ID, domain.StatusDisponivel)
		assert.IsType(t, domain.ErrConflito{}, err)
	})

	t.Run("animal fora do abrigo não volta a disponível sem reentrada", func(t *testing.T) {
		fora := cadastrarFora(t, svc)
		_, err := svc.MudarStatusManual(ctx, fora.ID, domain.StatusDisponivel)
		assert.IsType(t, domain.ErrConflito{}, err, "bug encontrado por este teste: o animal 'ressuscitava'")
	})

	t.Run("animal inexistente", func(t *testing.T) {
		_, err := svc.MudarStatusManual(ctx, 999, domain.StatusDisponivel)
		assert.ErrorIs(t, err, domain.ErrNaoEncontrado)
	})
}

// ---------- Desfecho ----------

func TestRegistrarDesfecho_EncerraEntradaETiraDoAbrigo(t *testing.T) {
	svc, _ := novoAnimalServico()
	a, e, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())

	d, err := svc.RegistrarDesfecho(ctx, e.ID, domain.DesfechoObito, time.Time{})

	require.NoError(t, err)
	assert.Equal(t, agoraFixo, d.Data)
	atual, _ := svc.Buscar(ctx, a.ID, true)
	assert.Equal(t, domain.StatusForaDoAbrigo, atual.Status)
}

func TestRegistrarDesfecho_Regras(t *testing.T) {
	t.Run("adoção não se registra por aqui", func(t *testing.T) {
		svc, _ := novoAnimalServico()
		_, e, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())
		_, err := svc.RegistrarDesfecho(ctx, e.ID, domain.DesfechoAdocao, time.Time{})
		assert.IsType(t, domain.ErrRegra{}, err)
	})

	t.Run("tipo fora da lista", func(t *testing.T) {
		svc, _ := novoAnimalServico()
		_, e, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())
		_, err := svc.RegistrarDesfecho(ctx, e.ID, "fuga", time.Time{})
		assert.IsType(t, domain.ErrValidacao{}, err)
	})

	t.Run("segundo desfecho na mesma entrada", func(t *testing.T) {
		svc, _ := novoAnimalServico()
		_, e, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())
		_, _ = svc.RegistrarDesfecho(ctx, e.ID, domain.DesfechoTransferencia, time.Time{})
		_, err := svc.RegistrarDesfecho(ctx, e.ID, domain.DesfechoObito, time.Time{})
		assert.IsType(t, domain.ErrConflito{}, err)
	})

	t.Run("data antes da entrada", func(t *testing.T) {
		svc, _ := novoAnimalServico()
		_, e, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())
		_, err := svc.RegistrarDesfecho(ctx, e.ID, domain.DesfechoObito, agoraFixo.Add(-time.Hour))
		assert.IsType(t, domain.ErrValidacao{}, err)
	})

	t.Run("data no futuro", func(t *testing.T) {
		svc, _ := novoAnimalServico()
		_, e, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())
		_, err := svc.RegistrarDesfecho(ctx, e.ID, domain.DesfechoObito, agoraFixo.Add(48*time.Hour))
		assert.IsType(t, domain.ErrValidacao{}, err)
	})

	t.Run("animal reservado não pode sair (há pedido em aberto)", func(t *testing.T) {
		svc, repo := novoAnimalServico()
		a, e, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())
		require.NoError(t, repo.MudarStatus(ctx, a.ID, domain.StatusDisponivel, domain.StatusReservado))
		_, err := svc.RegistrarDesfecho(ctx, e.ID, domain.DesfechoTransferencia, time.Time{})
		assert.IsType(t, domain.ErrConflito{}, err)
	})

	t.Run("entrada inexistente", func(t *testing.T) {
		svc, _ := novoAnimalServico()
		_, err := svc.RegistrarDesfecho(ctx, 999, domain.DesfechoObito, time.Time{})
		assert.ErrorIs(t, err, domain.ErrNaoEncontrado)
	})
}

// ---------- Reentrada ----------

func TestRegistrarReentrada_AnimalQueSaiuVoltaAoAbrigo(t *testing.T) {
	svc, _ := novoAnimalServico()
	fora := cadastrarFora(t, svc)
	nova := entradaValida()
	nova.Origem = domain.OrigemEntregaTutor
	nova.CondicaoSaude = domain.SaudeDoente

	e, err := svc.RegistrarReentrada(ctx, fora.ID, nova)

	require.NoError(t, err)
	assert.Equal(t, fora.ID, e.AnimalID, "a reentrada é ligada ao MESMO animal")
	atual, _ := svc.Buscar(ctx, fora.ID, true)
	assert.Equal(t, domain.StatusEmTratamento, atual.Status)
	entradas, _ := svc.ListarEntradas(ctx, fora.ID)
	assert.Len(t, entradas, 2)
}

func TestRegistrarReentrada_Regras(t *testing.T) {
	t.Run("RN10: animal que já está no abrigo", func(t *testing.T) {
		svc, _ := novoAnimalServico()
		a, _, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())
		_, err := svc.RegistrarReentrada(ctx, a.ID, entradaValida())
		assert.IsType(t, domain.ErrConflito{}, err)
	})

	t.Run("animal adotado volta pela devolução", func(t *testing.T) {
		svc, repo := novoAnimalServico()
		a, _, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())
		_ = repo.MudarStatus(ctx, a.ID, domain.StatusDisponivel, domain.StatusReservado)
		_ = repo.MudarStatus(ctx, a.ID, domain.StatusReservado, domain.StatusAdotado)
		_, err := svc.RegistrarReentrada(ctx, a.ID, entradaValida())
		assert.IsType(t, domain.ErrConflito{}, err)
	})

	t.Run("a entrada nova também é validada", func(t *testing.T) {
		svc, _ := novoAnimalServico()
		fora := cadastrarFora(t, svc)
		e := entradaValida()
		e.CondicaoSaude = ""
		_, err := svc.RegistrarReentrada(ctx, fora.ID, e)
		assert.IsType(t, domain.ErrValidacao{}, err)
	})

	t.Run("animal inexistente", func(t *testing.T) {
		svc, _ := novoAnimalServico()
		_, err := svc.RegistrarReentrada(ctx, 999, entradaValida())
		assert.ErrorIs(t, err, domain.ErrNaoEncontrado)
	})
}

func TestListarEntradas_CalculaPermanencia(t *testing.T) {
	svc, _ := novoAnimalServico()
	e := entradaValida()
	e.DataHora = agoraFixo.Add(-10 * 24 * time.Hour)
	a, _, _ := svc.Cadastrar(ctx, animalValido(), e)

	entradas, err := svc.ListarEntradas(ctx, a.ID)

	require.NoError(t, err)
	assert.Equal(t, 10, entradas[0].PermanenciaDias)

	_, err = svc.ListarEntradas(ctx, 999)
	assert.ErrorIs(t, err, domain.ErrNaoEncontrado)
}

// ---------- Procedimentos ----------

func TestRegistrarProcedimento_CastracaoMarcaOAnimal(t *testing.T) {
	svc, _ := novoAnimalServico()
	a, _, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())
	require.Equal(t, domain.CastracaoDesconhecida, a.Castracao)

	_, err := svc.RegistrarProcedimento(ctx, domain.Procedimento{
		AnimalID: a.ID, Tipo: domain.ProcedimentoCastracao, Data: domain.NovaData(2026, 11, 19),
	})

	require.NoError(t, err)
	atual, _ := svc.Buscar(ctx, a.ID, true)
	assert.Equal(t, domain.CastracaoSim, atual.Castracao, "RN12")
}

func TestRegistrarProcedimento_VacinaNaoMexeNaCastracao(t *testing.T) {
	svc, _ := novoAnimalServico()
	a, _, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())

	p, err := svc.RegistrarProcedimento(ctx, domain.Procedimento{
		AnimalID: a.ID, Tipo: domain.ProcedimentoVacina, Descricao: "  V10  ", Data: domain.NovaData(2026, 11, 19),
	})

	require.NoError(t, err)
	assert.Equal(t, "V10", p.Descricao)
	atual, _ := svc.Buscar(ctx, a.ID, true)
	assert.Equal(t, domain.CastracaoDesconhecida, atual.Castracao)
	lista, _ := svc.ListarProcedimentos(ctx, a.ID)
	assert.Len(t, lista, 1)
}

func TestRegistrarProcedimento_Regras(t *testing.T) {
	svc, _ := novoAnimalServico()
	a, _, _ := svc.Cadastrar(ctx, animalValido(), entradaValida())

	casos := []struct {
		nome string
		p    domain.Procedimento
		erro error
	}{
		{"tipo fora da lista", domain.Procedimento{AnimalID: a.ID, Tipo: "banho", Data: domain.NovaData(2026, 11, 1)}, domain.ErrValidacao{}},
		{"sem data", domain.Procedimento{AnimalID: a.ID, Tipo: domain.ProcedimentoVacina}, domain.ErrValidacao{}},
		{"data no futuro", domain.Procedimento{AnimalID: a.ID, Tipo: domain.ProcedimentoVacina, Data: domain.NovaData(2030, 1, 1)}, domain.ErrValidacao{}},
		{"animal inexistente", domain.Procedimento{AnimalID: 999, Tipo: domain.ProcedimentoVacina, Data: domain.NovaData(2026, 11, 1)}, domain.ErrNaoEncontrado},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := svc.RegistrarProcedimento(ctx, c.p)
			if c.erro == domain.ErrNaoEncontrado {
				assert.ErrorIs(t, err, domain.ErrNaoEncontrado)
				return
			}
			assert.IsType(t, c.erro, err)
		})
	}

	_, err := svc.ListarProcedimentos(ctx, 999)
	assert.ErrorIs(t, err, domain.ErrNaoEncontrado)
}
