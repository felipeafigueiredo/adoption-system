// Package config lê a configuração das variáveis de ambiente.
// Segredos nunca ficam escritos no código.
package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	Porta              string
	DatabaseURL        string
	JWTSecret          []byte
	AdminEmail         string
	AdminSenha         string
	OrigemFront        string
	ProxiesConfiaveis  []string
	EnderecoAbrigo     string
	FeatureIndicadores bool // feature flag
}

// Carregar lê as variáveis de ambiente e valida as obrigatórias.
func Carregar() (Config, error) {
	c := Config{
		Porta:              valorOuPadrao("PORT", "8080"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		JWTSecret:          []byte(os.Getenv("JWT_SECRET")),
		AdminEmail:         os.Getenv("ADMIN_EMAIL"),
		AdminSenha:         os.Getenv("ADMIN_PASSWORD"),
		OrigemFront:        valorOuPadrao("FRONT_ORIGIN", "http://localhost:3000"),
		ProxiesConfiaveis:  lista(os.Getenv("TRUSTED_PROXIES")),
		EnderecoAbrigo:     os.Getenv("ENDERECO_ABRIGO"),
		FeatureIndicadores: os.Getenv("FEATURE_INDICADORES") == "true",
	}

	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL é obrigatória")
	}
	// Mesma checagem do tutorial do professor: segredo curto é fácil de adivinhar.
	if len(c.JWTSecret) < 32 {
		return c, errors.New("JWT_SECRET precisa ter pelo menos 32 bytes")
	}
	if c.AdminEmail == "" || c.AdminSenha == "" {
		return c, errors.New("ADMIN_EMAIL e ADMIN_PASSWORD são obrigatórias")
	}
	return c, nil
}

func valorOuPadrao(chave, padrao string) string {
	if v := os.Getenv(chave); v != "" {
		return v
	}
	return padrao
}

func lista(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var itens []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			itens = append(itens, p)
		}
	}
	return itens
}
