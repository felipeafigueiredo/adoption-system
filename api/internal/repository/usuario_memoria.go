package repository

import (
	"context"
	"sync"
	"time"

	"adocao/internal/domain"
)

// UsuarioMemoria é um repositório falso, em memória, usado nos testes de unidade.
// Ele cumpre o mesmo contrato do UsuarioPostgres (princípio de Liskov): o service
// não percebe a diferença, e os testes rodam sem banco e em milissegundos.
type UsuarioMemoria struct {
	mu       sync.Mutex
	usuarios map[int64]domain.Usuario
	proximo  int64
}

func NovoUsuarioMemoria() *UsuarioMemoria {
	return &UsuarioMemoria{usuarios: map[int64]domain.Usuario{}, proximo: 1}
}

func (r *UsuarioMemoria) Criar(_ context.Context, u *domain.Usuario) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existente := range r.usuarios {
		if existente.Email == u.Email {
			return domain.ErrEmailEmUso
		}
	}
	u.ID = r.proximo
	u.CriadoEm = time.Now()
	r.proximo++
	r.usuarios[u.ID] = *u
	return nil
}

func (r *UsuarioMemoria) BuscarPorEmail(_ context.Context, email string) (domain.Usuario, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.usuarios {
		if u.Email == email {
			return u, nil
		}
	}
	return domain.Usuario{}, domain.ErrNaoEncontrado
}

func (r *UsuarioMemoria) BuscarPorID(_ context.Context, id int64) (domain.Usuario, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.usuarios[id]
	if !ok {
		return domain.Usuario{}, domain.ErrNaoEncontrado
	}
	return u, nil
}

func (r *UsuarioMemoria) ExisteAdmin(_ context.Context) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.usuarios {
		if u.Papel == domain.PapelAdmin {
			return true, nil
		}
	}
	return false, nil
}

// Desativar é um atalho só para testes.
func (r *UsuarioMemoria) Desativar(id int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u := r.usuarios[id]
	u.Ativo = false
	r.usuarios[id] = u
}
