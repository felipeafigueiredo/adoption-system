package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"adocao/internal/auth"
	"adocao/internal/domain"
	"adocao/internal/middleware"
	"adocao/internal/service"
)

// Dependencias reúne tudo o que o router precisa. Quem monta (main.go ou um teste)
// escolhe as implementações: é a injeção de dependência.
type Dependencias struct {
	Auth              *service.AuthService
	Tokens            *auth.Tokens
	LimiteLogin       *middleware.LimiteTentativas
	OrigemFront       string
	ProxiesConfiaveis []string
	ChecarBanco       func(context.Context) error
}

// NovoRouter monta todas as rotas da API e a cadeia de middlewares de cada uma.
func NovoRouter(d Dependencias) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS(d.OrigemFront))

	// Só confia no cabeçalho X-Forwarded-For vindo destes proxies. Sem isso, qualquer
	// cliente poderia inventar o próprio IP e escapar do limite de tentativas de login.
	_ = r.SetTrustedProxies(d.ProxiesConfiaveis)

	autenticado := middleware.Autenticar(d.Tokens, d.Auth)
	soAdmin := middleware.RequerPapel(domain.PapelAdmin)

	authH := NovoAuthHandler(d.Auth)

	api := r.Group("/api")
	api.GET("/health", health(d.ChecarBanco))

	api.POST("/auth/registrar", authH.Registrar)
	api.POST("/auth/login", d.LimiteLogin.Middleware(), authH.Login)
	api.GET("/auth/eu", autenticado, authH.Eu)

	api.POST("/usuarios", autenticado, soAdmin, authH.CriarFuncionario)

	return r
}

// health responde 200 se a API e o banco estão de pé; 503 se o banco não responde.
func health(checarBanco func(context.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if checarBanco != nil {
			if err := checarBanco(c.Request.Context()); err != nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"status": "banco indisponível"})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}
