package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"adocao/internal/domain"
)

type AnimalPostgres struct {
	db *sql.DB
}

func NovoAnimalPostgres(db *sql.DB) *AnimalPostgres {
	return &AnimalPostgres{db: db}
}

// executor é o que *sql.DB e *sql.Tx têm em comum. Permite usar as mesmas
// funções dentro e fora de uma transação.
type executor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func (r *AnimalPostgres) emTransacao(ctx context.Context, fn func(tx *sql.Tx) error) error {
	return emTransacao(ctx, r.db, fn)
}

// emTransacao roda fn numa transação: se fn devolve erro, desfaz tudo (Rollback).
func emTransacao(ctx context.Context, db *sql.DB, fn func(tx *sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// ---------- Animal ----------

const colunasAnimal = `id, nome, especie, filhote, sexo, castracao, raca_principal,
	cor_principal, cor_secundaria, data_nascimento, nascimento_estimado, foto_url, status`

func lerAnimal(scan func(...any) error) (domain.Animal, error) {
	var a domain.Animal
	err := scan(&a.ID, &a.Nome, &a.Especie, &a.Filhote, &a.Sexo, &a.Castracao, &a.RacaPrincipal,
		&a.CorPrincipal, &a.CorSecundaria, &a.DataNascimento, &a.NascimentoEstimado, &a.FotoURL, &a.Status)
	return a, err
}

func (r *AnimalPostgres) CriarComEntrada(ctx context.Context, a *domain.Animal, e *domain.Entrada) error {
	return r.emTransacao(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx,
			`INSERT INTO animal (nome, especie, filhote, sexo, castracao, raca_principal, cor_principal,
			                     cor_secundaria, data_nascimento, nascimento_estimado, foto_url, status)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id`,
			a.Nome, a.Especie, a.Filhote, a.Sexo, a.Castracao, a.RacaPrincipal, a.CorPrincipal,
			a.CorSecundaria, a.DataNascimento, a.NascimentoEstimado, a.FotoURL, a.Status,
		).Scan(&a.ID)
		if err != nil {
			return err
		}
		e.AnimalID = a.ID
		return inserirEntrada(ctx, tx, e)
	})
}

func (r *AnimalPostgres) BuscarPorID(ctx context.Context, id int64) (domain.Animal, error) {
	a, err := lerAnimal(r.db.QueryRowContext(ctx,
		`SELECT `+colunasAnimal+` FROM animal WHERE id = $1`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return a, domain.ErrNaoEncontrado
	}
	return a, err
}

func (r *AnimalPostgres) Listar(ctx context.Context, f FiltroAnimais) ([]domain.Animal, error) {
	// Os filtros entram como parâmetros ($1, $2). "$1 = ''" desliga o filtro quando vazio.
	linhas, err := r.db.QueryContext(ctx,
		`SELECT `+colunasAnimal+` FROM animal
		 WHERE ($1 = '' OR status::text = $1)
		   AND ($2 = '' OR especie::text = $2)
		 ORDER BY id`,
		string(f.Status), string(f.Especie))
	if err != nil {
		return nil, err
	}
	defer linhas.Close()

	animais := []domain.Animal{}
	for linhas.Next() {
		a, err := lerAnimal(linhas.Scan)
		if err != nil {
			return nil, err
		}
		animais = append(animais, a)
	}
	return animais, linhas.Err()
}

func (r *AnimalPostgres) Atualizar(ctx context.Context, a domain.Animal) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE animal SET nome=$2, especie=$3, filhote=$4, sexo=$5, castracao=$6, raca_principal=$7,
		        cor_principal=$8, cor_secundaria=$9, data_nascimento=$10, nascimento_estimado=$11, foto_url=$12
		 WHERE id = $1`,
		a.ID, a.Nome, a.Especie, a.Filhote, a.Sexo, a.Castracao, a.RacaPrincipal,
		a.CorPrincipal, a.CorSecundaria, a.DataNascimento, a.NascimentoEstimado, a.FotoURL)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNaoEncontrado
	}
	return nil
}

func (r *AnimalPostgres) MudarStatus(ctx context.Context, id int64, de, para domain.StatusAnimal) error {
	return mudarStatus(ctx, r.db, id, de, para)
}

// mudarStatus é o compare-and-set: só atualiza se o status atual ainda for "de".
func mudarStatus(ctx context.Context, ex executor, id int64, de, para domain.StatusAnimal) error {
	res, err := ex.ExecContext(ctx,
		`UPDATE animal SET status = $3 WHERE id = $1 AND status = $2`, id, de, para)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return erroStatusMudou
	}
	return nil
}

// ---------- Entradas e desfechos ----------

func inserirEntrada(ctx context.Context, ex executor, e *domain.Entrada) error {
	end := e.Endereco
	// NULLIF transforma CEP vazio em NULL (a coluna aceita NULL ou 8 dígitos).
	return ex.QueryRowContext(ctx,
		`INSERT INTO entrada (animal_id, data_hora, origem, condicao_saude,
		                      logradouro, numero, bairro, cidade, uf, cep, devolucao_id)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NULLIF($10,''),$11) RETURNING id`,
		e.AnimalID, e.DataHora, e.Origem, e.CondicaoSaude,
		end.Logradouro, end.Numero, end.Bairro, end.Cidade, end.UF, end.CEP, e.DevolucaoID,
	).Scan(&e.ID)
}

// A consulta junta cada entrada com seu desfecho (LEFT JOIN: entradas sem desfecho também vêm).
const selectEntrada = `
	SELECT e.id, e.animal_id, e.data_hora, e.origem, e.condicao_saude,
	       e.logradouro, e.numero, e.bairro, e.cidade, e.uf, COALESCE(e.cep, ''), e.devolucao_id,
	       d.id, d.tipo, d.data
	FROM entrada e
	LEFT JOIN desfecho d ON d.entrada_id = e.id`

func lerEntrada(scan func(...any) error) (domain.Entrada, error) {
	var (
		e         domain.Entrada
		devolucao sql.NullInt64
		dID       sql.NullInt64
		dTipo     sql.NullString
		dData     sql.NullTime
	)
	err := scan(&e.ID, &e.AnimalID, &e.DataHora, &e.Origem, &e.CondicaoSaude,
		&e.Endereco.Logradouro, &e.Endereco.Numero, &e.Endereco.Bairro, &e.Endereco.Cidade,
		&e.Endereco.UF, &e.Endereco.CEP, &devolucao, &dID, &dTipo, &dData)
	if err != nil {
		return e, err
	}
	e.Endereco.UF = strings.TrimSpace(e.Endereco.UF) // CHAR(2) completa com espaços
	if devolucao.Valid {
		e.DevolucaoID = &devolucao.Int64
	}
	if dID.Valid {
		e.Desfecho = &domain.Desfecho{ID: dID.Int64, EntradaID: e.ID, Tipo: domain.TipoDesfecho(dTipo.String), Data: dData.Time}
	}
	return e, nil
}

func (r *AnimalPostgres) BuscarEntrada(ctx context.Context, id int64) (domain.Entrada, error) {
	e, err := lerEntrada(r.db.QueryRowContext(ctx, selectEntrada+` WHERE e.id = $1`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return e, domain.ErrNaoEncontrado
	}
	return e, err
}

func (r *AnimalPostgres) ListarEntradas(ctx context.Context, animalID int64) ([]domain.Entrada, error) {
	linhas, err := r.db.QueryContext(ctx,
		selectEntrada+` WHERE e.animal_id = $1 ORDER BY e.data_hora DESC, e.id DESC`, animalID)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()

	entradas := []domain.Entrada{}
	for linhas.Next() {
		e, err := lerEntrada(linhas.Scan)
		if err != nil {
			return nil, err
		}
		entradas = append(entradas, e)
	}
	return entradas, linhas.Err()
}

func (r *AnimalPostgres) RegistrarEntrada(ctx context.Context, e *domain.Entrada, de, para domain.StatusAnimal) error {
	return r.emTransacao(ctx, func(tx *sql.Tx) error {
		if err := mudarStatus(ctx, tx, e.AnimalID, de, para); err != nil {
			return err
		}
		return inserirEntrada(ctx, tx, e)
	})
}

func (r *AnimalPostgres) RegistrarDesfecho(ctx context.Context, d *domain.Desfecho, animalID int64, de, para domain.StatusAnimal) error {
	return r.emTransacao(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx,
			`INSERT INTO desfecho (entrada_id, tipo, data) VALUES ($1, $2, $3) RETURNING id`,
			d.EntradaID, d.Tipo, d.Data).Scan(&d.ID)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == codigoViolacaoUnica {
			return domain.ErrConflito{Mensagem: "esta entrada já tem desfecho"}
		}
		if err != nil {
			return err
		}
		return mudarStatus(ctx, tx, animalID, de, para)
	})
}

// ---------- Procedimentos ----------

func (r *AnimalPostgres) ListarProcedimentos(ctx context.Context, animalID int64) ([]domain.Procedimento, error) {
	linhas, err := r.db.QueryContext(ctx,
		`SELECT id, animal_id, tipo, descricao, data FROM procedimento
		 WHERE animal_id = $1 ORDER BY data DESC, id DESC`, animalID)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()

	procs := []domain.Procedimento{}
	for linhas.Next() {
		var p domain.Procedimento
		if err := linhas.Scan(&p.ID, &p.AnimalID, &p.Tipo, &p.Descricao, &p.Data); err != nil {
			return nil, err
		}
		procs = append(procs, p)
	}
	return procs, linhas.Err()
}

func (r *AnimalPostgres) RegistrarProcedimento(ctx context.Context, p *domain.Procedimento, castrar bool) error {
	return r.emTransacao(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx,
			`INSERT INTO procedimento (animal_id, tipo, descricao, data) VALUES ($1,$2,$3,$4) RETURNING id`,
			p.AnimalID, p.Tipo, p.Descricao, p.Data).Scan(&p.ID)
		if err != nil || !castrar {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE animal SET castracao = 'sim' WHERE id = $1`, p.AnimalID)
		return err
	})
}
