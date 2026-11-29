package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"adocao/internal/domain"
	"adocao/internal/middleware"
	"adocao/internal/repository"
	"adocao/internal/service"
)

type AnimalHandler struct {
	svc *service.AnimalService
}

func NovoAnimalHandler(svc *service.AnimalService) *AnimalHandler {
	return &AnimalHandler{svc: svc}
}

// ---------- Formatos de requisição (o que o cliente envia) ----------

type entradaRequest struct {
	DataHora      *time.Time           `json:"data_hora"` // opcional; padrão: agora
	Origem        domain.Origem        `json:"origem" binding:"required"`
	CondicaoSaude domain.CondicaoSaude `json:"condicao_saude"` // obrigatória: checada no service (RN01)
	Endereco      domain.Endereco      `json:"endereco"`
}

func (r entradaRequest) paraDominio() domain.Entrada {
	e := domain.Entrada{Origem: r.Origem, CondicaoSaude: r.CondicaoSaude, Endereco: r.Endereco}
	if r.DataHora != nil {
		e.DataHora = *r.DataHora
	}
	return e
}

type novoAnimalRequest struct {
	Nome               string           `json:"nome"`
	Especie            domain.Especie   `json:"especie" binding:"required"`
	Filhote            bool             `json:"filhote"`
	Sexo               domain.Sexo      `json:"sexo"`
	Castracao          domain.Castracao `json:"castracao"`
	RacaPrincipal      string           `json:"raca_principal"`
	CorPrincipal       string           `json:"cor_principal"`
	CorSecundaria      string           `json:"cor_secundaria"`
	DataNascimento     domain.Data      `json:"data_nascimento"`
	NascimentoEstimado *bool            `json:"nascimento_estimado" binding:"required"` // ponteiro: distingue "false" de "não enviado"
	FotoURL            string           `json:"foto_url"`
	Entrada            *entradaRequest  `json:"entrada" binding:"required"`
}

type alteracaoAnimalRequest struct {
	Nome               *string           `json:"nome"`
	Especie            *domain.Especie   `json:"especie"`
	Filhote            *bool             `json:"filhote"`
	Sexo               *domain.Sexo      `json:"sexo"`
	Castracao          *domain.Castracao `json:"castracao"`
	RacaPrincipal      *string           `json:"raca_principal"`
	CorPrincipal       *string           `json:"cor_principal"`
	CorSecundaria      *string           `json:"cor_secundaria"`
	DataNascimento     *domain.Data      `json:"data_nascimento"`
	NascimentoEstimado *bool             `json:"nascimento_estimado"`
	FotoURL            *string           `json:"foto_url"`
}

type statusRequest struct {
	Status domain.StatusAnimal `json:"status" binding:"required"`
}

type desfechoRequest struct {
	Tipo domain.TipoDesfecho `json:"tipo" binding:"required"`
	Data *time.Time          `json:"data"` // opcional; padrão: agora
}

type procedimentoRequest struct {
	Tipo      domain.TipoProcedimento `json:"tipo" binding:"required"`
	Descricao string                  `json:"descricao"`
	Data      domain.Data             `json:"data"`
}

// ---------- Handlers ----------

// Listar: GET /api/animais?status=&especie= (público; a equipe vê todos os status)
func (h *AnimalHandler) Listar(c *gin.Context) {
	filtro := repository.FiltroAnimais{
		Status:  domain.StatusAnimal(c.Query("status")),
		Especie: domain.Especie(c.Query("especie")),
	}
	animais, err := h.svc.Listar(c.Request.Context(), filtro, middleware.EhEquipe(c))
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, animais)
}

// Buscar: GET /api/animais/:id (público)
func (h *AnimalHandler) Buscar(c *gin.Context) {
	id, ok := idDaRota(c, "id")
	if !ok {
		return
	}
	a, err := h.svc.Buscar(c.Request.Context(), id, middleware.EhEquipe(c))
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

// Cadastrar: POST /api/animais (equipe). Cria o animal e a primeira entrada.
func (h *AnimalHandler) Cadastrar(c *gin.Context) {
	var req novoAnimalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonInvalido(c)
		return
	}
	animal := domain.Animal{
		Nome: req.Nome, Especie: req.Especie, Filhote: req.Filhote, Sexo: req.Sexo,
		Castracao: req.Castracao, RacaPrincipal: req.RacaPrincipal, CorPrincipal: req.CorPrincipal,
		CorSecundaria: req.CorSecundaria, DataNascimento: req.DataNascimento,
		NascimentoEstimado: *req.NascimentoEstimado, FotoURL: req.FotoURL,
	}
	a, e, err := h.svc.Cadastrar(c.Request.Context(), animal, req.Entrada.paraDominio())
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"animal": a, "entrada": e})
}

// Atualizar: PATCH /api/animais/:id (equipe). Só os campos enviados mudam.
func (h *AnimalHandler) Atualizar(c *gin.Context) {
	id, ok := idDaRota(c, "id")
	if !ok {
		return
	}
	var req alteracaoAnimalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonInvalido(c)
		return
	}
	a, err := h.svc.Atualizar(c.Request.Context(), id, service.AlteracaoAnimal(req))
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

// MudarStatus: PATCH /api/animais/:id/status (equipe)
func (h *AnimalHandler) MudarStatus(c *gin.Context) {
	id, ok := idDaRota(c, "id")
	if !ok {
		return
	}
	var req statusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonInvalido(c)
		return
	}
	a, err := h.svc.MudarStatusManual(c.Request.Context(), id, req.Status)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

// ListarEntradas: GET /api/animais/:id/entradas (equipe)
func (h *AnimalHandler) ListarEntradas(c *gin.Context) {
	id, ok := idDaRota(c, "id")
	if !ok {
		return
	}
	entradas, err := h.svc.ListarEntradas(c.Request.Context(), id)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, entradas)
}

// RegistrarReentrada: POST /api/animais/:id/entradas (equipe)
func (h *AnimalHandler) RegistrarReentrada(c *gin.Context) {
	id, ok := idDaRota(c, "id")
	if !ok {
		return
	}
	var req entradaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonInvalido(c)
		return
	}
	e, err := h.svc.RegistrarReentrada(c.Request.Context(), id, req.paraDominio())
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusCreated, e)
}

// RegistrarDesfecho: POST /api/entradas/:id/desfecho (equipe)
func (h *AnimalHandler) RegistrarDesfecho(c *gin.Context) {
	id, ok := idDaRota(c, "id")
	if !ok {
		return
	}
	var req desfechoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonInvalido(c)
		return
	}
	var data time.Time
	if req.Data != nil {
		data = *req.Data
	}
	d, err := h.svc.RegistrarDesfecho(c.Request.Context(), id, req.Tipo, data)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusCreated, d)
}

// ListarProcedimentos: GET /api/animais/:id/procedimentos (equipe)
func (h *AnimalHandler) ListarProcedimentos(c *gin.Context) {
	id, ok := idDaRota(c, "id")
	if !ok {
		return
	}
	procs, err := h.svc.ListarProcedimentos(c.Request.Context(), id)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, procs)
}

// RegistrarProcedimento: POST /api/animais/:id/procedimentos (equipe)
func (h *AnimalHandler) RegistrarProcedimento(c *gin.Context) {
	id, ok := idDaRota(c, "id")
	if !ok {
		return
	}
	var req procedimentoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonInvalido(c)
		return
	}
	p, err := h.svc.RegistrarProcedimento(c.Request.Context(), domain.Procedimento{
		AnimalID: id, Tipo: req.Tipo, Descricao: req.Descricao, Data: req.Data,
	})
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusCreated, p)
}

// idDaRota lê um id numérico da URL. Se não for número, responde 400.
func idDaRota(c *gin.Context, nome string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(nome), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "id inválido na URL"})
		return 0, false
	}
	return id, true
}
