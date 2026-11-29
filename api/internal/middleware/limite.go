package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// LimiteTentativas conta tentativas de login que FALHARAM, por IP, numa janela fixa.
// Dificulta ataques de força bruta (testar muitas senhas seguidas) sem atrapalhar
// quem faz login com sucesso várias vezes (como numa demonstração).
// Fica em memória: simples, e suficiente para uma única instância da API.
type LimiteTentativas struct {
	mu     sync.Mutex
	maximo int
	janela time.Duration
	porIP  map[string]*contador
	agora  func() time.Time
}

type contador struct {
	inicio time.Time
	falhas int
}

func NovoLimiteTentativas(maximo int, janela time.Duration) *LimiteTentativas {
	return &LimiteTentativas{
		maximo: maximo,
		janela: janela,
		porIP:  map[string]*contador{},
		agora:  time.Now,
	}
}

// bloqueado diz se o IP já esgotou as falhas permitidas na janela atual.
func (l *LimiteTentativas) bloqueado(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	c, ok := l.porIP[ip]
	if !ok || l.agora().Sub(c.inicio) >= l.janela {
		return false
	}
	return c.falhas >= l.maximo
}

// registrarFalha soma uma falha ao IP, abrindo uma janela nova se a anterior acabou.
func (l *LimiteTentativas) registrarFalha(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	agora := l.agora()
	c, ok := l.porIP[ip]
	if !ok || agora.Sub(c.inicio) >= l.janela {
		l.porIP[ip] = &contador{inicio: agora, falhas: 1}
		return
	}
	c.falhas++
}

// Middleware devolve 429 (Too Many Requests) quando o IP já errou demais.
// Depois que o handler roda, se a resposta foi 401 (credenciais inválidas), conta uma falha.
func (l *LimiteTentativas) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if l.bloqueado(ip) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests,
				gin.H{"erro": "muitas tentativas; aguarde um minuto e tente de novo"})
			return
		}
		c.Next() // roda o handler de login
		if c.Writer.Status() == http.StatusUnauthorized {
			l.registrarFalha(ip)
		}
	}
}
