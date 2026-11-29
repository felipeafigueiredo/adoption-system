// Package middleware tem as funções que rodam ANTES dos handlers.
// Encadeadas (Autenticar → RequerPapel → handler), elas formam uma
// Chain of Responsibility: cada uma deixa seguir (c.Next) ou barra (c.Abort).
package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"adocao/internal/auth"
	"adocao/internal/domain"
)

const (
	chaveUsuarioID = "usuario_id"
	chavePapel     = "papel"
)

// VerificadorUsuario confere se a conta do token ainda existe e está ativa.
// É uma interface pequena (um método só): segregação de interface.
type VerificadorUsuario interface {
	BuscarAtivo(ctx context.Context, id int64) (domain.Usuario, error)
}

// Autenticar exige um token "Authorization: Bearer <token>" válido.
// Sem token ou com token inválido: 401 (não sei quem você é).
func Autenticar(tokens *auth.Tokens, verificador VerificadorUsuario) gin.HandlerFunc {
	return func(c *gin.Context) {
		if identificar(c, tokens, verificador) {
			c.Next()
		}
	}
}

// AutenticarOpcional é para rotas públicas que mostram mais coisas a quem está logado
// (ex.: o catálogo mostra todos os status para a equipe). Sem token, segue como visitante.
// Com token inválido, responde 401: um token quebrado nunca é ignorado em silêncio.
func AutenticarOpcional(tokens *auth.Tokens, verificador VerificadorUsuario) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.Next()
			return
		}
		if identificar(c, tokens, verificador) {
			c.Next()
		}
	}
}

// identificar valida o token e grava usuário e papel no contexto.
// Devolve false (e já respondeu com erro) se algo estiver errado.
func identificar(c *gin.Context, tokens *auth.Tokens, verificador VerificadorUsuario) bool {
	cabecalho := c.GetHeader("Authorization")
	if !strings.HasPrefix(cabecalho, "Bearer ") {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"erro": "token ausente ou mal formatado"})
		return false
	}

	claims, err := tokens.Validar(strings.TrimPrefix(cabecalho, "Bearer "))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"erro": "token inválido ou expirado"})
		return false
	}

	// O token pode estar válido, mas a conta ter sido desativada depois que ele foi emitido.
	if _, err := verificador.BuscarAtivo(c.Request.Context(), claims.UsuarioID); err != nil {
		if errors.Is(err, domain.ErrNaoEncontrado) || errors.Is(err, domain.ErrUsuarioInativo) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"erro": "usuário inativo ou inexistente"})
			return false
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"erro": "erro interno"})
		return false
	}

	c.Set(chaveUsuarioID, claims.UsuarioID)
	c.Set(chavePapel, claims.Papel)
	return true
}

// RequerPapel deixa passar só quem tem um dos papéis informados.
// Autenticado mas sem o papel: 403 (sei quem você é, mas você não pode).
// Deve vir DEPOIS de Autenticar na cadeia.
func RequerPapel(papeis ...domain.Papel) gin.HandlerFunc {
	return func(c *gin.Context) {
		papel := Papel(c)
		for _, p := range papeis {
			if p == papel {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"erro": "acesso negado para o seu perfil"})
	}
}

// UsuarioID devolve o id do usuário logado (gravado por Autenticar).
func UsuarioID(c *gin.Context) int64 {
	return c.GetInt64(chaveUsuarioID)
}

// Papel devolve o papel do usuário logado (gravado por Autenticar). Vazio para visitante.
func Papel(c *gin.Context) domain.Papel {
	p, _ := c.Get(chavePapel)
	papel, _ := p.(domain.Papel)
	return papel
}

// EhEquipe diz se quem fez a requisição trabalha no abrigo (funcionário ou admin).
func EhEquipe(c *gin.Context) bool {
	p := Papel(c)
	return p == domain.PapelFuncionario || p == domain.PapelAdmin
}
