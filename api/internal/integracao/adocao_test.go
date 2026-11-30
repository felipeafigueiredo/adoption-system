package integracao

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"adocao/internal/domain"
	"adocao/internal/events"
	"adocao/internal/repository"
	"adocao/internal/service"
	"adocao/internal/triagem"
)

func limparTudo(t *testing.T) {
	t.Helper()
	limpar(t)
	_, err := db.Exec(`TRUNCATE usuario, adotante, pedido_adocao, adocao, devolucao,
	                            animal, entrada, desfecho, procedimento RESTART IDENTITY CASCADE`)
	require.NoError(t, err)
}

type servicos struct {
	animais   *service.AnimalService
	adotantes *service.AdotanteService
	adocao    *service.AdocaoService
	repo      *repository.AdocaoPostgres
}

func novosServicos() servicos {
	animais := repository.NovoAnimalPostgres(db)
	adocoes := repository.NovoAdocaoPostgres(db)
	return servicos{
		animais:   service.NovoAnimalService(animais, "Rua do Abrigo, 100"),
		adotantes: service.NovoAdotanteService(adocoes),
		adocao:    service.NovoAdocaoService(adocoes, animais, triagem.Padrao(), events.NovoPublicador()),
		repo:      adocoes,
	}
}

func novaConta(t *testing.T, email string) int64 {
	t.Helper()
	u := domain.Usuario{Email: email, SenhaHash: "h", Papel: domain.PapelAdotante, Ativo: true}
	require.NoError(t, repository.NovoUsuarioPostgres(db).Criar(context.Background(), &u))
	return u.ID
}

func (s servicos) adotanteAprovado(t *testing.T, email, cpf string) (usuarioID int64, a domain.Adotante) {
	t.Helper()
	ctx := context.Background()
	usuarioID = novaConta(t, email)
	a, err := s.adotantes.SalvarMeu(ctx, usuarioID, domain.Adotante{
		Nome: "Ana", CPF: cpf, Telefone: "84999990000", Cidade: "Natal", TipoMoradia: domain.MoradiaCasa,
	})
	require.NoError(t, err)
	a, err = s.adotantes.AvaliarTriagem(ctx, a.ID, domain.TriagemAprovado)
	require.NoError(t, err)
	return usuarioID, a
}

func (s servicos) animal(t *testing.T, especie domain.Especie) domain.Animal {
	t.Helper()
	a, _, err := s.animais.Cadastrar(context.Background(),
		domain.Animal{Nome: "Rex", Especie: especie, NascimentoEstimado: true},
		domain.Entrada{Origem: domain.OrigemRua, CondicaoSaude: domain.SaudeSaudavel, DataHora: time.Now().Add(-48 * time.Hour)})
	require.NoError(t, err)
	return a
}

func TestAdotantePostgres_SalvarAtualizaEProtegeCPF(t *testing.T) {
	limparTudo(t)
	s := novosServicos()
	ctx := context.Background()
	usuarioID, a := s.adotanteAprovado(t, "ana@teste.com", "52998224725")
	assert.Equal(t, "ana@teste.com", a.Email, "o e-mail vem da conta (JOIN)")

	// Salvar de novo atualiza o mesmo registro (ON CONFLICT) e volta a triagem para pendente
	a2, err := s.adotantes.SalvarMeu(ctx, usuarioID, domain.Adotante{
		Nome: "Ana Souza", CPF: "52998224725", Telefone: "84999990000", Cidade: "Natal", TipoMoradia: domain.MoradiaApartamento,
	})
	require.NoError(t, err)
	assert.Equal(t, a.ID, a2.ID)
	assert.Equal(t, domain.TriagemPendente, a2.StatusTriagem)

	// Outra conta com o mesmo CPF: a restrição UNIQUE do banco vira 409
	outra := novaConta(t, "bia@teste.com")
	_, err = s.adotantes.SalvarMeu(ctx, outra, domain.Adotante{Nome: "Bia", CPF: "52998224725", TipoMoradia: domain.MoradiaCasa})
	assert.IsType(t, domain.ErrConflito{}, err)

	lista, err := s.adotantes.Listar(ctx, domain.TriagemPendente)
	require.NoError(t, err)
	assert.Len(t, lista, 1)
}

func TestPedidoPostgres_IndiceUnicoPorAdotanteEAnimal(t *testing.T) {
	limparTudo(t)
	s := novosServicos()
	ctx := context.Background()
	_, ana := s.adotanteAprovado(t, "ana@teste.com", "52998224725")
	_, bia := s.adotanteAprovado(t, "bia@teste.com", "11144477735")
	animal := s.animal(t, domain.EspecieGato)

	require.NoError(t, s.repo.CriarPedido(ctx, &domain.PedidoAdocao{AdotanteID: ana.ID, AnimalID: animal.ID}))
	// Outra pessoa pode pedir o mesmo animal: os dois pedidos ficam em análise.
	require.NoError(t, s.repo.CriarPedido(ctx, &domain.PedidoAdocao{AdotanteID: bia.ID, AnimalID: animal.ID}))
	a, _ := s.animais.Buscar(ctx, animal.ID, true)
	assert.Equal(t, domain.StatusDisponivel, a.Status, "o pedido não reserva o animal")

	// A mesma pessoa pedir de novo: o índice único parcial do banco barra (RN07).
	err := s.repo.CriarPedido(ctx, &domain.PedidoAdocao{AdotanteID: ana.ID, AnimalID: animal.ID})
	assert.IsType(t, domain.ErrConflito{}, err)
	var n int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM pedido_adocao`).Scan(&n))
	assert.Equal(t, 2, n)
}

func TestAprovarPostgres_RecusaOsOutrosPedidosDoAnimal(t *testing.T) {
	limparTudo(t)
	s := novosServicos()
	ctx := context.Background()
	anaID, _ := s.adotanteAprovado(t, "ana@teste.com", "52998224725")
	biaID, _ := s.adotanteAprovado(t, "bia@teste.com", "11144477735")
	animal := s.animal(t, domain.EspecieGato)
	outro := s.animal(t, domain.EspecieCao)
	daAna, err := s.adocao.Solicitar(ctx, anaID, animal.ID)
	require.NoError(t, err)
	daBia, err := s.adocao.Solicitar(ctx, biaID, animal.ID)
	require.NoError(t, err)
	daBiaOutro, err := s.adocao.Solicitar(ctx, biaID, outro.ID)
	require.NoError(t, err)

	_, err = s.adocao.Aprovar(ctx, daAna.ID)
	require.NoError(t, err)

	lido, _ := s.repo.BuscarPedido(ctx, daBia.ID)
	assert.Equal(t, domain.PedidoRecusado, lido.Status)
	assert.Equal(t, repository.MotivoAnimalAdotado, lido.MotivoRecusa)
	lido, _ = s.repo.BuscarPedido(ctx, daBiaOutro.ID)
	assert.Equal(t, domain.PedidoEmAnalise, lido.Status, "pedido de outro animal não muda")
	a, _ := s.animais.Buscar(ctx, animal.ID, true)
	assert.Equal(t, domain.StatusAdotado, a.Status)
}

func TestRecusarPostgres_GuardaMotivoEAnimalSegueDisponivel(t *testing.T) {
	limparTudo(t)
	s := novosServicos()
	ctx := context.Background()
	usuarioID, _ := s.adotanteAprovado(t, "ana@teste.com", "52998224725")
	animal := s.animal(t, domain.EspecieGato)
	p, err := s.adocao.Solicitar(ctx, usuarioID, animal.ID)
	require.NoError(t, err)

	_, err = s.adocao.Recusar(ctx, p.ID, "sem tela nas janelas")
	require.NoError(t, err)

	lido, _ := s.repo.BuscarPedido(ctx, p.ID)
	assert.Equal(t, domain.PedidoRecusado, lido.Status)
	assert.Equal(t, "sem tela nas janelas", lido.MotivoRecusa)
	a, _ := s.animais.Buscar(ctx, animal.ID, true)
	assert.Equal(t, domain.StatusDisponivel, a.Status)

	// Compare-and-set do pedido: recusar de novo direto no repositório dá 409.
	assert.IsType(t, domain.ErrConflito{}, s.repo.RecusarPedido(ctx, p.ID, "de novo"))
}

func TestAprovarPostgres_EmTransacao(t *testing.T) {
	limparTudo(t)
	s := novosServicos()
	ctx := context.Background()
	usuarioID, _ := s.adotanteAprovado(t, "ana@teste.com", "52998224725")
	animal := s.animal(t, domain.EspecieGato)
	p, err := s.adocao.Solicitar(ctx, usuarioID, animal.ID)
	require.NoError(t, err)

	// Sabotagem: a entrada ganha um desfecho por fora. O INSERT do desfecho "adocao" vai falhar.
	_, err = db.Exec(`INSERT INTO desfecho (entrada_id, tipo, data) VALUES (1, 'transferencia', now())`)
	require.NoError(t, err)
	adocao := domain.Adocao{PedidoID: p.ID, AnimalID: animal.ID, AdotanteID: p.AdotanteID, EntradaID: 1, Data: time.Now()}
	err = s.repo.AprovarPedido(ctx, &adocao)

	assert.IsType(t, domain.ErrConflito{}, err)
	var status string
	var adocoes int
	require.NoError(t, db.QueryRow(`SELECT status FROM pedido_adocao WHERE id = $1`, p.ID).Scan(&status))
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM adocao`).Scan(&adocoes))
	assert.Equal(t, "em_analise", status, "rollback: o pedido não ficou aprovado pela metade")
	assert.Equal(t, 0, adocoes, "rollback: a adoção não foi gravada")
}

// TestFluxoDeAdocao: entrada → pedido → aprovação → devolução → reentrada, e os indicadores no fim.
func TestFluxoDeAdocao(t *testing.T) {
	limparTudo(t)
	s := novosServicos()
	ctx := context.Background()
	usuarioID, ana := s.adotanteAprovado(t, "ana@teste.com", "52998224725")
	cao := s.animal(t, domain.EspecieCao)
	gato := s.animal(t, domain.EspecieGato)

	// O cão é adotado e devolvido; o gato é adotado e fica.
	p1, err := s.adocao.Solicitar(ctx, usuarioID, cao.ID)
	require.NoError(t, err)
	a1, err := s.adocao.Aprovar(ctx, p1.ID)
	require.NoError(t, err)
	p2, _ := s.adocao.Solicitar(ctx, usuarioID, gato.ID)
	_, err = s.adocao.Aprovar(ctx, p2.ID)
	require.NoError(t, err)

	d, reentrada, err := s.adocao.Devolver(ctx, a1.ID, service.DadosDevolucao{
		Motivo: domain.MotivoComportamento, Detalhe: "late à noite", CondicaoSaude: domain.SaudeSaudavel,
	})
	require.NoError(t, err)

	// O banco ficou coerente
	lido, _ := s.animais.Buscar(ctx, cao.ID, true)
	assert.Equal(t, domain.StatusDisponivel, lido.Status)
	entradas, _ := s.animais.ListarEntradas(ctx, cao.ID)
	require.Len(t, entradas, 2)
	assert.Equal(t, reentrada.ID, entradas[0].ID)
	assert.Equal(t, domain.OrigemDevolucao, entradas[0].Origem)
	require.NotNil(t, entradas[0].DevolucaoID)
	assert.Equal(t, d.ID, *entradas[0].DevolucaoID)
	assert.Equal(t, domain.DesfechoAdocao, entradas[1].Desfecho.Tipo)

	adocoes, err := s.adocao.ListarAdocoes(ctx, usuarioID, false)
	require.NoError(t, err)
	require.Len(t, adocoes, 2)
	for _, a := range adocoes {
		assert.Equal(t, "Ana", a.AdotanteNome)
		if a.ID == a1.ID {
			require.NotNil(t, a.Devolucao)
			assert.Equal(t, domain.MotivoComportamento, a.Devolucao.Motivo)
		} else {
			assert.Nil(t, a.Devolucao)
		}
	}
	pedidos, _ := s.adocao.ListarPedidos(ctx, usuarioID, false, domain.PedidoAprovado)
	assert.Len(t, pedidos, 2)
	assert.Equal(t, "Rex", pedidos[0].AnimalNome)

	_, _, err = s.adocao.Devolver(ctx, a1.ID, service.DadosDevolucao{Motivo: domain.MotivoMudanca, CondicaoSaude: domain.SaudeSaudavel})
	assert.IsType(t, domain.ErrConflito{}, err, "uma adoção só tem uma devolução")
	n, _ := s.repo.ContarDevolucoes(ctx, ana.ID)
	assert.Equal(t, 1, n)

	// Indicadores: 2 entradas encerradas (as duas por adoção); 1 devolução em 2 adoções;
	// o cão tem 2 entradas (1 é reentrada), o gato tem 1.
	ind, err := repository.NovoIndicadoresPostgres(db).Calcular(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, ind.EntradasEncerradas)
	assert.Equal(t, 2, ind.Adocoes)
	assert.InDelta(t, 1.0, ind.TaxaAdocao, 0.001)
	assert.InDelta(t, 2.0, ind.TempoMedioAdocaoDias, 0.1, "as entradas foram 48 h antes da adoção")
	assert.Equal(t, 1, ind.Devolucoes)
	assert.InDelta(t, 0.5, ind.TaxaDevolucao, 0.001)
	require.Len(t, ind.ReentradaPorEspecie, 2)
	assert.Equal(t, domain.ReentradaPorEspecie{Especie: domain.EspecieCao, Entradas: 2, Reentradas: 1, Taxa: 0.5}, ind.ReentradaPorEspecie[0])
	assert.Equal(t, domain.ReentradaPorEspecie{Especie: domain.EspecieGato, Entradas: 1, Reentradas: 0, Taxa: 0}, ind.ReentradaPorEspecie[1])
}

func TestIndicadores_BancoVazioNaoDividePorZero(t *testing.T) {
	limparTudo(t)
	ind, err := repository.NovoIndicadoresPostgres(db).Calcular(context.Background())
	require.NoError(t, err)
	assert.Zero(t, ind.TaxaAdocao)
	assert.Zero(t, ind.TaxaDevolucao)
	assert.Empty(t, ind.ReentradaPorEspecie)
}
