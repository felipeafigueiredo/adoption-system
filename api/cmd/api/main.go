// main.go é a "raiz de composição": o único lugar que conhece as classes concretas.
// Ele lê a configuração, cria as dependências e as injeta umas nas outras.
package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registra o driver "pgx" no database/sql
	_ "time/tzdata"                    // embute os fusos horários (a imagem scratch não tem)

	"adocao/internal/auth"
	"adocao/internal/config"
	"adocao/internal/events"
	"adocao/internal/handler"
	"adocao/internal/middleware"
	"adocao/internal/repository"
	"adocao/internal/service"
	"adocao/internal/triagem"
)

func main() {
	cfg, err := config.Carregar()
	if err != nil {
		log.Fatalf("configuração inválida: %v", err)
	}

	db, err := conectar(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("não foi possível conectar ao banco: %v", err)
	}
	defer db.Close()

	// Monta as peças: repositório → service → handlers.
	usuarios := repository.NovoUsuarioPostgres(db)
	tokens := auth.NovoTokens(cfg.JWTSecret, time.Hour)
	authSvc := service.NovoAuthService(usuarios, tokens)
	animais := repository.NovoAnimalPostgres(db)
	adocoes := repository.NovoAdocaoPostgres(db)
	animalSvc := service.NovoAnimalService(animais, cfg.EnderecoAbrigo)

	// Observer: quem quer ser avisado de adoções e devoluções se registra aqui.
	eventos := events.NovoPublicador()
	eventos.Registrar(events.LogAuditoria{Log: log.Default()})
	eventos.Registrar(events.NotificadorAdotante{Log: log.Default()})

	// Strategy: a política de triagem do abrigo é a lista padrão de regras.
	adocaoSvc := service.NovoAdocaoService(adocoes, animais, triagem.Padrao(), eventos)

	if err := authSvc.GarantirAdmin(context.Background(), cfg.AdminEmail, cfg.AdminSenha); err != nil {
		log.Fatalf("não foi possível criar o admin inicial: %v", err)
	}

	router := handler.NovoRouter(handler.Dependencias{
		Auth:               authSvc,
		Animais:            animalSvc,
		Adotantes:          service.NovoAdotanteService(adocoes),
		Adocao:             adocaoSvc,
		Indicadores:        service.NovoIndicadoresService(repository.NovoIndicadoresPostgres(db)),
		FeatureIndicadores: cfg.FeatureIndicadores,
		Tokens:             tokens,
		LimiteLogin:        middleware.NovoLimiteTentativas(5, time.Minute),
		OrigemFront:        cfg.OrigemFront,
		ProxiesConfiaveis:  cfg.ProxiesConfiaveis,
		ChecarBanco:        db.PingContext,
	})

	// "0.0.0.0" aceita conexões de fora do contêiner. O tutorial usava "localhost",
	// que dentro de um contêiner só aceita conexões do próprio contêiner.
	endereco := "0.0.0.0:" + cfg.Porta
	log.Printf("API escutando em %s", endereco)
	if err := router.Run(endereco); err != nil {
		log.Fatal(err)
	}
}

// conectar abre o banco e tenta por até 30 s, porque o Postgres pode demorar a aceitar conexões.
func conectar(url string) (*sql.DB, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	for tentativa := 1; tentativa <= 30; tentativa++ {
		if err = db.Ping(); err == nil {
			return db, nil
		}
		log.Printf("banco ainda não respondeu (tentativa %d): %v", tentativa, err)
		time.Sleep(time.Second)
	}
	return nil, err
}
