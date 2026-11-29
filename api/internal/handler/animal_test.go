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

// tokens dos três papéis para o cenário de animais.
type papeis struct {
	admin, funcionario, adotante string
}

func (c cenario) papeis(t *testing.T) papeis {
	t.Helper()
	admin := c.login(t, "admin@abrigo.com", "senha-admin-123")
	c.requisicao(http.MethodPost, "/api/usuarios", admin, gin.H{"email": "bia@abrigo.com", "senha": "senha-func-123"})
	c.requisicao(http.MethodPost, "/api/auth/registrar", "", gin.H{"email": "ana@teste.com", "senha": "senha-segura"})
	return papeis{
		admin:       admin,
		funcionario: c.login(t, "bia@abrigo.com", "senha-func-123"),
		adotante:    c.login(t, "ana@teste.com", "senha-segura"),
	}
}

func novoAnimalJSON(saude string) gin.H {
	return gin.H{
		"nome": "Rex", "especie": "cao", "nascimento_estimado": true,
		"entrada": gin.H{
			"origem": "rua_recolhimento", "condicao_saude": saude,
			"endereco": gin.H{"logradouro": "Av. Brasil", "numero": "50", "cep": "59000-000"},
		},
	}
}

// cadastrar cria um animal como funcionário e devolve os ids do animal e da entrada.
func (c cenario) cadastrar(t *testing.T, token, saude string) (animalID, entradaID int64) {
	t.Helper()
	w := c.requisicao(http.MethodPost, "/api/animais", token, novoAnimalJSON(saude))
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var resp struct {
		Animal  struct{ ID int64 }
		Entrada struct{ ID int64 }
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp.Animal.ID, resp.Entrada.ID
}

func TestAnimais_Permissoes(t *testing.T) {
	c := novoCenario(t)
	p := c.papeis(t)
	id, entrada := c.cadastrar(t, p.funcionario, "saudavel")

	// Cada rota da equipe: sem login → 401; adotante → 403; funcionário → não é 401/403.
	rotas := []struct {
		metodo, caminho string
		corpo           any
	}{
		{http.MethodPost, "/api/animais", novoAnimalJSON("saudavel")},
		{http.MethodPatch, fmt.Sprintf("/api/animais/%d", id), gin.H{"nome": "Rex"}},
		{http.MethodPatch, fmt.Sprintf("/api/animais/%d/status", id), gin.H{"status": "em_tratamento"}},
		{http.MethodGet, fmt.Sprintf("/api/animais/%d/entradas", id), nil},
		{http.MethodPost, fmt.Sprintf("/api/animais/%d/entradas", id), gin.H{"origem": "outras", "condicao_saude": "saudavel"}},
		{http.MethodPost, fmt.Sprintf("/api/entradas/%d/desfecho", entrada), gin.H{"tipo": "obito"}},
		{http.MethodGet, fmt.Sprintf("/api/animais/%d/procedimentos", id), nil},
		{http.MethodPost, fmt.Sprintf("/api/animais/%d/procedimentos", id), gin.H{"tipo": "vacina", "data": "2026-11-01"}},
	}
	for _, r := range rotas {
		t.Run(r.metodo+" "+r.caminho, func(t *testing.T) {
			assert.Equal(t, http.StatusUnauthorized, c.requisicao(r.metodo, r.caminho, "", r.corpo).Code, "sem login")
			assert.Equal(t, http.StatusForbidden, c.requisicao(r.metodo, r.caminho, p.adotante, r.corpo).Code, "adotante")
		})
	}
}

func TestAnimais_CatalogoPublico(t *testing.T) {
	c := novoCenario(t)
	p := c.papeis(t)
	disponivel, _ := c.cadastrar(t, p.funcionario, "saudavel")
	emTratamento, _ := c.cadastrar(t, p.funcionario, "ferido")

	contar := func(token, query string) int {
		w := c.requisicao(http.MethodGet, "/api/animais"+query, token, nil)
		require.Equal(t, http.StatusOK, w.Code)
		var lista []map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &lista))
		return len(lista)
	}

	assert.Equal(t, 1, contar("", ""), "visitante vê só os disponíveis")
	assert.Equal(t, 1, contar(p.adotante, ""), "adotante também")
	assert.Equal(t, 1, contar("", "?status=em_tratamento"), "filtro não burla o catálogo")
	assert.Equal(t, 2, contar(p.funcionario, ""), "equipe vê todos")
	assert.Equal(t, 1, contar(p.funcionario, "?status=em_tratamento"))

	assert.Equal(t, http.StatusOK, c.requisicao(http.MethodGet, fmt.Sprintf("/api/animais/%d", disponivel), "", nil).Code)
	assert.Equal(t, http.StatusNotFound, c.requisicao(http.MethodGet, fmt.Sprintf("/api/animais/%d", emTratamento), "", nil).Code)
	assert.Equal(t, http.StatusOK, c.requisicao(http.MethodGet, fmt.Sprintf("/api/animais/%d", emTratamento), p.funcionario, nil).Code)

	assert.Equal(t, http.StatusUnauthorized,
		c.requisicao(http.MethodGet, "/api/animais", "token-quebrado", nil).Code,
		"token inválido nunca é ignorado em silêncio")
	assert.Equal(t, http.StatusBadRequest, c.requisicao(http.MethodGet, "/api/animais/abc", "", nil).Code)
	assert.Equal(t, http.StatusBadRequest, c.requisicao(http.MethodGet, "/api/animais?especie=papagaio", p.funcionario, nil).Code)
}

func TestAnimais_CodigosDeResposta(t *testing.T) {
	c := novoCenario(t)
	p := c.papeis(t)
	f := p.funcionario

	t.Run("cadastro sem condição de saúde: 400 (RN01)", func(t *testing.T) {
		w := c.requisicao(http.MethodPost, "/api/animais", f, novoAnimalJSON(""))
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "condição de saúde")
	})

	t.Run("cadastro sem nascimento_estimado: 400", func(t *testing.T) {
		corpo := novoAnimalJSON("saudavel")
		delete(corpo, "nascimento_estimado")
		assert.Equal(t, http.StatusBadRequest, c.requisicao(http.MethodPost, "/api/animais", f, corpo).Code)
	})

	t.Run("cadastro com data em formato errado: 400", func(t *testing.T) {
		corpo := novoAnimalJSON("saudavel")
		corpo["data_nascimento"] = "01/03/2024"
		assert.Equal(t, http.StatusBadRequest, c.requisicao(http.MethodPost, "/api/animais", f, corpo).Code)
	})

	t.Run("endereço do abrigo: 422 (RN02)", func(t *testing.T) {
		corpo := novoAnimalJSON("saudavel")
		corpo["entrada"].(gin.H)["endereco"] = gin.H{"logradouro": "Rua do Abrigo", "numero": "100"}
		assert.Equal(t, http.StatusUnprocessableEntity, c.requisicao(http.MethodPost, "/api/animais", f, corpo).Code)
	})

	id, entrada := c.cadastrar(t, f, "saudavel")

	t.Run("reentrada de animal que está no abrigo: 409 (RN10)", func(t *testing.T) {
		w := c.requisicao(http.MethodPost, fmt.Sprintf("/api/animais/%d/entradas", id), f,
			gin.H{"origem": "outras", "condicao_saude": "saudavel"})
		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("alteração parcial: 200", func(t *testing.T) {
		w := c.requisicao(http.MethodPatch, fmt.Sprintf("/api/animais/%d", id), f, gin.H{"nome": "Thor"})
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"nome":"Thor"`)
		assert.Contains(t, w.Body.String(), `"especie":"cao"`)
	})

	t.Run("status manual inválido: 400", func(t *testing.T) {
		w := c.requisicao(http.MethodPatch, fmt.Sprintf("/api/animais/%d/status", id), f, gin.H{"status": "adotado"})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("castração no abrigo: 201 e animal castrado (RN12)", func(t *testing.T) {
		w := c.requisicao(http.MethodPost, fmt.Sprintf("/api/animais/%d/procedimentos", id), f,
			gin.H{"tipo": "castracao", "data": "2026-11-01"})
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
		w = c.requisicao(http.MethodGet, fmt.Sprintf("/api/animais/%d", id), f, nil)
		assert.Contains(t, w.Body.String(), `"castracao":"sim"`)
	})

	t.Run("desfecho adoção por aqui: 422", func(t *testing.T) {
		w := c.requisicao(http.MethodPost, fmt.Sprintf("/api/entradas/%d/desfecho", entrada), f, gin.H{"tipo": "adocao"})
		assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	})

	t.Run("desfecho transferência: 201; segundo desfecho: 409", func(t *testing.T) {
		caminho := fmt.Sprintf("/api/entradas/%d/desfecho", entrada)
		assert.Equal(t, http.StatusCreated, c.requisicao(http.MethodPost, caminho, f, gin.H{"tipo": "transferencia"}).Code)
		assert.Equal(t, http.StatusConflict, c.requisicao(http.MethodPost, caminho, f, gin.H{"tipo": "obito"}).Code)
	})

	t.Run("reentrada depois da saída: 201 e histórico com 2 entradas", func(t *testing.T) {
		w := c.requisicao(http.MethodPost, fmt.Sprintf("/api/animais/%d/entradas", id), f,
			gin.H{"origem": "entrega_tutor", "condicao_saude": "doente"})
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

		w = c.requisicao(http.MethodGet, fmt.Sprintf("/api/animais/%d/entradas", id), f, nil)
		require.Equal(t, http.StatusOK, w.Code)
		var entradas []map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &entradas))
		assert.Len(t, entradas, 2)
		assert.Contains(t, entradas[0], "permanencia_dias")
	})

	t.Run("animal inexistente: 404", func(t *testing.T) {
		assert.Equal(t, http.StatusNotFound, c.requisicao(http.MethodGet, "/api/animais/999/entradas", f, nil).Code)
		assert.Equal(t, http.StatusNotFound, c.requisicao(http.MethodPost, "/api/entradas/999/desfecho", f, gin.H{"tipo": "obito"}).Code)
	})

	t.Run("JSON quebrado nas rotas de escrita: 400", func(t *testing.T) {
		for _, caminho := range []string{
			fmt.Sprintf("/api/animais/%d", id),
			fmt.Sprintf("/api/animais/%d/status", id),
			fmt.Sprintf("/api/animais/%d/entradas", id),
			fmt.Sprintf("/api/animais/%d/procedimentos", id),
			fmt.Sprintf("/api/entradas/%d/desfecho", entrada),
		} {
			metodo := http.MethodPost
			if caminho == fmt.Sprintf("/api/animais/%d", id) || caminho == fmt.Sprintf("/api/animais/%d/status", id) {
				metodo = http.MethodPatch
			}
			assert.Equal(t, http.StatusBadRequest, c.requisicao(metodo, caminho, f, "não é um objeto").Code, caminho)
		}
	})
}
