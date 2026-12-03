package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"adocao/internal/domain"
	"adocao/internal/events"
	"adocao/internal/repository"
	"adocao/internal/triagem"
)

// AdocaoService é uma Façade: adotar envolve pedido, triagem, adoção, desfecho,
// status do animal e eventos, mas quem usa (o handler) só vê quatro operações:
// Solicitar, Aprovar, Recusar e Devolver. Toda a coordenação fica escondida aqui.
type AdocaoService struct {
	adocoes   repository.AdocaoRepository
	animais   repository.AnimalRepository
	avaliador *triagem.Avaliador // Strategy
	eventos   *events.Publicador // Observer
	agora     func() time.Time
}

func NovoAdocaoService(adocoes repository.AdocaoRepository, animais repository.AnimalRepository,
	avaliador *triagem.Avaliador, eventos *events.Publicador) *AdocaoService {
	return &AdocaoService{adocoes: adocoes, animais: animais, avaliador: avaliador, eventos: eventos, agora: time.Now}
}

// ---------- Solicitar (HU05) ----------

func (s *AdocaoService) Solicitar(ctx context.Context, usuarioID, animalID int64) (domain.PedidoAdocao, error) {
	var p domain.PedidoAdocao
	adotante, err := s.adocoes.BuscarAdotantePorUsuario(ctx, usuarioID)
	if errors.Is(err, domain.ErrNaoEncontrado) {
		return p, domain.ErrRegra{Mensagem: "preencha seu cadastro de adotante antes de pedir uma adoção"}
	}
	if err != nil {
		return p, err
	}
	if adotante.StatusTriagem == domain.TriagemReprovado {
		return p, domain.ErrRegra{Mensagem: "sua triagem foi reprovada; fale com o abrigo"}
	}

	animal, err := s.animais.BuscarPorID(ctx, animalID)
	if err != nil {
		return p, err
	}
	if animal.Status != domain.StatusDisponivel { // RN05
		return p, domain.ErrConflito{Mensagem: "este animal não está disponível para adoção"}
	}
	// O animal não é reservado: segue no catálogo e pode receber outros pedidos até a aprovação.

	p = domain.PedidoAdocao{AdotanteID: adotante.ID, AnimalID: animalID}
	if err := s.adocoes.CriarPedido(ctx, &p); err != nil {
		return p, err
	}
	p.AnimalNome, p.AdotanteNome = animal.Nome, adotante.Nome
	return p, nil
}

// ---------- Triagem do pedido ----------

// Triagem mostra à equipe o resultado das regras, antes de aprovar.
func (s *AdocaoService) Triagem(ctx context.Context, pedidoID int64) (triagem.Resultado, error) {
	p, err := s.adocoes.BuscarPedido(ctx, pedidoID)
	if err != nil {
		return triagem.Resultado{}, err
	}
	caso, _, err := s.montarCaso(ctx, p)
	if err != nil {
		return triagem.Resultado{}, err
	}
	return s.avaliador.Avaliar(caso), nil
}

func (s *AdocaoService) montarCaso(ctx context.Context, p domain.PedidoAdocao) (triagem.Caso, domain.Animal, error) {
	adotante, err := s.adocoes.BuscarAdotante(ctx, p.AdotanteID)
	if err != nil {
		return triagem.Caso{}, domain.Animal{}, err
	}
	animal, err := s.animais.BuscarPorID(ctx, p.AnimalID)
	if err != nil {
		return triagem.Caso{}, animal, err
	}
	devolucoes, err := s.adocoes.ContarDevolucoes(ctx, adotante.ID)
	if err != nil {
		return triagem.Caso{}, animal, err
	}
	return triagem.Caso{Adotante: adotante, Animal: animal, DevolucoesAnteriores: devolucoes}, animal, nil
}

// ---------- Aprovar (HU06, RN06, RN08) ----------

// Aprovar também recusa, na mesma transação, os outros pedidos em análise do animal.

func (s *AdocaoService) Aprovar(ctx context.Context, pedidoID int64) (domain.Adocao, error) {
	var adocao domain.Adocao
	p, err := s.adocoes.BuscarPedido(ctx, pedidoID)
	if err != nil {
		return adocao, err
	}
	if p.Status != domain.PedidoEmAnalise {
		return adocao, domain.ErrConflito{Mensagem: "este pedido já foi aprovado ou recusado"}
	}

	caso, animal, err := s.montarCaso(ctx, p)
	if err != nil {
		return adocao, err
	}
	if r := s.avaliador.Avaliar(caso); !r.Aprovado {
		return adocao, domain.ErrRegra{Mensagem: "a triagem não aprovou: " + strings.Join(r.Motivos, "; ")}
	}
	if _, err := animal.Status.IrPara(domain.StatusAdotado); err != nil {
		return adocao, err
	}
	entrada, err := s.entradaAberta(ctx, animal.ID)
	if err != nil {
		return adocao, err
	}

	adocao = domain.Adocao{
		PedidoID: p.ID, AnimalID: animal.ID, AdotanteID: p.AdotanteID, EntradaID: entrada.ID, Data: s.agora(),
		AnimalNome: animal.Nome, AdotanteNome: caso.Adotante.Nome,
	}
	if err := s.adocoes.AprovarPedido(ctx, &adocao); err != nil {
		return adocao, err
	}
	s.publicar(events.AdocaoAprovada, adocao.AnimalID, adocao.AdotanteID, "")
	return adocao, nil
}

func (s *AdocaoService) entradaAberta(ctx context.Context, animalID int64) (domain.Entrada, error) {
	entradas, err := s.animais.ListarEntradas(ctx, animalID)
	if err != nil {
		return domain.Entrada{}, err
	}
	for _, e := range entradas {
		if e.Aberta() {
			return e, nil
		}
	}
	return domain.Entrada{}, domain.ErrConflito{Mensagem: "o animal não tem entrada aberta no abrigo"}
}

// ---------- Recusar ----------

// Recusar: o motivo é opcional; quando vem, é guardado e o adotante o vê na área dele.
func (s *AdocaoService) Recusar(ctx context.Context, pedidoID int64, motivo string) (domain.PedidoAdocao, error) {
	motivo = strings.TrimSpace(motivo)
	p, err := s.adocoes.BuscarPedido(ctx, pedidoID)
	if err != nil {
		return p, err
	}
	if p.Status != domain.PedidoEmAnalise {
		return p, domain.ErrConflito{Mensagem: "este pedido já foi aprovado ou recusado"}
	}
	if err := s.adocoes.RecusarPedido(ctx, p.ID, motivo); err != nil {
		return p, err
	}
	p.Status, p.MotivoRecusa = domain.PedidoRecusado, motivo
	s.publicar(events.PedidoRecusado, p.AnimalID, p.AdotanteID, motivo)
	return p, nil
}

// ---------- Devolver (HU07, RN09) ----------

type DadosDevolucao struct {
	Motivo        domain.MotivoDevolucao
	Detalhe       string
	CondicaoSaude domain.CondicaoSaude // como o animal voltou (RN01 vale para toda entrada)
}

func (s *AdocaoService) Devolver(ctx context.Context, adocaoID int64, dados DadosDevolucao) (domain.Devolucao, domain.Entrada, error) {
	var (
		d domain.Devolucao
		e domain.Entrada
	)
	dados.Detalhe = strings.TrimSpace(dados.Detalhe)
	switch {
	case dados.Motivo == "":
		return d, e, domain.ErrValidacao{Mensagem: "escolha o motivo da devolução"}
	case !dados.Motivo.Valido():
		return d, e, domain.ErrValidacao{Mensagem: "motivo inválido: use comportamento, saude, incompatibilidade, mudanca ou outro"}
	case dados.Motivo == domain.MotivoOutro && dados.Detalhe == "":
		return d, e, domain.ErrValidacao{Mensagem: "com motivo 'outro', descreva o motivo no detalhe"}
	case dados.CondicaoSaude == "":
		return d, e, domain.ErrValidacao{Mensagem: "a condição de saúde é obrigatória"}
	case !dados.CondicaoSaude.Valido():
		return d, e, domain.ErrValidacao{Mensagem: "condição de saúde inválida"}
	}

	adocao, err := s.adocoes.BuscarAdocao(ctx, adocaoID)
	if err != nil {
		return d, e, err
	}
	if adocao.Devolucao != nil {
		return d, e, domain.ErrConflito{Mensagem: "esta adoção já tem devolução registrada"}
	}
	animal, err := s.animais.BuscarPorID(ctx, adocao.AnimalID)
	if err != nil {
		return d, e, err
	}
	if animal.Status != domain.StatusAdotado {
		return d, e, domain.ErrConflito{Mensagem: fmt.Sprintf("o animal não está como adotado (status: %s)", animal.Status)}
	}
	novo, err := animal.Status.IrPara(domain.StatusInicial(dados.CondicaoSaude)) // RN13
	if err != nil {
		return d, e, err
	}

	agora := s.agora()
	d = domain.Devolucao{AdocaoID: adocao.ID, AdotanteID: adocao.AdotanteID, Data: agora, Motivo: dados.Motivo, Detalhe: dados.Detalhe}
	e = domain.Entrada{AnimalID: animal.ID, DataHora: agora, Origem: domain.OrigemDevolucao, CondicaoSaude: dados.CondicaoSaude}
	if err := s.adocoes.RegistrarDevolucao(ctx, &d, &e, novo); err != nil {
		return d, e, err
	}
	s.publicar(events.DevolucaoRegistrada, animal.ID, adocao.AdotanteID, string(dados.Motivo))
	return d, e, nil
}

// ---------- Listagens com regra de dono (HU12) ----------

// adotanteDoUsuario: id do cadastro do adotante logado; 0 se ele ainda não tem cadastro.
func (s *AdocaoService) adotanteDoUsuario(ctx context.Context, usuarioID int64) (int64, error) {
	a, err := s.adocoes.BuscarAdotantePorUsuario(ctx, usuarioID)
	if errors.Is(err, domain.ErrNaoEncontrado) {
		return 0, nil
	}
	return a.ID, err
}

// ListarPedidos: a equipe vê todos; o adotante só os seus.
func (s *AdocaoService) ListarPedidos(ctx context.Context, usuarioID int64, ehEquipe bool, status domain.StatusPedido) ([]domain.PedidoAdocao, error) {
	if status != "" && !status.Valido() {
		return nil, domain.ErrValidacao{Mensagem: "status de pedido inválido"}
	}
	f := repository.FiltroPedidos{Status: status}
	if !ehEquipe {
		id, err := s.adotanteDoUsuario(ctx, usuarioID)
		if err != nil || id == 0 {
			return []domain.PedidoAdocao{}, err
		}
		f.AdotanteID = id
	}
	return s.adocoes.ListarPedidos(ctx, f)
}

// ListarAdocoes: a equipe vê todas; o adotante só as suas.
func (s *AdocaoService) ListarAdocoes(ctx context.Context, usuarioID int64, ehEquipe bool) ([]domain.Adocao, error) {
	var adotanteID int64
	if !ehEquipe {
		id, err := s.adotanteDoUsuario(ctx, usuarioID)
		if err != nil || id == 0 {
			return []domain.Adocao{}, err
		}
		adotanteID = id
	}
	return s.adocoes.ListarAdocoes(ctx, adotanteID)
}

// publicar avisa os assinantes. Só é chamado DEPOIS que a transação deu certo.
func (s *AdocaoService) publicar(tipo events.Tipo, animalID, adotanteID int64, detalhe string) {
	if s.eventos == nil {
		return
	}
	s.eventos.Notificar(events.Evento{Tipo: tipo, Momento: s.agora(), AnimalID: animalID, AdotanteID: adotanteID, Detalhe: detalhe})
}
