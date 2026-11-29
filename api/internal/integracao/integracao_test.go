// Package integracao testa a API inteira (rotas + middlewares + services + SQL)
// contra um Postgres de verdade.
//
// Rodar localmente (com o banco do docker compose de pé):
//
//	TEST_DATABASE_URL=postgres://adocao:adocao-senha-local@localhost:5440/adocao_teste?sslmode=disable go test ./...
//
// Sem TEST_DATABASE_URL, estes testes são pulados. No CI, o GitHub Actions sobe o Postgres.
package integracao

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"adocao/internal/auth"
	"adocao/internal/domain"
	"adocao/internal/handler"
	"adocao/internal/middleware"
	"adocao/internal/repository"
	"adocao/internal/service"
)

var db *sql.DB

func TestMain(m *testing.M) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		// Nenhum teste roda; cada um chama t.Skip ao ver db == nil.
		os.Exit(m.Run())
	}
	auth.CustoBcrypt = bcrypt.MinCost
	gin.SetMode(gin.TestMode)

	var err error
	db, err = sql.Open("pgx", url)
	if err != nil {
		panic(err)
	}
	if err := recriarEsquema(db); err != nil {
		panic(err)
	}
	code := m.Run()
	db.Close()
	os.Exit(code)
}

// recriarEsquema apaga tudo e roda o mesmo db/init.sql que o Docker usa.
// Assim o teste garante que o arquivo de esquema real funciona.
func recriarEsquema(db *sql.DB) error {
	// Trava de segurança: este teste APAGA o banco. Só roda num banco de teste.
	var nome string
	if err := db.QueryRow(`SELECT current_database()`).Scan(&nome); err != nil {
		return err
	}
	if !strings.HasSuffix(nome, "_teste") {
		return fmt.Errorf("recusando apagar o banco %q: o nome precisa terminar em _teste", nome)
	}

	esquema, err := os.ReadFile("../../../db/init.sql")
	if err != nil {
		return err
	}
	if _, err := db.Exec(`DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		return err
	}
	_, err = db.Exec(string(esquema))
	return err
}

// limpar deixa as tabelas vazias antes de cada teste: testes independentes (o "I" do FIRST).
func limpar(t *testing.T) {
	t.Helper()
	if db == nil {
		t.Skip("TEST_DATABASE_URL não definida")
	}
	_, err := db.Exec(`TRUNCATE usuario RESTART IDENTITY CASCADE`)
	require.NoError(t, err)
}

func TestUsuarioPostgres_CriarEBuscar(t *testing.T) {
	limpar(t)
	repo := repository.NovoUsuarioPostgres(db)
	ctx := context.Background()

	u := domain.Usuario{Email: "ana@teste.com", SenhaHash: "hash", Papel: domain.PapelAdotante, Ativo: true}
	require.NoError(t, repo.Criar(ctx, &u))
	assert.Equal(t, int64(1), u.ID)
	assert.False(t, u.CriadoEm.IsZero())

	porEmail, err := repo.BuscarPorEmail(ctx, "ana@teste.com")
	require.NoError(t, err)
	assert.Equal(t, u.ID, porEmail.ID)

	porID, err := repo.BuscarPorID(ctx, u.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.PapelAdotante, porID.Papel)

	_, err = repo.BuscarPorID(ctx, 999)
	assert.ErrorIs(t, err, domain.ErrNaoEncontrado)
}

func TestUsuarioPostgres_EmailDuplicadoViraErrEmailEmUso(t *testing.T) {
	limpar(t)
	repo := repository.NovoUsuarioPostgres(db)
	ctx := context.Background()
	u1 := domain.Usuario{Email: "ana@teste.com", SenhaHash: "h", Papel: domain.PapelAdotante, Ativo: true}
	require.NoError(t, repo.Criar(ctx, &u1))

	u2 := domain.Usuario{Email: "ana@teste.com", SenhaHash: "h", Papel: domain.PapelAdotante, Ativo: true}
	err := repo.Criar(ctx, &u2)

	assert.ErrorIs(t, err, domain.ErrEmailEmUso)
}

func TestUsuarioPostgres_ExisteAdmin(t *testing.T) {
	limpar(t)
	repo := repository.NovoUsuarioPostgres(db)
	ctx := context.Background()

	existe, err := repo.ExisteAdmin(ctx)
	require.NoError(t, err)
	assert.False(t, existe)

	admin := domain.Usuario{Email: "admin@abrigo.com", SenhaHash: "h", Papel: domain.PapelAdmin, Ativo: true}
	require.NoError(t, repo.Criar(ctx, &admin))

	existe, _ = repo.ExisteAdmin(ctx)
	assert.True(t, existe)
}

// TestFluxoDeAutenticacao percorre o caminho completo pela API, com o banco real.
func TestFluxoDeAutenticacao(t *testing.T) {
	limpar(t)
	tokens := auth.NovoTokens([]byte("segredo-de-teste-com-mais-de-32-bytes!!"), time.Hour)
	svc := service.NovoAuthService(repository.NovoUsuarioPostgres(db), tokens)
	require.NoError(t, svc.GarantirAdmin(context.Background(), "admin@abrigo.com", "senha-admin-123"))
	router := handler.NovoRouter(handler.Dependencias{
		Auth:        svc,
		Tokens:      tokens,
		LimiteLogin: middleware.NovoLimiteTentativas(100, time.Minute),
		ChecarBanco: db.PingContext,
	})

	chamar := func(metodo, caminho, token string, corpo any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(corpo)
		req := httptest.NewRequest(metodo, caminho, &buf)
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	login := func(email, senha string) string {
		w := chamar(http.MethodPost, "/api/auth/login", "", gin.H{"email": email, "senha": senha})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var r struct{ Token string }
		_ = json.Unmarshal(w.Body.Bytes(), &r)
		return r.Token
	}

	// 1. Health com banco de pé
	assert.Equal(t, http.StatusOK, chamar(http.MethodGet, "/api/health", "", nil).Code)

	// 2. Adotante se cadastra
	w := chamar(http.MethodPost, "/api/auth/registrar", "", gin.H{"email": "ana@teste.com", "senha": "senha-segura"})
	require.Equal(t, http.StatusCreated, w.Code)

	// 3. A senha no banco é um hash, nunca o texto digitado
	var hashNoBanco string
	require.NoError(t, db.QueryRow(`SELECT senha_hash FROM usuario WHERE email = 'ana@teste.com'`).Scan(&hashNoBanco))
	assert.NotEqual(t, "senha-segura", hashNoBanco)
	assert.True(t, auth.ConferirSenha(hashNoBanco, "senha-segura"))

	// 4. Login e /eu
	tokenAdotante := login("ana@teste.com", "senha-segura")
	w = chamar(http.MethodGet, "/api/auth/eu", tokenAdotante, nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"papel":"adotante"`)

	// 5. Adotante não cria funcionário; admin cria
	novo := gin.H{"email": "bia@abrigo.com", "senha": "senha-func-123"}
	assert.Equal(t, http.StatusForbidden, chamar(http.MethodPost, "/api/usuarios", tokenAdotante, novo).Code)
	tokenAdmin := login("admin@abrigo.com", "senha-admin-123")
	assert.Equal(t, http.StatusCreated, chamar(http.MethodPost, "/api/usuarios", tokenAdmin, novo).Code)

	// 6. Conta desativada no banco perde o acesso na hora, mesmo com token válido
	_, err := db.Exec(`UPDATE usuario SET ativo = FALSE WHERE email = 'ana@teste.com'`)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, chamar(http.MethodGet, "/api/auth/eu", tokenAdotante, nil).Code)
}
