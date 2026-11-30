package handler

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"adocao/internal/domain"
	"adocao/internal/middleware"
	"adocao/internal/service"
)

type AdocaoHandler struct {
	adotantes   *service.AdotanteService
	adocao      *service.AdocaoService
	indicadores *service.IndicadoresService
}

func NovoAdocaoHandler(adotantes *service.AdotanteService, adocao *service.AdocaoService,
	indicadores *service.IndicadoresService) *AdocaoHandler {
	return &AdocaoHandler{adotantes: adotantes, adocao: adocao, indicadores: indicadores}
}

// ---------- Formatos de requisição ----------

// adotanteRequest NÃO tem status_triagem: o adotante não escolhe o próprio resultado.
type adotanteRequest struct {
	Nome          string             `json:"nome" binding:"required"`
	CPF           string             `json:"cpf" binding:"required"`
	Telefone      string             `json:"telefone"`
	Cidade        string             `json:"cidade"`
	TipoMoradia   domain.TipoMoradia `json:"tipo_moradia" binding:"required"`
	TemOutrosPets bool               `json:"tem_outros_pets"`
}

type triagemRequest struct {
	Status domain.StatusTriagem `json:"status" binding:"required"`
}

type pedidoRequest struct {
	AnimalID int64 `json:"animal_id" binding:"required"`
}

type recusaRequest struct {
	Motivo string `json:"motivo"` // opcional
}

type devolucaoRequest struct {
	Motivo        domain.MotivoDevolucao `json:"motivo"`
	Detalhe       string                 `json:"detalhe"`
	CondicaoSaude domain.CondicaoSaude   `json:"condicao_saude"`
}

// ---------- Adotantes ----------

// MeuCadastro: GET /api/adotantes/eu (adotante)
func (h *AdocaoHandler) MeuCadastro(c *gin.Context) {
	a, err := h.adotantes.Meu(c.Request.Context(), middleware.UsuarioID(c))
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

// SalvarMeuCadastro: PUT /api/adotantes/eu (adotante)
func (h *AdocaoHandler) SalvarMeuCadastro(c *gin.Context) {
	var req adotanteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonInvalido(c)
		return
	}
	a, err := h.adotantes.SalvarMeu(c.Request.Context(), middleware.UsuarioID(c), domain.Adotante{
		Nome: req.Nome, CPF: req.CPF, Telefone: req.Telefone, Cidade: req.Cidade,
		TipoMoradia: req.TipoMoradia, TemOutrosPets: req.TemOutrosPets,
	})
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

// ListarAdotantes: GET /api/adotantes?triagem= (equipe)
func (h *AdocaoHandler) ListarAdotantes(c *gin.Context) {
	lista, err := h.adotantes.Listar(c.Request.Context(), domain.StatusTriagem(c.Query("triagem")))
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, lista)
}

// AvaliarTriagem: PATCH /api/adotantes/:id/triagem (equipe)
func (h *AdocaoHandler) AvaliarTriagem(c *gin.Context) {
	id, ok := idDaRota(c, "id")
	if !ok {
		return
	}
	var req triagemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonInvalido(c)
		return
	}
	a, err := h.adotantes.AvaliarTriagem(c.Request.Context(), id, req.Status)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

// ---------- Pedidos ----------

// Solicitar: POST /api/pedidos (adotante)
func (h *AdocaoHandler) Solicitar(c *gin.Context) {
	var req pedidoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonInvalido(c)
		return
	}
	p, err := h.adocao.Solicitar(c.Request.Context(), middleware.UsuarioID(c), req.AnimalID)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusCreated, p)
}

// ListarPedidos: GET /api/pedidos?status= (logado; o adotante só vê os seus)
func (h *AdocaoHandler) ListarPedidos(c *gin.Context) {
	lista, err := h.adocao.ListarPedidos(c.Request.Context(), middleware.UsuarioID(c),
		middleware.EhEquipe(c), domain.StatusPedido(c.Query("status")))
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, lista)
}

// Triagem: GET /api/pedidos/:id/triagem (equipe)
func (h *AdocaoHandler) Triagem(c *gin.Context) {
	id, ok := idDaRota(c, "id")
	if !ok {
		return
	}
	r, err := h.adocao.Triagem(c.Request.Context(), id)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

// Aprovar: POST /api/pedidos/:id/aprovar (equipe)
func (h *AdocaoHandler) Aprovar(c *gin.Context) {
	id, ok := idDaRota(c, "id")
	if !ok {
		return
	}
	a, err := h.adocao.Aprovar(c.Request.Context(), id)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

// Recusar: POST /api/pedidos/:id/recusar (equipe)
func (h *AdocaoHandler) Recusar(c *gin.Context) {
	id, ok := idDaRota(c, "id")
	if !ok {
		return
	}
	var req recusaRequest
	// Corpo vazio vale: o motivo é opcional. JSON quebrado continua 400.
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		jsonInvalido(c)
		return
	}
	p, err := h.adocao.Recusar(c.Request.Context(), id, req.Motivo)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

// ---------- Adoções e devoluções ----------

// ListarAdocoes: GET /api/adocoes (logado; o adotante só vê as suas)
func (h *AdocaoHandler) ListarAdocoes(c *gin.Context) {
	lista, err := h.adocao.ListarAdocoes(c.Request.Context(), middleware.UsuarioID(c), middleware.EhEquipe(c))
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, lista)
}

// Devolver: POST /api/adocoes/:id/devolucao (equipe)
func (h *AdocaoHandler) Devolver(c *gin.Context) {
	id, ok := idDaRota(c, "id")
	if !ok {
		return
	}
	var req devolucaoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonInvalido(c)
		return
	}
	d, e, err := h.adocao.Devolver(c.Request.Context(), id, service.DadosDevolucao(req))
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"devolucao": d, "entrada": e})
}

// ---------- Indicadores ----------

// Indicadores: GET /api/indicadores (admin; só existe com FEATURE_INDICADORES=true)
func (h *AdocaoHandler) Indicadores(c *gin.Context) {
	ind, err := h.indicadores.Calcular(c.Request.Context())
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, ind)
}
