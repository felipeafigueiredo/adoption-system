package handler

// Testes do router completo (rotas + middlewares + service) usando o repositório
// em memória. Verificam a matriz de permissões e os códigos HTTP sem precisar de banco.

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"adocao/internal/auth"
	"adocao/internal/domain"
	"adocao/internal/events"
	"adocao/internal/middleware"
	"adocao/internal/repository"
	"adocao/internal/service"
	"adocao/internal/triagem"
)

var segredo = []byte("segredo-de-teste-com-mais-de-32-bytes!!")

func TestMain(m *testing.M) {
	auth.CustoBcrypt = bcrypt.MinCost
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

type cenario struct {
	router *gin.Engine
	repo   *repository.UsuarioMemoria
	svc    *service.AuthService
}

// indicadoresFixos é um repositório falso: devolve sempre os mesmos números.
type indicadoresFixos struct{}

func (indicadoresFixos) Calcular(context.Context) (domain.Indicadores, error) {
	return domain.Indicadores{Adocoes: 3, Devolucoes: 1, TaxaDevolucao: 1.0 / 3}, nil
}

func novoCenario(t *testing.T) cenario { return novoCenarioCom(t, true) }

func novoCenarioCom(t *testing.T, featureIndicadores bool) cenario {
	t.Helper()
	repo := repository.NovoUsuarioMemoria()
	tokens := auth.NovoTokens(segredo, time.Hour)
	svc := service.NovoAuthService(repo, tokens)
	require.NoError(t, svc.GarantirAdmin(context.Background(), "admin@abrigo.com", "senha-admin-123"))

	animais := repository.NovoAnimalMemoria()
	adocoes := repository.NovoAdocaoMemoria(animais)
	r := NovoRouter(Dependencias{
		Auth:               svc,
		Animais:            service.NovoAnimalService(animais, "Rua do Abrigo, 100"),
		Adotantes:          service.NovoAdotanteService(adocoes),
		Adocao:             service.NovoAdocaoService(adocoes, animais, triagem.Padrao(), events.NovoPublicador()),
		Indicadores:        service.NovoIndicadoresService(indicadoresFixos{}),
		FeatureIndicadores: featureIndicadores,
		Tokens:             tokens,
		LimiteLogin:        middleware.NovoLimiteTentativas(5, time.Minute),
		OrigemFront:        "http://localhost:3000",
	})
	return cenario{router: r, repo: repo, svc: svc}
}

// requisicao faz uma chamada HTTP de mentira ao router e devolve a resposta.
func (c cenario) requisicao(metodo, caminho, token string, corpo any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if corpo != nil {
		_ = json.NewEncoder(&buf).Encode(corpo)
	}
	req := httptest.NewRequest(metodo, caminho, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	c.router.ServeHTTP(w, req)
	return w
}

func (c cenario) login(t *testing.T, email, senha string) string {
	t.Helper()
	w := c.requisicao(http.MethodPost, "/api/auth/login", "", gin.H{"email": email, "senha": senha})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp struct{ Token string }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp.Token
}

func TestHealth(t *testing.T) {
	c := novoCenario(t)

	w := c.requisicao(http.MethodGet, "/api/health", "", nil)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRegistrar(t *testing.T) {
	c := novoCenario(t)

	t.Run("cria conta de adotante: 201 sem expor o hash", func(t *testing.T) {
		w := c.requisicao(http.MethodPost, "/api/auth/registrar", "",
			gin.H{"email": "ana@teste.com", "senha": "senha-segura"})

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), `"papel":"adotante"`)
		assert.NotContains(t, w.Body.String(), "senha")
		assert.NotContains(t, w.Body.String(), "$2a$")
	})

	t.Run("e-mail repetido: 409", func(t *testing.T) {
		w := c.requisicao(http.MethodPost, "/api/auth/registrar", "",
			gin.H{"email": "ana@teste.com", "senha": "senha-segura"})
		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("senha curta: 400", func(t *testing.T) {
		w := c.requisicao(http.MethodPost, "/api/auth/registrar", "",
			gin.H{"email": "bia@teste.com", "senha": "123"})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("campo ausente: 400", func(t *testing.T) {
		w := c.requisicao(http.MethodPost, "/api/auth/registrar", "", gin.H{"email": "bia@teste.com"})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("JSON quebrado: 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/registrar", bytes.NewBufferString("{"))
		w := httptest.NewRecorder()
		c.router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestLogin(t *testing.T) {
	c := novoCenario(t)
	c.requisicao(http.MethodPost, "/api/auth/registrar", "", gin.H{"email": "ana@teste.com", "senha": "senha-segura"})

	t.Run("credenciais certas: 200 com token", func(t *testing.T) {
		assert.NotEmpty(t, c.login(t, "ana@teste.com", "senha-segura"))
	})

	t.Run("senha errada e e-mail inexistente têm a mesma resposta", func(t *testing.T) {
		w1 := c.requisicao(http.MethodPost, "/api/auth/login", "", gin.H{"email": "ana@teste.com", "senha": "errada-123"})
		w2 := c.requisicao(http.MethodPost, "/api/auth/login", "", gin.H{"email": "ninguem@teste.com", "senha": "errada-123"})

		assert.Equal(t, http.StatusUnauthorized, w1.Code)
		assert.Equal(t, w1.Code, w2.Code)
		assert.Equal(t, w1.Body.String(), w2.Body.String())
	})
}

func TestLogin_LimiteDeTentativas(t *testing.T) {
	c := novoCenario(t)
	corpo := gin.H{"email": "admin@abrigo.com", "senha": "chute-errado"}

	for i := 1; i <= 5; i++ {
		w := c.requisicao(http.MethodPost, "/api/auth/login", "", corpo)
		require.Equal(t, http.StatusUnauthorized, w.Code, "tentativa %d", i)
	}
	w := c.requisicao(http.MethodPost, "/api/auth/login", "", corpo)

	assert.Equal(t, http.StatusTooManyRequests, w.Code)
}

func TestLogin_LoginsCertosNaoContamParaOLimite(t *testing.T) {
	// Bug encontrado na verificação manual: o limite contava logins com sucesso,
	// e trocar de usuário algumas vezes (como na demo) gerava 429.
	c := novoCenario(t)

	for i := 1; i <= 10; i++ {
		c.login(t, "admin@abrigo.com", "senha-admin-123")
	}
	w := c.requisicao(http.MethodPost, "/api/auth/login", "", gin.H{"email": "admin@abrigo.com", "senha": "errada-123"})

	assert.Equal(t, http.StatusUnauthorized, w.Code, "deve ser 401, não 429")
}

func TestEu(t *testing.T) {
	c := novoCenario(t)
	token := c.login(t, "admin@abrigo.com", "senha-admin-123")

	w := c.requisicao(http.MethodGet, "/api/auth/eu", token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"email":"admin@abrigo.com"`)
	assert.NotContains(t, w.Body.String(), "$2a$")
}

func TestAutenticacao_TokensRecusados(t *testing.T) {
	c := novoCenario(t)
	outroSegredo := auth.NovoTokens([]byte("outro-segredo-qualquer-com-32-bytes!!"), time.Hour)
	tokenOutroSegredo, _ := outroSegredo.Gerar(domain.Usuario{ID: 1, Papel: domain.PapelAdmin})
	jaExpirado, _ := auth.NovoTokens(segredo, -time.Minute).Gerar(domain.Usuario{ID: 1, Papel: domain.PapelAdmin})

	casos := []struct {
		nome      string
		cabecalho string
	}{
		{"sem cabeçalho", ""},
		{"sem a palavra Bearer", tokenOutroSegredo},
		{"assinado com outro segredo", "Bearer " + tokenOutroSegredo},
		{"expirado", "Bearer " + jaExpirado},
		{"texto aleatório", "Bearer abc.def.ghi"},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/auth/eu", nil)
			if caso.cabecalho != "" {
				req.Header.Set("Authorization", caso.cabecalho)
			}
			w := httptest.NewRecorder()
			c.router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusUnauthorized, w.Code)
		})
	}
}

func TestAutenticacao_UsuarioDesativadoPerdeAcesso(t *testing.T) {
	c := novoCenario(t)
	w := c.requisicao(http.MethodPost, "/api/auth/registrar", "", gin.H{"email": "ana@teste.com", "senha": "senha-segura"})
	require.Equal(t, http.StatusCreated, w.Code)
	token := c.login(t, "ana@teste.com", "senha-segura")
	u, _ := c.repo.BuscarPorEmail(context.Background(), "ana@teste.com")

	c.repo.Desativar(u.ID) // o token continua "válido", mas a conta não

	w = c.requisicao(http.MethodGet, "/api/auth/eu", token, nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestCriarFuncionario_SoAdminPode(t *testing.T) {
	c := novoCenario(t)
	tokenAdmin := c.login(t, "admin@abrigo.com", "senha-admin-123")
	novo := gin.H{"email": "bia@abrigo.com", "senha": "senha-func-123"}

	t.Run("admin cria funcionário: 201", func(t *testing.T) {
		w := c.requisicao(http.MethodPost, "/api/usuarios", tokenAdmin, novo)
		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), `"papel":"funcionario"`)
	})

	t.Run("funcionário: 403", func(t *testing.T) {
		tokenFunc := c.login(t, "bia@abrigo.com", "senha-func-123")
		w := c.requisicao(http.MethodPost, "/api/usuarios", tokenFunc, gin.H{"email": "x@abrigo.com", "senha": "senha-func-123"})
		assert.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("adotante: 403", func(t *testing.T) {
		c.requisicao(http.MethodPost, "/api/auth/registrar", "", gin.H{"email": "ana@teste.com", "senha": "senha-segura"})
		tokenAdotante := c.login(t, "ana@teste.com", "senha-segura")
		w := c.requisicao(http.MethodPost, "/api/usuarios", tokenAdotante, gin.H{"email": "y@abrigo.com", "senha": "senha-func-123"})
		assert.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("sem login: 401", func(t *testing.T) {
		w := c.requisicao(http.MethodPost, "/api/usuarios", "", novo)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestCORS(t *testing.T) {
	c := novoCenario(t)

	t.Run("origem do front é liberada", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/api/auth/login", nil)
		req.Header.Set("Origin", "http://localhost:3000")
		w := httptest.NewRecorder()
		c.router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.Equal(t, "http://localhost:3000", w.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("outra origem não recebe permissão", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/api/auth/login", nil)
		req.Header.Set("Origin", "http://site-malicioso.com")
		w := httptest.NewRecorder()
		c.router.ServeHTTP(w, req)

		assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
	})
}
