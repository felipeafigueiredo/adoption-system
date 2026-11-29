package repository

import (
	"context"
	"sort"
	"sync"

	"adocao/internal/domain"
)

// AdocaoMemoria é o repositório falso dos testes. Ele mexe nos animais e entradas
// de um AnimalMemoria, como as transações do Postgres mexem nas duas tabelas.
// Ordem dos travamentos: primeiro r.mu, depois r.animais.mu (sempre a mesma, para não travar).
type AdocaoMemoria struct {
	mu         sync.Mutex
	animais    *AnimalMemoria
	adotantes  map[int64]domain.Adotante
	pedidos    map[int64]domain.PedidoAdocao
	adocoes    map[int64]domain.Adocao
	devolucoes map[int64]domain.Devolucao // chave: id da adoção
	proximoID  int64
}

func NovoAdocaoMemoria(animais *AnimalMemoria) *AdocaoMemoria {
	return &AdocaoMemoria{
		animais: animais, adotantes: map[int64]domain.Adotante{}, pedidos: map[int64]domain.PedidoAdocao{},
		adocoes: map[int64]domain.Adocao{}, devolucoes: map[int64]domain.Devolucao{}, proximoID: 1,
	}
}

func (r *AdocaoMemoria) novoID() int64 {
	id := r.proximoID
	r.proximoID++
	return id
}

// ---------- Adotantes ----------

func (r *AdocaoMemoria) SalvarAdotante(_ context.Context, a *domain.Adotante) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	a.ID = 0
	for _, existente := range r.adotantes {
		if existente.CPF == a.CPF && existente.UsuarioID != a.UsuarioID {
			return erroCPFEmUso
		}
		if existente.UsuarioID == a.UsuarioID {
			a.ID = existente.ID
		}
	}
	if a.ID == 0 {
		a.ID = r.novoID()
	}
	r.adotantes[a.ID] = *a
	return nil
}

func (r *AdocaoMemoria) BuscarAdotante(_ context.Context, id int64) (domain.Adotante, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.adotantes[id]
	if !ok {
		return a, domain.ErrNaoEncontrado
	}
	return a, nil
}

func (r *AdocaoMemoria) BuscarAdotantePorUsuario(_ context.Context, usuarioID int64) (domain.Adotante, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, a := range r.adotantes {
		if a.UsuarioID == usuarioID {
			return a, nil
		}
	}
	return domain.Adotante{}, domain.ErrNaoEncontrado
}

func (r *AdocaoMemoria) ListarAdotantes(_ context.Context, triagem domain.StatusTriagem) ([]domain.Adotante, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lista := []domain.Adotante{}
	for _, a := range r.adotantes {
		if triagem == "" || a.StatusTriagem == triagem {
			lista = append(lista, a)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	return lista, nil
}

func (r *AdocaoMemoria) MudarTriagem(_ context.Context, adotanteID int64, status domain.StatusTriagem) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.adotantes[adotanteID]
	if !ok {
		return domain.ErrNaoEncontrado
	}
	a.StatusTriagem = status
	r.adotantes[adotanteID] = a
	return nil
}

func (r *AdocaoMemoria) ContarDevolucoes(_ context.Context, adotanteID int64) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, d := range r.devolucoes {
		if d.AdotanteID == adotanteID {
			n++
		}
	}
	return n, nil
}

// ---------- Pedidos ----------

func (r *AdocaoMemoria) CriarPedido(_ context.Context, p *domain.PedidoAdocao) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, outro := range r.pedidos {
		if outro.AnimalID == p.AnimalID && outro.Status == domain.PedidoEmAnalise {
			return erroPedidoEmAnalise
		}
	}
	r.animais.mu.Lock()
	defer r.animais.mu.Unlock()
	if err := r.animais.mudarStatus(p.AnimalID, domain.StatusDisponivel, domain.StatusReservado); err != nil {
		return err
	}
	p.ID = r.novoID()
	p.Status = domain.PedidoEmAnalise
	r.pedidos[p.ID] = *p
	return nil
}

func (r *AdocaoMemoria) BuscarPedido(_ context.Context, id int64) (domain.PedidoAdocao, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.pedidos[id]
	if !ok {
		return p, domain.ErrNaoEncontrado
	}
	return r.completarPedido(p), nil
}

func (r *AdocaoMemoria) ListarPedidos(_ context.Context, f FiltroPedidos) ([]domain.PedidoAdocao, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lista := []domain.PedidoAdocao{}
	for _, p := range r.pedidos {
		if (f.AdotanteID == 0 || p.AdotanteID == f.AdotanteID) && (f.Status == "" || p.Status == f.Status) {
			lista = append(lista, r.completarPedido(p))
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID > lista[j].ID })
	return lista, nil
}

// completarPedido preenche os nomes, como o JOIN do Postgres. Chamar com r.mu travado.
func (r *AdocaoMemoria) completarPedido(p domain.PedidoAdocao) domain.PedidoAdocao {
	r.animais.mu.Lock()
	p.AnimalNome = r.animais.animais[p.AnimalID].Nome
	r.animais.mu.Unlock()
	p.AdotanteNome = r.adotantes[p.AdotanteID].Nome
	return p
}

func (r *AdocaoMemoria) decidirPedido(id int64, para domain.StatusPedido, motivo string) error {
	p, ok := r.pedidos[id]
	if !ok || p.Status != domain.PedidoEmAnalise {
		return erroPedidoDecidido
	}
	p.Status = para
	p.MotivoRecusa = motivo
	r.pedidos[id] = p
	return nil
}

func (r *AdocaoMemoria) AprovarPedido(_ context.Context, a *domain.Adocao) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.animais.mu.Lock()
	defer r.animais.mu.Unlock()

	// Confere tudo ANTES de gravar qualquer coisa: é o "tudo ou nada" da memória.
	p, ok := r.pedidos[a.PedidoID]
	if !ok || p.Status != domain.PedidoEmAnalise {
		return erroPedidoDecidido
	}
	e := r.animais.entradas[a.EntradaID]
	if e.Desfecho != nil {
		return erroEntradaComDesfecho
	}
	if err := r.animais.mudarStatus(a.AnimalID, domain.StatusReservado, domain.StatusAdotado); err != nil {
		return err
	}
	_ = r.decidirPedido(a.PedidoID, domain.PedidoAprovado, "")
	e.Desfecho = &domain.Desfecho{ID: r.animais.novoID(), EntradaID: e.ID, Tipo: domain.DesfechoAdocao, Data: a.Data}
	r.animais.entradas[e.ID] = e
	a.ID = r.novoID()
	r.adocoes[a.ID] = *a
	return nil
}

func (r *AdocaoMemoria) RecusarPedido(_ context.Context, pedidoID, animalID int64, motivo string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.animais.mu.Lock()
	defer r.animais.mu.Unlock()
	if p, ok := r.pedidos[pedidoID]; !ok || p.Status != domain.PedidoEmAnalise {
		return erroPedidoDecidido
	}
	if err := r.animais.mudarStatus(animalID, domain.StatusReservado, domain.StatusDisponivel); err != nil {
		return err
	}
	return r.decidirPedido(pedidoID, domain.PedidoRecusado, motivo)
}

// ---------- Adoções e devoluções ----------

func (r *AdocaoMemoria) completarAdocao(a domain.Adocao) domain.Adocao {
	if d, ok := r.devolucoes[a.ID]; ok {
		a.Devolucao = &d
	}
	r.animais.mu.Lock()
	a.AnimalNome = r.animais.animais[a.AnimalID].Nome
	r.animais.mu.Unlock()
	a.AdotanteNome = r.adotantes[a.AdotanteID].Nome
	return a
}

func (r *AdocaoMemoria) BuscarAdocao(_ context.Context, id int64) (domain.Adocao, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.adocoes[id]
	if !ok {
		return a, domain.ErrNaoEncontrado
	}
	return r.completarAdocao(a), nil
}

func (r *AdocaoMemoria) ListarAdocoes(_ context.Context, adotanteID int64) ([]domain.Adocao, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lista := []domain.Adocao{}
	for _, a := range r.adocoes {
		if adotanteID == 0 || a.AdotanteID == adotanteID {
			lista = append(lista, r.completarAdocao(a))
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID > lista[j].ID })
	return lista, nil
}

func (r *AdocaoMemoria) RegistrarDevolucao(_ context.Context, d *domain.Devolucao, e *domain.Entrada, para domain.StatusAnimal) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ja := r.devolucoes[d.AdocaoID]; ja {
		return erroAdocaoDevolvida
	}
	r.animais.mu.Lock()
	defer r.animais.mu.Unlock()
	if err := r.animais.mudarStatus(e.AnimalID, domain.StatusAdotado, para); err != nil {
		return err
	}
	d.ID = r.novoID()
	r.devolucoes[d.AdocaoID] = *d
	e.DevolucaoID = &d.ID
	e.ID = r.animais.novoID()
	r.animais.entradas[e.ID] = *e
	return nil
}
