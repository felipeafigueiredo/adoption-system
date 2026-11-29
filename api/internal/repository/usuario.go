// Package repository define COMO os dados são guardados.
// Os services dependem só das interfaces daqui (princípio da inversão de dependência);
// quem escolhe a implementação concreta (Postgres ou memória) é o main.go ou o teste.
package repository

import (
	"context"

	"adocao/internal/domain"
)

// UsuarioRepository é o contrato de acesso aos usuários.
type UsuarioRepository interface {
	// Criar grava o usuário e preenche ID e CriadoEm. Devolve ErrEmailEmUso se o e-mail já existe.
	Criar(ctx context.Context, u *domain.Usuario) error
	// BuscarPorEmail e BuscarPorID devolvem ErrNaoEncontrado quando não acham.
	BuscarPorEmail(ctx context.Context, email string) (domain.Usuario, error)
	BuscarPorID(ctx context.Context, id int64) (domain.Usuario, error)
	ExisteAdmin(ctx context.Context) (bool, error)
}
