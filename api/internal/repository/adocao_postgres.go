package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"adocao/internal/domain"
)

type AdocaoPostgres struct {
	db *sql.DB
}

func NovoAdocaoPostgres(db *sql.DB) *AdocaoPostgres {
	return &AdocaoPostgres{db: db}
}

func violacaoUnica(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == codigoViolacaoUnica
}

// ---------- Adotantes ----------

const selectAdotante = `
	SELECT ad.id, ad.usuario_id, u.email, ad.nome, ad.cpf, ad.telefone, ad.cidade,
	       ad.tipo_moradia, ad.tem_outros_pets, ad.status_triagem
	FROM adotante ad JOIN usuario u ON u.id = ad.usuario_id`

func lerAdotante(scan func(...any) error) (domain.Adotante, error) {
	var a domain.Adotante
	err := scan(&a.ID, &a.UsuarioID, &a.Email, &a.Nome, &a.CPF, &a.Telefone, &a.Cidade,
		&a.TipoMoradia, &a.TemOutrosPets, &a.StatusTriagem)
	return a, err
}

func (r *AdocaoPostgres) SalvarAdotante(ctx context.Context, a *domain.Adotante) error {
	// ON CONFLICT: se a conta já tem cadastro, atualiza em vez de criar outro.
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO adotante (usuario_id, nome, cpf, telefone, cidade, tipo_moradia, tem_outros_pets, status_triagem)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		 ON CONFLICT (usuario_id) DO UPDATE SET
		   nome = EXCLUDED.nome, cpf = EXCLUDED.cpf, telefone = EXCLUDED.telefone, cidade = EXCLUDED.cidade,
		   tipo_moradia = EXCLUDED.tipo_moradia, tem_outros_pets = EXCLUDED.tem_outros_pets,
		   status_triagem = EXCLUDED.status_triagem
		 RETURNING id`,
		a.UsuarioID, a.Nome, a.CPF, a.Telefone, a.Cidade, a.TipoMoradia, a.TemOutrosPets, a.StatusTriagem,
	).Scan(&a.ID)
	if violacaoUnica(err) {
		return erroCPFEmUso
	}
	return err
}

func (r *AdocaoPostgres) BuscarAdotante(ctx context.Context, id int64) (domain.Adotante, error) {
	return r.buscarAdotante(ctx, `WHERE ad.id = $1`, id)
}

func (r *AdocaoPostgres) BuscarAdotantePorUsuario(ctx context.Context, usuarioID int64) (domain.Adotante, error) {
	return r.buscarAdotante(ctx, `WHERE ad.usuario_id = $1`, usuarioID)
}

func (r *AdocaoPostgres) buscarAdotante(ctx context.Context, where string, arg any) (domain.Adotante, error) {
	a, err := lerAdotante(r.db.QueryRowContext(ctx, selectAdotante+" "+where, arg).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return a, domain.ErrNaoEncontrado
	}
	return a, err
}

func (r *AdocaoPostgres) ListarAdotantes(ctx context.Context, triagem domain.StatusTriagem) ([]domain.Adotante, error) {
	linhas, err := r.db.QueryContext(ctx,
		selectAdotante+` WHERE ($1 = '' OR ad.status_triagem::text = $1) ORDER BY ad.nome, ad.id`, string(triagem))
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []domain.Adotante{}
	for linhas.Next() {
		a, err := lerAdotante(linhas.Scan)
		if err != nil {
			return nil, err
		}
		lista = append(lista, a)
	}
	return lista, linhas.Err()
}

func (r *AdocaoPostgres) MudarTriagem(ctx context.Context, adotanteID int64, status domain.StatusTriagem) error {
	res, err := r.db.ExecContext(ctx, `UPDATE adotante SET status_triagem = $2 WHERE id = $1`, adotanteID, status)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNaoEncontrado
	}
	return nil
}

func (r *AdocaoPostgres) ContarDevolucoes(ctx context.Context, adotanteID int64) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM devolucao WHERE adotante_id = $1`, adotanteID).Scan(&n)
	return n, err
}

// ---------- Pedidos ----------

const selectPedido = `
	SELECT p.id, p.adotante_id, p.animal_id, p.status, p.criado_em, p.motivo_recusa, an.nome, ad.nome
	FROM pedido_adocao p
	JOIN animal an ON an.id = p.animal_id
	JOIN adotante ad ON ad.id = p.adotante_id`

func lerPedido(scan func(...any) error) (domain.PedidoAdocao, error) {
	var p domain.PedidoAdocao
	err := scan(&p.ID, &p.AdotanteID, &p.AnimalID, &p.Status, &p.CriadoEm, &p.MotivoRecusa, &p.AnimalNome, &p.AdotanteNome)
	return p, err
}

func (r *AdocaoPostgres) CriarPedido(ctx context.Context, p *domain.PedidoAdocao) error {
	return emTransacao(ctx, r.db, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx,
			`INSERT INTO pedido_adocao (adotante_id, animal_id, status) VALUES ($1, $2, 'em_analise')
			 RETURNING id, status, criado_em`,
			p.AdotanteID, p.AnimalID).Scan(&p.ID, &p.Status, &p.CriadoEm)
		if violacaoUnica(err) { // índice único parcial: um pedido em análise por animal (RN07)
			return erroPedidoEmAnalise
		}
		if err != nil {
			return err
		}
		return mudarStatus(ctx, tx, p.AnimalID, domain.StatusDisponivel, domain.StatusReservado)
	})
}

func (r *AdocaoPostgres) BuscarPedido(ctx context.Context, id int64) (domain.PedidoAdocao, error) {
	p, err := lerPedido(r.db.QueryRowContext(ctx, selectPedido+` WHERE p.id = $1`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return p, domain.ErrNaoEncontrado
	}
	return p, err
}

func (r *AdocaoPostgres) ListarPedidos(ctx context.Context, f FiltroPedidos) ([]domain.PedidoAdocao, error) {
	linhas, err := r.db.QueryContext(ctx,
		selectPedido+` WHERE ($1 = 0 OR p.adotante_id = $1) AND ($2 = '' OR p.status::text = $2)
		               ORDER BY p.criado_em DESC, p.id DESC`,
		f.AdotanteID, string(f.Status))
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []domain.PedidoAdocao{}
	for linhas.Next() {
		p, err := lerPedido(linhas.Scan)
		if err != nil {
			return nil, err
		}
		lista = append(lista, p)
	}
	return lista, linhas.Err()
}

// decidirPedido é o compare-and-set do pedido: só sai de "em_analise".
func decidirPedido(ctx context.Context, ex executor, id int64, para domain.StatusPedido, motivo string) error {
	res, err := ex.ExecContext(ctx,
		`UPDATE pedido_adocao SET status = $2, motivo_recusa = $3 WHERE id = $1 AND status = 'em_analise'`,
		id, para, motivo)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return erroPedidoDecidido
	}
	return nil
}

func (r *AdocaoPostgres) AprovarPedido(ctx context.Context, a *domain.Adocao) error {
	return emTransacao(ctx, r.db, func(tx *sql.Tx) error {
		if err := decidirPedido(ctx, tx, a.PedidoID, domain.PedidoAprovado, ""); err != nil {
			return err
		}
		err := tx.QueryRowContext(ctx,
			`INSERT INTO adocao (pedido_id, animal_id, adotante_id, entrada_id, data)
			 VALUES ($1,$2,$3,$4,$5) RETURNING id`,
			a.PedidoID, a.AnimalID, a.AdotanteID, a.EntradaID, a.Data).Scan(&a.ID)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO desfecho (entrada_id, tipo, data) VALUES ($1, 'adocao', $2)`, a.EntradaID, a.Data)
		if violacaoUnica(err) {
			return erroEntradaComDesfecho
		}
		if err != nil {
			return err
		}
		return mudarStatus(ctx, tx, a.AnimalID, domain.StatusReservado, domain.StatusAdotado)
	})
}

func (r *AdocaoPostgres) RecusarPedido(ctx context.Context, pedidoID, animalID int64, motivo string) error {
	return emTransacao(ctx, r.db, func(tx *sql.Tx) error {
		if err := decidirPedido(ctx, tx, pedidoID, domain.PedidoRecusado, motivo); err != nil {
			return err
		}
		return mudarStatus(ctx, tx, animalID, domain.StatusReservado, domain.StatusDisponivel)
	})
}

// ---------- Adoções e devoluções ----------

const selectAdocao = `
	SELECT a.id, a.pedido_id, a.animal_id, a.adotante_id, a.entrada_id, a.data, an.nome, ad.nome,
	       d.id, d.data, d.motivo, d.detalhe
	FROM adocao a
	JOIN animal an ON an.id = a.animal_id
	JOIN adotante ad ON ad.id = a.adotante_id
	LEFT JOIN devolucao d ON d.adocao_id = a.id`

func lerAdocao(scan func(...any) error) (domain.Adocao, error) {
	var (
		a        domain.Adocao
		dID      sql.NullInt64
		dData    sql.NullTime
		dMotivo  sql.NullString
		dDetalhe sql.NullString
	)
	err := scan(&a.ID, &a.PedidoID, &a.AnimalID, &a.AdotanteID, &a.EntradaID, &a.Data, &a.AnimalNome, &a.AdotanteNome,
		&dID, &dData, &dMotivo, &dDetalhe)
	if err == nil && dID.Valid {
		a.Devolucao = &domain.Devolucao{ID: dID.Int64, AdocaoID: a.ID, AdotanteID: a.AdotanteID,
			Data: dData.Time, Motivo: domain.MotivoDevolucao(dMotivo.String), Detalhe: dDetalhe.String}
	}
	return a, err
}

func (r *AdocaoPostgres) BuscarAdocao(ctx context.Context, id int64) (domain.Adocao, error) {
	a, err := lerAdocao(r.db.QueryRowContext(ctx, selectAdocao+` WHERE a.id = $1`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return a, domain.ErrNaoEncontrado
	}
	return a, err
}

func (r *AdocaoPostgres) ListarAdocoes(ctx context.Context, adotanteID int64) ([]domain.Adocao, error) {
	linhas, err := r.db.QueryContext(ctx,
		selectAdocao+` WHERE ($1 = 0 OR a.adotante_id = $1) ORDER BY a.data DESC, a.id DESC`, adotanteID)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []domain.Adocao{}
	for linhas.Next() {
		a, err := lerAdocao(linhas.Scan)
		if err != nil {
			return nil, err
		}
		lista = append(lista, a)
	}
	return lista, linhas.Err()
}

func (r *AdocaoPostgres) RegistrarDevolucao(ctx context.Context, d *domain.Devolucao, e *domain.Entrada, para domain.StatusAnimal) error {
	return emTransacao(ctx, r.db, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx,
			`INSERT INTO devolucao (adocao_id, adotante_id, data, motivo, detalhe) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
			d.AdocaoID, d.AdotanteID, d.Data, d.Motivo, d.Detalhe).Scan(&d.ID)
		if violacaoUnica(err) {
			return erroAdocaoDevolvida
		}
		if err != nil {
			return err
		}
		e.DevolucaoID = &d.ID // a nova entrada aponta para a devolução que a gerou
		if err := inserirEntrada(ctx, tx, e); err != nil {
			return err
		}
		return mudarStatus(ctx, tx, e.AnimalID, domain.StatusAdotado, para)
	})
}

// ---------- Indicadores ----------

type IndicadoresPostgres struct {
	db *sql.DB
}

func NovoIndicadoresPostgres(db *sql.DB) *IndicadoresPostgres {
	return &IndicadoresPostgres{db: db}
}

func (r *IndicadoresPostgres) Calcular(ctx context.Context) (domain.Indicadores, error) {
	var ind domain.Indicadores

	// Taxa de adoção e tempo até a adoção: olham as entradas que já terminaram.
	// FILTER conta só as linhas que passam na condição; EXTRACT(EPOCH ...) dá a diferença em segundos.
	err := r.db.QueryRowContext(ctx, `
		SELECT count(*),
		       count(*) FILTER (WHERE d.tipo = 'adocao'),
		       COALESCE(avg(EXTRACT(EPOCH FROM d.data - e.data_hora) / 86400) FILTER (WHERE d.tipo = 'adocao'), 0)
		FROM desfecho d JOIN entrada e ON e.id = d.entrada_id`,
	).Scan(&ind.EntradasEncerradas, &ind.Adocoes, &ind.TempoMedioAdocaoDias)
	if err != nil {
		return ind, err
	}

	// Taxa de devolução.
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM devolucao`).Scan(&ind.Devolucoes); err != nil {
		return ind, err
	}

	// Taxa de reentrada por espécie: entradas que não são a primeira do animal ÷ total de entradas.
	linhas, err := r.db.QueryContext(ctx, `
		SELECT a.especie, count(*), count(*) - count(DISTINCT e.animal_id)
		FROM entrada e JOIN animal a ON a.id = e.animal_id
		GROUP BY a.especie ORDER BY a.especie`)
	if err != nil {
		return ind, err
	}
	defer linhas.Close()
	ind.ReentradaPorEspecie = []domain.ReentradaPorEspecie{}
	for linhas.Next() {
		var re domain.ReentradaPorEspecie
		if err := linhas.Scan(&re.Especie, &re.Entradas, &re.Reentradas); err != nil {
			return ind, err
		}
		re.Taxa = dividir(re.Reentradas, re.Entradas)
		ind.ReentradaPorEspecie = append(ind.ReentradaPorEspecie, re)
	}
	if err := linhas.Err(); err != nil {
		return ind, err
	}

	ind.TaxaAdocao = dividir(ind.Adocoes, ind.EntradasEncerradas)
	ind.TaxaDevolucao = dividir(ind.Devolucoes, ind.Adocoes)
	return ind, nil
}

// dividir evita divisão por zero: sem dados, a taxa é 0.
func dividir(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}
