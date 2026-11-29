package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"adocao/internal/middleware"
	"adocao/internal/service"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NovoAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// cadastroRequest: as tags "binding" fazem o Gin recusar campos ausentes (400).
type cadastroRequest struct {
	Email string `json:"email" binding:"required,email"`
	Senha string `json:"senha" binding:"required"`
}

type loginRequest struct {
	Email string `json:"email" binding:"required"`
	Senha string `json:"senha" binding:"required"`
}

// Registrar: POST /api/auth/registrar (público). Cria conta de adotante.
func (h *AuthHandler) Registrar(c *gin.Context) {
	var req cadastroRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonInvalido(c)
		return
	}
	u, err := h.auth.Registrar(c.Request.Context(), req.Email, req.Senha)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusCreated, u)
}

// Login: POST /api/auth/login (público). Devolve o token JWT.
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonInvalido(c)
		return
	}
	token, err := h.auth.Login(c.Request.Context(), req.Email, req.Senha)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}

// Eu: GET /api/auth/eu (autenticado). Dados do usuário logado.
func (h *AuthHandler) Eu(c *gin.Context) {
	u, err := h.auth.BuscarAtivo(c.Request.Context(), middleware.UsuarioID(c))
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

// CriarFuncionario: POST /api/usuarios (só admin).
func (h *AuthHandler) CriarFuncionario(c *gin.Context) {
	var req cadastroRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonInvalido(c)
		return
	}
	u, err := h.auth.CriarFuncionario(c.Request.Context(), req.Email, req.Senha)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusCreated, u)
}
