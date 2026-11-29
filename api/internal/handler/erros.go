// Package handler traduz HTTP <-> chamadas aos services. Não tem regra de negócio.
package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"adocao/internal/domain"
)

// responderErro converte um erro de domínio no código HTTP certo.
// Fica num lugar só para que todas as rotas respondam do mesmo jeito.
func responderErro(c *gin.Context, err error) {
	var (
		validacao domain.ErrValidacao
		regra     domain.ErrRegra
		conflito  domain.ErrConflito
	)
	switch {
	case errors.As(err, &validacao):
		c.JSON(http.StatusBadRequest, gin.H{"erro": validacao.Mensagem})
	case errors.As(err, &regra):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"erro": regra.Mensagem})
	case errors.As(err, &conflito):
		c.JSON(http.StatusConflict, gin.H{"erro": conflito.Mensagem})
	case errors.Is(err, domain.ErrCredenciaisInvalidas):
		c.JSON(http.StatusUnauthorized, gin.H{"erro": err.Error()})
	case errors.Is(err, domain.ErrNaoEncontrado):
		c.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})
	case errors.Is(err, domain.ErrEmailEmUso):
		c.JSON(http.StatusConflict, gin.H{"erro": err.Error()})
	default:
		// Erro inesperado: registra o detalhe no log, mas não mostra ao cliente.
		log.Printf("erro interno em %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro interno"})
	}
}

// jsonInvalido responde 400 quando o corpo não é um JSON válido ou falta campo obrigatório.
func jsonInvalido(c *gin.Context) {
	c.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido ou campos obrigatórios ausentes"})
}
