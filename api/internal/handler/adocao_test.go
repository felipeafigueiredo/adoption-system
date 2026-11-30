package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func cadastroAdotante(cpf string) gin.H {
	return gin.H{"nome": "Ana Souza", "cpf": cpf, "telefone": "84999990000", "cidade": "Natal", "tipo_moradia": "casa"}
}

func idDe(t *testing.T, corpo []byte) int64 {
	t.Helper()
	var r struct{ ID int64 }
	require.NoError(t, json.Unmarshal(corpo, &r))
	return r.ID
}

// prepararAdocao: adotante com cadastro e triagem aprovada, animal disponível e pedido feito.
func (c cenario) prepararAdocao(t *testing.T, p papeis) (adotanteID, animalID, pedidoID int64) {
	t.Helper()
	w := c.requisicao(http.MethodPut, "/api/adotantes/eu", p.adotante, cadastroAdotante("529.982.247-25"))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	adotanteID = idDe(t, w.Body.Bytes())
	w = c.requisicao(http.MethodPatch, fmt.Sprintf("/api/adotantes/%d/triagem", adotanteID), p.funcionario, gin.H{"status": "aprovado"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	animalID, _ = c.cadastrar(t, p.funcionario, "saudavel")
	w = c.requisicao(http.MethodPost, "/api/pedidos", p.adotante, gin.H{"animal_id": animalID})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	return adotanteID, animalID, idDe(t, w.Body.Bytes())
}

func TestAdocao_Permissoes(t *testing.T) {
	c := novoCenario(t)
	p := c.papeis(t)

	soAdotante := []struct{ metodo, caminho string }{
		{http.MethodGet, "/api/adotantes/eu"},
		{http.MethodPut, "/api/adotantes/eu"},
		{http.MethodPost, "/api/pedidos"},
	}
	for _, r := range soAdotante {
		t.Run("só adotante: "+r.metodo+" "+r.caminho, func(t *testing.T) {
			assert.Equal(t, http.StatusUnauthorized, c.requisicao(r.metodo, r.caminho, "", gin.H{}).Code)
			assert.Equal(t, http.StatusForbidden, c.requisicao(r.metodo, r.caminho, p.funcionario, gin.H{}).Code,
				"funcionário não faz pedido em nome de ninguém")
		})
	}

	soEquipe := []struct{ metodo, caminho string }{
		{http.MethodGet, "/api/adotantes"},
		{http.MethodPatch, "/api/adotantes/1/triagem"},
		{http.MethodGet, "/api/pedidos/1/triagem"},
		{http.MethodPost, "/api/pedidos/1/aprovar"},
		{http.MethodPost, "/api/pedidos/1/recusar"},
		{http.MethodPost, "/api/adocoes/1/devolucao"},
	}
	for _, r := range soEquipe {
		t.Run("só equipe: "+r.metodo+" "+r.caminho, func(t *testing.T) {
			assert.Equal(t, http.StatusUnauthorized, c.requisicao(r.metodo, r.caminho, "", gin.H{}).Code)
			assert.Equal(t, http.StatusForbidden, c.requisicao(r.metodo, r.caminho, p.adotante, gin.H{}).Code,
				"adotante não aprova o próprio pedido")
		})
	}

	t.Run("listagens exigem login", func(t *testing.T) {
		assert.Equal(t, http.StatusUnauthorized, c.requisicao(http.MethodGet, "/api/pedidos", "", nil).Code)
		assert.Equal(t, http.StatusUnauthorized, c.requisicao(http.MethodGet, "/api/adocoes", "", nil).Code)
	})

	t.Run("indicadores: só admin", func(t *testing.T) {
		assert.Equal(t, http.StatusUnauthorized, c.requisicao(http.MethodGet, "/api/indicadores", "", nil).Code)
		assert.Equal(t, http.StatusForbidden, c.requisicao(http.MethodGet, "/api/indicadores", p.funcionario, nil).Code)
		assert.Equal(t, http.StatusForbidden, c.requisicao(http.MethodGet, "/api/indicadores", p.adotante, nil).Code)
		w := c.requisicao(http.MethodGet, "/api/indicadores", p.admin, nil)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"adocoes":3`)
	})
}

func TestIndicadores_FeatureFlagDesligada(t *testing.T) {
	c := novoCenarioCom(t, false)
	admin := c.login(t, "admin@abrigo.com", "senha-admin-123")

	assert.Equal(t, http.StatusNotFound, c.requisicao(http.MethodGet, "/api/indicadores", admin, nil).Code)
	assert.Contains(t, c.requisicao(http.MethodGet, "/api/health", "", nil).Body.String(), `"indicadores":false`)
}

func TestAdocao_FluxoCompletoPelaAPI(t *testing.T) {
	c := novoCenario(t)
	p := c.papeis(t)
	_, animalID, pedidoID := c.prepararAdocao(t, p)

	// Com o pedido em análise, o animal continua no catálogo
	assert.Equal(t, http.StatusOK, c.requisicao(http.MethodGet, fmt.Sprintf("/api/animais/%d", animalID), "", nil).Code)

	// A equipe vê a triagem e aprova
	w := c.requisicao(http.MethodGet, fmt.Sprintf("/api/pedidos/%d/triagem", pedidoID), p.funcionario, nil)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"aprovado":true`)
	w = c.requisicao(http.MethodPost, fmt.Sprintf("/api/pedidos/%d/aprovar", pedidoID), p.funcionario, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	adocaoID := idDe(t, w.Body.Bytes())

	// Adotado, o animal sai do catálogo
	assert.Equal(t, http.StatusNotFound, c.requisicao(http.MethodGet, fmt.Sprintf("/api/animais/%d", animalID), "", nil).Code)

	// Aprovar de novo: 409
	assert.Equal(t, http.StatusConflict,
		c.requisicao(http.MethodPost, fmt.Sprintf("/api/pedidos/%d/aprovar", pedidoID), p.funcionario, nil).Code)

	// O adotante vê a própria adoção
	w = c.requisicao(http.MethodGet, "/api/adocoes", p.adotante, nil)
	assert.Contains(t, w.Body.String(), fmt.Sprintf(`"id":%d`, adocaoID))

	// Devolução: motivo obrigatório (400), depois 201 com a nova entrada
	caminho := fmt.Sprintf("/api/adocoes/%d/devolucao", adocaoID)
	assert.Equal(t, http.StatusBadRequest,
		c.requisicao(http.MethodPost, caminho, p.funcionario, gin.H{"condicao_saude": "saudavel"}).Code)
	w = c.requisicao(http.MethodPost, caminho, p.funcionario,
		gin.H{"motivo": "mudanca", "detalhe": "mudou de cidade", "condicao_saude": "saudavel"})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), `"origem":"devolucao"`)

	// O animal volta ao catálogo
	assert.Equal(t, http.StatusOK, c.requisicao(http.MethodGet, fmt.Sprintf("/api/animais/%d", animalID), "", nil).Code)
}

func TestAdocao_CodigosDeResposta(t *testing.T) {
	c := novoCenario(t)
	p := c.papeis(t)

	t.Run("pedido sem cadastro de adotante: 422", func(t *testing.T) {
		animalID, _ := c.cadastrar(t, p.funcionario, "saudavel")
		w := c.requisicao(http.MethodPost, "/api/pedidos", p.adotante, gin.H{"animal_id": animalID})
		assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	})

	t.Run("meu cadastro antes de preencher: 404", func(t *testing.T) {
		assert.Equal(t, http.StatusNotFound, c.requisicao(http.MethodGet, "/api/adotantes/eu", p.adotante, nil).Code)
	})

	t.Run("CPF inválido: 400", func(t *testing.T) {
		w := c.requisicao(http.MethodPut, "/api/adotantes/eu", p.adotante, cadastroAdotante("123.456.789-00"))
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("adotante não se autoaprova mandando status_triagem", func(t *testing.T) {
		corpo := cadastroAdotante("529.982.247-25")
		corpo["status_triagem"] = "aprovado"
		w := c.requisicao(http.MethodPut, "/api/adotantes/eu", p.adotante, corpo)
		require.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"status_triagem":"pendente"`)
	})

	t.Run("aprovar com triagem pendente: 422", func(t *testing.T) {
		animalID, _ := c.cadastrar(t, p.funcionario, "saudavel")
		w := c.requisicao(http.MethodPost, "/api/pedidos", p.adotante, gin.H{"animal_id": animalID})
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
		w = c.requisicao(http.MethodPost, fmt.Sprintf("/api/pedidos/%d/aprovar", idDe(t, w.Body.Bytes())), p.funcionario, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
		assert.Contains(t, w.Body.String(), "triagem")
	})

	t.Run("segundo pedido pelo mesmo animal: 409", func(t *testing.T) {
		animalID, _ := c.cadastrar(t, p.funcionario, "saudavel")
		require.Equal(t, http.StatusCreated, c.requisicao(http.MethodPost, "/api/pedidos", p.adotante, gin.H{"animal_id": animalID}).Code)
		assert.Equal(t, http.StatusConflict, c.requisicao(http.MethodPost, "/api/pedidos", p.adotante, gin.H{"animal_id": animalID}).Code)
	})

	t.Run("recusa: o motivo é opcional (com, sem e sem corpo: 200)", func(t *testing.T) {
		for _, corpo := range []any{gin.H{"motivo": "sem quintal"}, gin.H{}, nil} {
			animalID, _ := c.cadastrar(t, p.funcionario, "saudavel")
			w := c.requisicao(http.MethodPost, "/api/pedidos", p.adotante, gin.H{"animal_id": animalID})
			caminho := fmt.Sprintf("/api/pedidos/%d/recusar", idDe(t, w.Body.Bytes()))
			w = c.requisicao(http.MethodPost, caminho, p.funcionario, corpo)
			assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
			assert.Contains(t, w.Body.String(), `"status":"recusado"`)
		}
	})

	t.Run("triagem com status inválido: 400; adotante inexistente: 404", func(t *testing.T) {
		assert.Equal(t, http.StatusBadRequest, c.requisicao(http.MethodPatch, "/api/adotantes/1/triagem", p.funcionario, gin.H{"status": "talvez"}).Code)
		assert.Equal(t, http.StatusNotFound, c.requisicao(http.MethodPatch, "/api/adotantes/999/triagem", p.funcionario, gin.H{"status": "aprovado"}).Code)
	})

	t.Run("JSON quebrado e campos ausentes: 400", func(t *testing.T) {
		assert.Equal(t, http.StatusBadRequest, c.requisicao(http.MethodPost, "/api/pedidos", p.adotante, gin.H{}).Code)
		assert.Equal(t, http.StatusBadRequest, c.requisicao(http.MethodPut, "/api/adotantes/eu", p.adotante, "texto").Code)
		assert.Equal(t, http.StatusBadRequest, c.requisicao(http.MethodPost, "/api/pedidos/1/recusar", p.funcionario, "texto").Code)
		assert.Equal(t, http.StatusBadRequest, c.requisicao(http.MethodPost, "/api/adocoes/1/devolucao", p.funcionario, "texto").Code)
		assert.Equal(t, http.StatusBadRequest, c.requisicao(http.MethodPatch, "/api/adotantes/1/triagem", p.funcionario, "texto").Code)
	})

	t.Run("ids inexistentes: 404", func(t *testing.T) {
		f := p.funcionario
		assert.Equal(t, http.StatusNotFound, c.requisicao(http.MethodPost, "/api/pedidos/999/aprovar", f, nil).Code)
		assert.Equal(t, http.StatusNotFound, c.requisicao(http.MethodGet, "/api/pedidos/999/triagem", f, nil).Code)
		assert.Equal(t, http.StatusNotFound, c.requisicao(http.MethodPost, "/api/adocoes/999/devolucao", f,
			gin.H{"motivo": "mudanca", "condicao_saude": "saudavel"}).Code)
	})
}

func TestAdocao_RegraDeDono(t *testing.T) {
	c := novoCenario(t)
	p := c.papeis(t)
	c.prepararAdocao(t, p)

	// Uma segunda adotante, sem pedidos.
	c.requisicao(http.MethodPost, "/api/auth/registrar", "", gin.H{"email": "bia@teste.com", "senha": "senha-segura"})
	outra := c.login(t, "bia@teste.com", "senha-segura")

	contar := func(token, caminho string) int {
		w := c.requisicao(http.MethodGet, caminho, token, nil)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var lista []map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &lista))
		return len(lista)
	}

	assert.Equal(t, 1, contar(p.adotante, "/api/pedidos"), "vê o próprio pedido")
	assert.Equal(t, 0, contar(outra, "/api/pedidos"), "não vê o pedido da outra adotante")
	assert.Equal(t, 1, contar(p.funcionario, "/api/pedidos"), "a equipe vê todos")
	assert.Equal(t, 1, contar(p.funcionario, "/api/pedidos?status=em_analise"))
	assert.Equal(t, 1, contar(p.funcionario, "/api/adotantes?triagem=aprovado"))
	assert.Equal(t, 0, contar(outra, "/api/adocoes"))
	assert.Equal(t, http.StatusBadRequest, c.requisicao(http.MethodGet, "/api/pedidos?status=talvez", p.funcionario, nil).Code)
}
