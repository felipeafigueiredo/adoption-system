package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"adocao/internal/domain"
)

// codigoViolacaoUnica é o código de erro do Postgres para "valor duplicado em coluna UNIQUE".
const codigoViolacaoUnica = "23505"

// UsuarioPostgres implementa UsuarioRepository com SQL.
// Todas as consultas usam parâmetros ($1, $2...) para evitar SQL injection.
type UsuarioPostgres struct {
	db *sql.DB
}

func NovoUsuarioPostgres(db *sql.DB) *UsuarioPostgres {
	return &UsuarioPostgres{db: db}
}

func (r *UsuarioPostgres) Criar(ctx context.Context, u *domain.Usuario) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO usuario (email, senha_hash, papel, ativo)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, criado_em`,
		u.Email, u.SenhaHash, u.Papel, u.Ativo,
	).Scan(&u.ID, &u.CriadoEm)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == codigoViolacaoUnica {
		return domain.ErrEmailEmUso
	}
	return err
}

func (r *UsuarioPostgres) BuscarPorEmail(ctx context.Context, email string) (domain.Usuario, error) {
	return r.buscar(ctx, `WHERE email = $1`, email)
}

func (r *UsuarioPostgres) BuscarPorID(ctx context.Context, id int64) (domain.Usuario, error) {
	return r.buscar(ctx, `WHERE id = $1`, id)
}

func (r *UsuarioPostgres) ExisteAdmin(ctx context.Context) (bool, error) {
	var existe bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM usuario WHERE papel = 'admin')`).Scan(&existe)
	return existe, err
}

// buscar recebe só o trecho WHERE, sempre escrito no código (nunca vindo do usuário).
func (r *UsuarioPostgres) buscar(ctx context.Context, where string, arg any) (domain.Usuario, error) {
	var u domain.Usuario
	err := r.db.QueryRowContext(ctx,
		`SELECT id, email, senha_hash, papel, ativo, criado_em FROM usuario `+where, arg,
	).Scan(&u.ID, &u.Email, &u.SenhaHash, &u.Papel, &u.Ativo, &u.CriadoEm)
	if errors.Is(err, sql.ErrNoRows) {
		return u, domain.ErrNaoEncontrado
	}
	return u, err
}
