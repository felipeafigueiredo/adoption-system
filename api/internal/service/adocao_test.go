package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"adocao/internal/domain"
	"adocao/internal/events"
	"adocao/internal/repository"
	"adocao/internal/triagem"
)

// coletor é um assinante de teste: guarda os eventos publicados.
type coletor struct{ eventos []events.Evento }

func (c *coletor) Receber(e events.Evento) { c.eventos = append(c.eventos, e) }

func (c *coletor) tipos() []events.Tipo {
	var t []events.Tipo
	for _, e := range c.eventos {
		t = append(t, e.Tipo)
	}
	return t
}

type mundo struct {
	animais    *AnimalService
	adotantes  *AdotanteService
	adocao     *AdocaoService
	repoAnimal *repository.AnimalMemoria
	eventos    *coletor
}

func novoMundo() mundo {
	repoAnimal := repository.NovoAnimalMemoria()
	repoAdocao := repository.NovoAdocaoMemoria(repoAnimal)
	pub := events.NovoPublicador()
	col := &coletor{}
	pub.Registrar(col)

	m := mundo{
		animais:    NovoAnimalService(repoAnimal, "Rua do Abrigo, 100"),
		adotantes:  NovoAdotanteService(repoAdocao),
		adocao:     NovoAdocaoService(repoAdocao, repoAnimal, triagem.Padrao(), pub),
		repoAnimal: repoAnimal,
		eventos:    col,
	}
	relogio := func() time.Time { return agoraFixo }
	m.animais.agora, m.adocao.agora = relogio, relogio
	return m
}

func dadosAdotante(cpf string) domain.Adotante {
	return domain.Adotante{Nome: "Ana Souza", CPF: cpf, Telefone: "84999990000", Cidade: "Natal", TipoMoradia: domain.MoradiaCasa}
}

// adotanteAprovado cria o cadastro da conta usuarioID e aprova a triagem.
func (m mundo) adotanteAprovado(t *testing.T, usuarioID int64, cpf string) domain.Adotante {
	t.Helper()
	a, err := m.adotantes.SalvarMeu(ctx, usuarioID, dadosAdotante(cpf))
	require.NoError(t, err)
	a, err = m.adotantes.AvaliarTriagem(ctx, a.ID, domain.TriagemAprovado)
	require.NoError(t, err)
	return a
}

func (m mundo) animalDisponivel(t *testing.T) domain.Animal {
	t.Helper()
	a, _, err := m.animais.Cadastrar(ctx, animalValido(), entradaValida())
	require.NoError(t, err)
	require.Equal(t, domain.StatusDisponivel, a.Status)
	return a
}

func (m mundo) status(t *testing.T, animalID int64) domain.StatusAnimal {
	t.Helper()
	a, err := m.animais.Buscar(ctx, animalID, true)
	require.NoError(t, err)
	return a.Status
}

// ---------- Cadastro do adotante ----------

func TestSalvarMeu_NormalizaEComecaPendente(t *testing.T) {
	m := novoMundo()
	dados := dadosAdotante("529.982.247-25")
	dados.StatusTriagem = domain.TriagemAprovado // tentativa de se autoaprovar

	a, err := m.adotantes.SalvarMeu(ctx, 10, dados)

	require.NoError(t, err)
	assert.Equal(t, "52998224725", a.CPF)
	assert.Equal(t, int64(10), a.UsuarioID)
	assert.Equal(t, domain.TriagemPendente, a.StatusTriagem, "o adotante não aprova a si mesmo")
}

func TestSalvarMeu_AlterarCadastroVoltaTriagemParaPendente(t *testing.T) {
	m := novoMundo()
	a := m.adotanteAprovado(t, 10, "52998224725")

	dados := dadosAdotante("52998224725")
	dados.TipoMoradia = domain.MoradiaApartamento
	alterado, err := m.adotantes.SalvarMeu(ctx, 10, dados)

	require.NoError(t, err)
	assert.Equal(t, a.ID, alterado.ID, "atualiza o mesmo cadastro, não cria outro")
	assert.Equal(t, domain.TriagemPendente, alterado.StatusTriagem)
}

func TestSalvarMeu_Validacoes(t *testing.T) {
	casos := []struct {
		nome  string
		mudar func(*domain.Adotante)
	}{
		{"sem nome", func(a *domain.Adotante) { a.Nome = "  " }},
		{"CPF com dígito errado", func(a *domain.Adotante) { a.CPF = "52998224724" }},
		{"moradia fora da lista", func(a *domain.Adotante) { a.TipoMoradia = "barco" }},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			dados := dadosAdotante("52998224725")
			c.mudar(&dados)
			_, err := novoMundo().adotantes.SalvarMeu(ctx, 10, dados)
			assert.IsType(t, domain.ErrValidacao{}, err)
		})
	}
}

func TestSalvarMeu_CPFDeOutraContaDaConflito(t *testing.T) {
	m := novoMundo()
	m.adotanteAprovado(t, 10, "52998224725")

	_, err := m.adotantes.SalvarMeu(ctx, 11, dadosAdotante("52998224725"))

	assert.IsType(t, domain.ErrConflito{}, err)
}

func TestAvaliarTriagem_StatusInvalido(t *testing.T) {
	m := novoMundo()
	a, _ := m.adotantes.SalvarMeu(ctx, 10, dadosAdotante("52998224725"))

	_, err := m.adotantes.AvaliarTriagem(ctx, a.ID, "talvez")
	assert.IsType(t, domain.ErrValidacao{}, err)
	_, err = m.adotantes.AvaliarTriagem(ctx, 999, domain.TriagemAprovado)
	assert.ErrorIs(t, err, domain.ErrNaoEncontrado)
}

// ---------- Pedido (HU05) ----------

func TestSolicitar_AnimalSegueDisponivel(t *testing.T) {
	m := novoMundo()
	m.adotanteAprovado(t, 10, "52998224725")
	animal := m.animalDisponivel(t)

	p, err := m.adocao.Solicitar(ctx, 10, animal.ID)

	require.NoError(t, err)
	assert.Equal(t, domain.PedidoEmAnalise, p.Status)
	assert.Equal(t, domain.StatusDisponivel, m.status(t, animal.ID), "o pedido não reserva o animal")
}

// pedido busca o pedido como a equipe o vê na listagem.
func (m mundo) pedido(t *testing.T, id int64) domain.PedidoAdocao {
	t.Helper()
	todos, err := m.adocao.ListarPedidos(ctx, 0, true, "")
	require.NoError(t, err)
	for _, p := range todos {
		if p.ID == id {
			return p
		}
	}
	t.Fatalf("pedido %d não encontrado", id)
	return domain.PedidoAdocao{}
}

func TestSolicitar_Regras(t *testing.T) {
	t.Run("sem cadastro de adotante: 422", func(t *testing.T) {
		m := novoMundo()
		animal := m.animalDisponivel(t)
		_, err := m.adocao.Solicitar(ctx, 10, animal.ID)
		assert.IsType(t, domain.ErrRegra{}, err)
	})

	t.Run("triagem reprovada: 422", func(t *testing.T) {
		m := novoMundo()
		a, _ := m.adotantes.SalvarMeu(ctx, 10, dadosAdotante("52998224725"))
		_, _ = m.adotantes.AvaliarTriagem(ctx, a.ID, domain.TriagemReprovado)
		_, err := m.adocao.Solicitar(ctx, 10, m.animalDisponivel(t).ID)
		assert.IsType(t, domain.ErrRegra{}, err)
	})

	t.Run("triagem pendente pode pedir (a aprovação é que exige triagem)", func(t *testing.T) {
		m := novoMundo()
		_, _ = m.adotantes.SalvarMeu(ctx, 10, dadosAdotante("52998224725"))
		_, err := m.adocao.Solicitar(ctx, 10, m.animalDisponivel(t).ID)
		assert.NoError(t, err)
	})

	t.Run("animal inexistente: 404", func(t *testing.T) {
		m := novoMundo()
		m.adotanteAprovado(t, 10, "52998224725")
		_, err := m.adocao.Solicitar(ctx, 10, 999)
		assert.ErrorIs(t, err, domain.ErrNaoEncontrado)
	})

	t.Run("animal em tratamento: 409 (RN05)", func(t *testing.T) {
		m := novoMundo()
		m.adotanteAprovado(t, 10, "52998224725")
		e := entradaValida()
		e.CondicaoSaude = domain.SaudeFerido
		animal, _, _ := m.animais.Cadastrar(ctx, animalValido(), e)
		_, err := m.adocao.Solicitar(ctx, 10, animal.ID)
		assert.IsType(t, domain.ErrConflito{}, err)
	})

	t.Run("outro adotante pode pedir o mesmo animal (RN07)", func(t *testing.T) {
		m := novoMundo()
		m.adotanteAprovado(t, 10, "52998224725")
		m.adotanteAprovado(t, 11, "11144477735")
		animal := m.animalDisponivel(t)
		_, err := m.adocao.Solicitar(ctx, 10, animal.ID)
		require.NoError(t, err)
		_, err = m.adocao.Solicitar(ctx, 11, animal.ID)
		assert.NoError(t, err)
	})

	t.Run("o mesmo adotante pedir de novo o mesmo animal: 409 (RN07)", func(t *testing.T) {
		m := novoMundo()
		m.adotanteAprovado(t, 10, "52998224725")
		animal := m.animalDisponivel(t)
		_, err := m.adocao.Solicitar(ctx, 10, animal.ID)
		require.NoError(t, err)
		_, err = m.adocao.Solicitar(ctx, 10, animal.ID)
		assert.IsType(t, domain.ErrConflito{}, err)
	})

	t.Run("animal já adotado: 409 (RN05)", func(t *testing.T) {
		m := novoMundo()
		animal, _ := adotar(t, m)
		m.adotanteAprovado(t, 11, "11144477735")
		_, err := m.adocao.Solicitar(ctx, 11, animal.ID)
		assert.IsType(t, domain.ErrConflito{}, err)
	})
}

// ---------- Aprovação (HU06, RN06, RN08) ----------

func TestAprovar_CriaAdocaoDesfechoEStatus(t *testing.T) {
	m := novoMundo()
	adotante := m.adotanteAprovado(t, 10, "52998224725")
	animal := m.animalDisponivel(t)
	p, _ := m.adocao.Solicitar(ctx, 10, animal.ID)

	adocao, err := m.adocao.Aprovar(ctx, p.ID)

	require.NoError(t, err)
	assert.Equal(t, adotante.ID, adocao.AdotanteID)
	assert.Equal(t, domain.StatusAdotado, m.status(t, animal.ID))
	entradas, _ := m.animais.ListarEntradas(ctx, animal.ID)
	require.NotNil(t, entradas[0].Desfecho, "a entrada foi encerrada")
	assert.Equal(t, domain.DesfechoAdocao, entradas[0].Desfecho.Tipo)
	assert.Equal(t, adocao.EntradaID, entradas[0].ID)
	assert.Equal(t, []events.Tipo{events.AdocaoAprovada}, m.eventos.tipos(), "Observer avisado")
}

func TestAprovar_RecusaOsOutrosPedidosDoAnimal(t *testing.T) {
	m := novoMundo()
	m.adotanteAprovado(t, 10, "52998224725")
	m.adotanteAprovado(t, 11, "11144477735")
	animal := m.animalDisponivel(t)
	outroAnimal := m.animalDisponivel(t)
	escolhido, _ := m.adocao.Solicitar(ctx, 10, animal.ID)
	concorrente, _ := m.adocao.Solicitar(ctx, 11, animal.ID)
	deOutroAnimal, _ := m.adocao.Solicitar(ctx, 11, outroAnimal.ID)

	_, err := m.adocao.Aprovar(ctx, escolhido.ID)

	require.NoError(t, err)
	assert.Equal(t, domain.PedidoAprovado, m.pedido(t, escolhido.ID).Status)
	recusado := m.pedido(t, concorrente.ID)
	assert.Equal(t, domain.PedidoRecusado, recusado.Status, "um animal, uma adoção")
	assert.Equal(t, repository.MotivoAnimalAdotado, recusado.MotivoRecusa)
	assert.Equal(t, domain.PedidoEmAnalise, m.pedido(t, deOutroAnimal.ID).Status, "pedidos de outros animais não mudam")
	assert.Equal(t, domain.StatusDisponivel, m.status(t, outroAnimal.ID))
}

func TestAprovar_AnimalQueFoiParaTratamentoNaoAprova(t *testing.T) {
	m := novoMundo()
	m.adotanteAprovado(t, 10, "52998224725")
	animal := m.animalDisponivel(t)
	p, _ := m.adocao.Solicitar(ctx, 10, animal.ID)
	_, err := m.animais.MudarStatusManual(ctx, animal.ID, domain.StatusEmTratamento)
	require.NoError(t, err)

	_, err = m.adocao.Aprovar(ctx, p.ID)

	assert.IsType(t, domain.ErrConflito{}, err)
	assert.Equal(t, domain.PedidoEmAnalise, m.pedido(t, p.ID).Status, "nada mudou")
}

func TestAprovar_TriagemPendenteNaoAprova(t *testing.T) {
	m := novoMundo()
	_, _ = m.adotantes.SalvarMeu(ctx, 10, dadosAdotante("52998224725"))
	animal := m.animalDisponivel(t)
	p, _ := m.adocao.Solicitar(ctx, 10, animal.ID)

	_, err := m.adocao.Aprovar(ctx, p.ID)

	assert.IsType(t, domain.ErrRegra{}, err)
	assert.Contains(t, err.Error(), "triagem")
	assert.Equal(t, domain.StatusDisponivel, m.status(t, animal.ID), "nada mudou")
	assert.Empty(t, m.eventos.eventos)
}

func TestAprovar_PedidoJaDecididoDaConflito(t *testing.T) {
	m := novoMundo()
	m.adotanteAprovado(t, 10, "52998224725")
	p, _ := m.adocao.Solicitar(ctx, 10, m.animalDisponivel(t).ID)
	_, err := m.adocao.Aprovar(ctx, p.ID)
	require.NoError(t, err)

	_, err = m.adocao.Aprovar(ctx, p.ID)
	assert.IsType(t, domain.ErrConflito{}, err)
	_, err = m.adocao.Recusar(ctx, p.ID, "mudou de ideia")
	assert.IsType(t, domain.ErrConflito{}, err)
	_, err = m.adocao.Aprovar(ctx, 999)
	assert.ErrorIs(t, err, domain.ErrNaoEncontrado)
}

func TestTriagemDoPedido_MostraOsMotivos(t *testing.T) {
	m := novoMundo()
	dados := dadosAdotante("52998224725")
	dados.TipoMoradia = domain.MoradiaApartamento
	_, _ = m.adotantes.SalvarMeu(ctx, 10, dados)
	p, _ := m.adocao.Solicitar(ctx, 10, m.animalDisponivel(t).ID) // cão adulto

	r, err := m.adocao.Triagem(ctx, p.ID)

	require.NoError(t, err)
	assert.False(t, r.Aprovado)
	assert.Len(t, r.Motivos, 2, "triagem pendente + cão adulto em apartamento")
}

// ---------- Recusa ----------

func TestRecusar_AnimalSegueNoCatalogo(t *testing.T) {
	m := novoMundo()
	m.adotanteAprovado(t, 10, "52998224725")
	animal := m.animalDisponivel(t)
	p, _ := m.adocao.Solicitar(ctx, 10, animal.ID)

	recusado, err := m.adocao.Recusar(ctx, p.ID, "  sem quintal  ")

	require.NoError(t, err)
	assert.Equal(t, domain.PedidoRecusado, recusado.Status)
	assert.Equal(t, "sem quintal", recusado.MotivoRecusa)
	assert.Equal(t, domain.StatusDisponivel, m.status(t, animal.ID))
	assert.Equal(t, []events.Tipo{events.PedidoRecusado}, m.eventos.tipos())

	_, err = m.adocao.Solicitar(ctx, 10, animal.ID)
	assert.NoError(t, err, "depois da recusa, o animal pode receber outro pedido")
}

func TestRecusar_MotivoOpcional(t *testing.T) {
	m := novoMundo()
	m.adotanteAprovado(t, 10, "52998224725")
	p, _ := m.adocao.Solicitar(ctx, 10, m.animalDisponivel(t).ID)

	recusado, err := m.adocao.Recusar(ctx, p.ID, " ")

	require.NoError(t, err)
	assert.Equal(t, domain.PedidoRecusado, recusado.Status)
	assert.Empty(t, recusado.MotivoRecusa, "só espaços: nenhum motivo guardado")
}

// ---------- Devolução (HU07, RN09) ----------

func adotar(t *testing.T, m mundo) (domain.Animal, domain.Adocao) {
	t.Helper()
	m.adotanteAprovado(t, 10, "52998224725")
	animal := m.animalDisponivel(t)
	p, err := m.adocao.Solicitar(ctx, 10, animal.ID)
	require.NoError(t, err)
	adocao, err := m.adocao.Aprovar(ctx, p.ID)
	require.NoError(t, err)
	return animal, adocao
}

func TestDevolver_GeraReentradaLigadaADevolucao(t *testing.T) {
	m := novoMundo()
	animal, adocao := adotar(t, m)

	d, e, err := m.adocao.Devolver(ctx, adocao.ID, DadosDevolucao{
		Motivo: domain.MotivoComportamento, Detalhe: "late muito", CondicaoSaude: domain.SaudeSaudavel,
	})

	require.NoError(t, err)
	assert.Equal(t, adocao.AdotanteID, d.AdotanteID)
	assert.Equal(t, domain.OrigemDevolucao, e.Origem)
	require.NotNil(t, e.DevolucaoID)
	assert.Equal(t, d.ID, *e.DevolucaoID)
	assert.Equal(t, domain.StatusDisponivel, m.status(t, animal.ID))
	entradas, _ := m.animais.ListarEntradas(ctx, animal.ID)
	assert.Len(t, entradas, 2)
	assert.Contains(t, m.eventos.tipos(), events.DevolucaoRegistrada)

	n, _ := m.adotantes.repo.ContarDevolucoes(ctx, adocao.AdotanteID)
	assert.Equal(t, 1, n, "fica no histórico do adotante")
}

func TestDevolver_AnimalDoenteVaiParaTratamento(t *testing.T) {
	m := novoMundo()
	animal, adocao := adotar(t, m)

	_, _, err := m.adocao.Devolver(ctx, adocao.ID, DadosDevolucao{Motivo: domain.MotivoSaude, CondicaoSaude: domain.SaudeDoente})

	require.NoError(t, err)
	assert.Equal(t, domain.StatusEmTratamento, m.status(t, animal.ID), "RN13 vale também na devolução")
}

func TestDevolver_Regras(t *testing.T) {
	casos := []struct {
		nome     string
		dados    DadosDevolucao
		esperado error
	}{
		{"sem motivo", DadosDevolucao{CondicaoSaude: domain.SaudeSaudavel}, domain.ErrValidacao{}},
		{"motivo fora da lista", DadosDevolucao{Motivo: "tedio", CondicaoSaude: domain.SaudeSaudavel}, domain.ErrValidacao{}},
		{"motivo 'outro' sem detalhe", DadosDevolucao{Motivo: domain.MotivoOutro, CondicaoSaude: domain.SaudeSaudavel}, domain.ErrValidacao{}},
		{"sem condição de saúde (RN01)", DadosDevolucao{Motivo: domain.MotivoMudanca}, domain.ErrValidacao{}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m := novoMundo()
			_, adocao := adotar(t, m)
			_, _, err := m.adocao.Devolver(ctx, adocao.ID, c.dados)
			assert.IsType(t, c.esperado, err)
		})
	}

	t.Run("segunda devolução da mesma adoção: 409", func(t *testing.T) {
		m := novoMundo()
		_, adocao := adotar(t, m)
		dados := DadosDevolucao{Motivo: domain.MotivoMudanca, CondicaoSaude: domain.SaudeSaudavel}
		_, _, err := m.adocao.Devolver(ctx, adocao.ID, dados)
		require.NoError(t, err)
		_, _, err = m.adocao.Devolver(ctx, adocao.ID, dados)
		assert.IsType(t, domain.ErrConflito{}, err)
	})

	t.Run("adoção inexistente: 404", func(t *testing.T) {
		_, _, err := novoMundo().adocao.Devolver(ctx, 999,
			DadosDevolucao{Motivo: domain.MotivoMudanca, CondicaoSaude: domain.SaudeSaudavel})
		assert.ErrorIs(t, err, domain.ErrNaoEncontrado)
	})
}

func TestAprovar_DuasDevolucoesBloqueiamNovaAdocao(t *testing.T) {
	m := novoMundo()
	m.adotanteAprovado(t, 10, "52998224725")
	dados := DadosDevolucao{Motivo: domain.MotivoMudanca, CondicaoSaude: domain.SaudeSaudavel}
	for i := 0; i < 2; i++ {
		p, _ := m.adocao.Solicitar(ctx, 10, m.animalDisponivel(t).ID)
		adocao, err := m.adocao.Aprovar(ctx, p.ID)
		require.NoError(t, err)
		_, _, err = m.adocao.Devolver(ctx, adocao.ID, dados)
		require.NoError(t, err)
	}
	p, _ := m.adocao.Solicitar(ctx, 10, m.animalDisponivel(t).ID)

	_, err := m.adocao.Aprovar(ctx, p.ID)

	assert.IsType(t, domain.ErrRegra{}, err)
	assert.Contains(t, err.Error(), "devolveu 2")
}

// ---------- Regra de dono ----------

func TestListagens_AdotanteSoVeOQueEhSeu(t *testing.T) {
	m := novoMundo()
	m.adotanteAprovado(t, 10, "52998224725")
	m.adotanteAprovado(t, 11, "11144477735")
	p, _ := m.adocao.Solicitar(ctx, 10, m.animalDisponivel(t).ID)
	_, _ = m.adocao.Solicitar(ctx, 11, m.animalDisponivel(t).ID)
	_, err := m.adocao.Aprovar(ctx, p.ID)
	require.NoError(t, err)

	meus, _ := m.adocao.ListarPedidos(ctx, 10, false, "")
	todos, _ := m.adocao.ListarPedidos(ctx, 10, true, "")
	minhasAdocoes, _ := m.adocao.ListarAdocoes(ctx, 11, false)
	semCadastro, err := m.adocao.ListarPedidos(ctx, 99, false, "")

	assert.Len(t, meus, 1)
	assert.Len(t, todos, 2, "a equipe vê todos")
	assert.Empty(t, minhasAdocoes, "o adotante 11 não vê a adoção do 10")
	require.NoError(t, err)
	assert.Empty(t, semCadastro)

	_, err = m.adocao.ListarPedidos(ctx, 10, true, "talvez")
	assert.IsType(t, domain.ErrValidacao{}, err)
}
