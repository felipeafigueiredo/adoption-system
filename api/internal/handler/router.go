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
	Auth        *service.AuthService
	Animais     *service.AnimalService
	Adotantes   *service.AdotanteService
	Adocao      *service.AdocaoService
	Indicadores *service.IndicadoresService
	// FeatureIndicadores é uma feature flag: desligada, a rota /indicadores nem existe (404).
	FeatureIndicadores bool
	Tokens             *auth.Tokens
	LimiteLogin        *middleware.LimiteTentativas
	OrigemFront        string
	ProxiesConfiaveis  []string
	ChecarBanco        func(context.Context) error
}

// NovoRouter monta todas as rotas da API e a cadeia de middlewares de cada uma.
func NovoRouter(d Dependencias) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS(d.OrigemFront))

	// Só confia no cabeçalho X-Forwarded-For vindo destes proxies. Sem isso, qualquer
	// cliente poderia inventar o próprio IP e escapar do limite de tentativas de login.
	_ = r.SetTrustedProxies(d.ProxiesConfiaveis)

	// Elos da cadeia, reaproveitados em várias rotas.
	autenticado := middleware.Autenticar(d.Tokens, d.Auth)
	talvezAutenticado := middleware.AutenticarOpcional(d.Tokens, d.Auth)
	soAdmin := middleware.RequerPapel(domain.PapelAdmin)
	soEquipe := middleware.RequerPapel(domain.PapelFuncionario, domain.PapelAdmin)
	soAdotante := middleware.RequerPapel(domain.PapelAdotante)

	authH := NovoAuthHandler(d.Auth)
	animalH := NovoAnimalHandler(d.Animais)
	adocaoH := NovoAdocaoHandler(d.Adotantes, d.Adocao, d.Indicadores)

	api := r.Group("/api")
	api.GET("/health", health(d.ChecarBanco, d.FeatureIndicadores))

	api.POST("/auth/registrar", authH.Registrar)
	api.POST("/auth/login", d.LimiteLogin.Middleware(), authH.Login)
	api.GET("/auth/eu", autenticado, authH.Eu)

	api.POST("/usuarios", autenticado, soAdmin, authH.CriarFuncionario)

	// Catálogo: público, mas a equipe logada vê todos os status.
	api.GET("/animais", talvezAutenticado, animalH.Listar)
	api.GET("/animais/:id", talvezAutenticado, animalH.Buscar)

	// Gestão do abrigo: só funcionário e admin. O grupo aplica a cadeia a todas as rotas dele.
	equipe := api.Group("", autenticado, soEquipe)
	equipe.POST("/animais", animalH.Cadastrar)
	equipe.PATCH("/animais/:id", animalH.Atualizar)
	equipe.PATCH("/animais/:id/status", animalH.MudarStatus)
	equipe.GET("/animais/:id/entradas", animalH.ListarEntradas)
	equipe.POST("/animais/:id/entradas", animalH.RegistrarReentrada)
	equipe.POST("/entradas/:id/desfecho", animalH.RegistrarDesfecho)
	equipe.GET("/animais/:id/procedimentos", animalH.ListarProcedimentos)
	equipe.POST("/animais/:id/procedimentos", animalH.RegistrarProcedimento)

	// Adoção. O adotante cuida do próprio cadastro e faz pedidos.
	adotante := api.Group("", autenticado, soAdotante)
	adotante.GET("/adotantes/eu", adocaoH.MeuCadastro)
	adotante.PUT("/adotantes/eu", adocaoH.SalvarMeuCadastro)
	adotante.POST("/pedidos", adocaoH.Solicitar)

	// Qualquer logado lista; o service aplica a regra de dono (adotante só vê o que é seu).
	api.GET("/pedidos", autenticado, adocaoH.ListarPedidos)
	api.GET("/adocoes", autenticado, adocaoH.ListarAdocoes)

	// A equipe avalia, decide e registra devoluções.
	equipe.GET("/adotantes", adocaoH.ListarAdotantes)
	equipe.PATCH("/adotantes/:id/triagem", adocaoH.AvaliarTriagem)
	equipe.GET("/pedidos/:id/triagem", adocaoH.Triagem)
	equipe.POST("/pedidos/:id/aprovar", adocaoH.Aprovar)
	equipe.POST("/pedidos/:id/recusar", adocaoH.Recusar)
	equipe.POST("/adocoes/:id/devolucao", adocaoH.Devolver)

	if d.FeatureIndicadores {
		api.GET("/indicadores", autenticado, soAdmin, adocaoH.Indicadores)
	}

	return r
}

// health responde 200 se a API e o banco estão de pé; 503 se o banco não responde.
// Também conta ao front quais funcionalidades opcionais estão ligadas.
func health(checarBanco func(context.Context) error, indicadores bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if checarBanco != nil {
			if err := checarBanco(c.Request.Context()); err != nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"status": "banco indisponível"})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "recursos": gin.H{"indicadores": indicadores}})
	}
}
