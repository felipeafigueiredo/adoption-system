package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORS libera o navegador a chamar a API só a partir da origem do front.
// Sem isso, o navegador bloqueia chamadas vindas de outra porta/domínio;
// com "*", qualquer site poderia chamar a API pelo navegador do usuário.
func CORS(origemPermitida string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("Origin") == origemPermitida {
			h := c.Writer.Header()
			h.Set("Access-Control-Allow-Origin", origemPermitida)
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			h.Set("Vary", "Origin")
		}
		// O navegador manda um OPTIONS antes (preflight) para perguntar se pode.
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
