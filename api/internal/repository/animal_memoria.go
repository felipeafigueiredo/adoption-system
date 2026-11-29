package repository

import (
	"context"
	"sort"
	"sync"

	"adocao/internal/domain"
)

// AnimalMemoria é o repositório falso usado nos testes de unidade do service.
// Segue o mesmo contrato do AnimalPostgres, inclusive o compare-and-set de status.
type AnimalMemoria struct {
	mu            sync.Mutex
	animais       map[int64]domain.Animal
	entradas      map[int64]domain.Entrada
	procedimentos []domain.Procedimento
	proximoID     int64
}

func NovoAnimalMemoria() *AnimalMemoria {
	return &AnimalMemoria{animais: map[int64]domain.Animal{}, entradas: map[int64]domain.Entrada{}, proximoID: 1}
}

func (r *AnimalMemoria) novoID() int64 {
	id := r.proximoID
	r.proximoID++
	return id
}

func (r *AnimalMemoria) CriarComEntrada(_ context.Context, a *domain.Animal, e *domain.Entrada) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	a.ID = r.novoID()
	r.animais[a.ID] = *a
	e.AnimalID = a.ID
	e.ID = r.novoID()
	r.entradas[e.ID] = *e
	return nil
}

func (r *AnimalMemoria) BuscarPorID(_ context.Context, id int64) (domain.Animal, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.animais[id]
	if !ok {
		return a, domain.ErrNaoEncontrado
	}
	return a, nil
}

func (r *AnimalMemoria) Listar(_ context.Context, f FiltroAnimais) ([]domain.Animal, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lista := []domain.Animal{}
	for _, a := range r.animais {
		if (f.Status == "" || a.Status == f.Status) && (f.Especie == "" || a.Especie == f.Especie) {
			lista = append(lista, a)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	return lista, nil
}

func (r *AnimalMemoria) Atualizar(_ context.Context, a domain.Animal) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	atual, ok := r.animais[a.ID]
	if !ok {
		return domain.ErrNaoEncontrado
	}
	a.Status = atual.Status // Atualizar não mexe no status
	r.animais[a.ID] = a
	return nil
}

func (r *AnimalMemoria) MudarStatus(_ context.Context, id int64, de, para domain.StatusAnimal) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.mudarStatus(id, de, para)
}

func (r *AnimalMemoria) mudarStatus(id int64, de, para domain.StatusAnimal) error {
	a, ok := r.animais[id]
	if !ok || a.Status != de {
		return erroStatusMudou
	}
	a.Status = para
	r.animais[id] = a
	return nil
}

func (r *AnimalMemoria) BuscarEntrada(_ context.Context, id int64) (domain.Entrada, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.entradas[id]
	if !ok {
		return e, domain.ErrNaoEncontrado
	}
	return e, nil
}

func (r *AnimalMemoria) ListarEntradas(_ context.Context, animalID int64) ([]domain.Entrada, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lista := []domain.Entrada{}
	for _, e := range r.entradas {
		if e.AnimalID == animalID {
			lista = append(lista, e)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].DataHora.After(lista[j].DataHora) })
	return lista, nil
}

func (r *AnimalMemoria) RegistrarEntrada(_ context.Context, e *domain.Entrada, de, para domain.StatusAnimal) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.mudarStatus(e.AnimalID, de, para); err != nil {
		return err
	}
	e.ID = r.novoID()
	r.entradas[e.ID] = *e
	return nil
}

func (r *AnimalMemoria) RegistrarDesfecho(_ context.Context, d *domain.Desfecho, animalID int64, de, para domain.StatusAnimal) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	e := r.entradas[d.EntradaID]
	if e.Desfecho != nil {
		return domain.ErrConflito{Mensagem: "esta entrada já tem desfecho"}
	}
	if err := r.mudarStatus(animalID, de, para); err != nil {
		return err
	}
	d.ID = r.novoID()
	copia := *d
	e.Desfecho = &copia
	r.entradas[e.ID] = e
	return nil
}

func (r *AnimalMemoria) ListarProcedimentos(_ context.Context, animalID int64) ([]domain.Procedimento, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lista := []domain.Procedimento{}
	for _, p := range r.procedimentos {
		if p.AnimalID == animalID {
			lista = append(lista, p)
		}
	}
	return lista, nil
}

func (r *AnimalMemoria) RegistrarProcedimento(_ context.Context, p *domain.Procedimento, castrar bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p.ID = r.novoID()
	r.procedimentos = append(r.procedimentos, *p)
	if castrar {
		a := r.animais[p.AnimalID]
		a.Castracao = domain.CastracaoSim
		r.animais[p.AnimalID] = a
	}
	return nil
}
