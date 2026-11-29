package integracao

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"adocao/internal/auth"
	"adocao/internal/domain"
	"adocao/internal/handler"
	"adocao/internal/middleware"
	"adocao/internal/repository"
	"adocao/internal/service"
)

func limparAnimais(t *testing.T) {
	t.Helper()
	limpar(t)
	_, err := db.Exec(`TRUNCATE animal, entrada, desfecho, procedimento RESTART IDENTITY CASCADE`)
	require.NoError(t, err)
}

func TestAnimalPostgres_CriarComEntradaEListar(t *testing.T) {
	limparAnimais(t)
	repo := repository.NovoAnimalPostgres(db)
	ctx := context.Background()

	a := domain.Animal{
		Nome: "Mia", Especie: domain.EspecieGato, Filhote: true, Sexo: domain.SexoFemea,
		Castracao: domain.CastracaoDesconhecida, DataNascimento: domain.NovaData(2026, 5, 10),
		NascimentoEstimado: true, Status: domain.StatusDisponivel,
	}
	e := domain.Entrada{
		DataHora: time.Date(2026, 11, 1, 9, 30, 0, 0, time.UTC), Origem: domain.OrigemRua,
		CondicaoSaude: domain.SaudeSaudavel, Endereco: domain.Endereco{Logradouro: "Av. Brasil", UF: "RN", CEP: "59000000"},
	}
	require.NoError(t, repo.CriarComEntrada(ctx, &a, &e))
	assert.NotZero(t, a.ID)
	assert.Equal(t, a.ID, e.AnimalID)

	lido, err := repo.BuscarPorID(ctx, a.ID)
	require.NoError(t, err)
	assert.Equal(t, a, lido, "o que foi gravado volta igual, inclusive a data de nascimento")

	gatos, _ := repo.Listar(ctx, repository.FiltroAnimais{Especie: domain.EspecieGato})
	caes, _ := repo.Listar(ctx, repository.FiltroAnimais{Especie: domain.EspecieCao})
	assert.Len(t, gatos, 1)
	assert.Len(t, caes, 0)

	entradas, err := repo.ListarEntradas(ctx, a.ID)
	require.NoError(t, err)
	require.Len(t, entradas, 1)
	assert.Equal(t, "RN", entradas[0].Endereco.UF, "CHAR(2) sem espaços sobrando")
	assert.Equal(t, "59000000", entradas[0].Endereco.CEP)
	assert.Nil(t, entradas[0].Desfecho)
}

func TestAnimalPostgres_MudarStatusEhCompareAndSet(t *testing.T) {
	limparAnimais(t)
	repo := repository.NovoAnimalPostgres(db)
	ctx := context.Background()
	a := domain.Animal{Especie: domain.EspecieCao, Sexo: domain.SexoMacho, Castracao: domain.CastracaoNao, Status: domain.StatusDisponivel}
	e := domain.Entrada{DataHora: time.Now(), Origem: domain.OrigemRua, CondicaoSaude: domain.SaudeSaudavel}
	require.NoError(t, repo.CriarComEntrada(ctx, &a, &e))

	// Duas requisições leram "disponivel" ao mesmo tempo; a primeira muda, a segunda chega atrasada.
	require.NoError(t, repo.MudarStatus(ctx, a.ID, domain.StatusDisponivel, domain.StatusReservado))
	err := repo.MudarStatus(ctx, a.ID, domain.StatusDisponivel, domain.StatusEmTratamento)

	assert.IsType(t, domain.ErrConflito{}, err)
	atual, _ := repo.BuscarPorID(ctx, a.ID)
	assert.Equal(t, domain.StatusReservado, atual.Status, "a segunda não sobrescreveu a primeira")
}

func TestAnimalPostgres_DesfechoEmTransacao(t *testing.T) {
	limparAnimais(t)
	repo := repository.NovoAnimalPostgres(db)
	ctx := context.Background()
	a := domain.Animal{Especie: domain.EspecieCao, Sexo: domain.SexoMacho, Castracao: domain.CastracaoNao, Status: domain.StatusDisponivel}
	e := domain.Entrada{DataHora: time.Now().Add(-time.Hour), Origem: domain.OrigemRua, CondicaoSaude: domain.SaudeSaudavel}
	require.NoError(t, repo.CriarComEntrada(ctx, &a, &e))

	// Status "de" errado: o UPDATE falha e o INSERT do desfecho é DESFEITO junto (rollback).
	d := domain.Desfecho{EntradaID: e.ID, Tipo: domain.DesfechoObito, Data: time.Now()}
	err := repo.RegistrarDesfecho(ctx, &d, a.ID, domain.StatusEmTratamento, domain.StatusForaDoAbrigo)
	require.Error(t, err)
	entrada, _ := repo.BuscarEntrada(ctx, e.ID)
	assert.Nil(t, entrada.Desfecho, "transação: ou tudo, ou nada")

	// Agora certo.
	require.NoError(t, repo.RegistrarDesfecho(ctx, &d, a.ID, domain.StatusDisponivel, domain.StatusForaDoAbrigo))
	entrada, _ = repo.BuscarEntrada(ctx, e.ID)
	require.NotNil(t, entrada.Desfecho)
	assert.Equal(t, domain.DesfechoObito, entrada.Desfecho.Tipo)

	// Segundo desfecho: a restrição UNIQUE do banco vira ErrConflito.
	d2 := domain.Desfecho{EntradaID: e.ID, Tipo: domain.DesfechoTransferencia, Data: time.Now()}
	err = repo.RegistrarDesfecho(ctx, &d2, a.ID, domain.StatusForaDoAbrigo, domain.StatusForaDoAbrigo)
	assert.IsType(t, domain.ErrConflito{}, err)
}

func TestBanco_RecusaCEPInvalidoMesmoSemPassarPeloService(t *testing.T) {
	limparAnimais(t)
	_, err := db.Exec(`INSERT INTO animal (especie, nascimento_estimado) VALUES ('cao', true)`)
	require.NoError(t, err)

	_, err = db.Exec(`INSERT INTO entrada (animal_id, data_hora, origem, condicao_saude, cep)
	                  VALUES (1, now(), 'rua_recolhimento', 'saudavel', '123')`)
	assert.Error(t, err, "o CHECK do banco é a última barreira")

	_, err = db.Exec(`INSERT INTO entrada (animal_id, data_hora, origem) VALUES (1, now(), 'rua_recolhimento')`)
	assert.Error(t, err, "condicao_saude NOT NULL (RN01)")
}

// TestFluxoDoAnimal percorre a vida de um animal pela API, com o banco real.
func TestFluxoDoAnimal(t *testing.T) {
	limparAnimais(t)
	tokens := auth.NovoTokens([]byte("segredo-de-teste-com-mais-de-32-bytes!!"), time.Hour)
	authSvc := service.NovoAuthService(repository.NovoUsuarioPostgres(db), tokens)
	_, err := authSvc.CriarFuncionario(context.Background(), "bia@abrigo.com", "senha-func-123")
	require.NoError(t, err)
	router := handler.NovoRouter(handler.Dependencias{
		Auth:        authSvc,
		Animais:     service.NovoAnimalService(repository.NovoAnimalPostgres(db), "Rua do Abrigo, 100"),
		Tokens:      tokens,
		LimiteLogin: middleware.NovoLimiteTentativas(100, time.Minute),
	})
	chamar := func(metodo, caminho, token string, corpo any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(corpo)
		req := httptest.NewRequest(metodo, caminho, &buf)
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	token, err := authSvc.Login(context.Background(), "bia@abrigo.com", "senha-func-123")
	require.NoError(t, err)

	// 1. Chega ferido: vai para tratamento e não aparece no catálogo
	w := chamar(http.MethodPost, "/api/animais", token, gin.H{
		"nome": "Rex", "especie": "cao", "nascimento_estimado": false, "data_nascimento": "2024-02-10",
		"entrada": gin.H{"origem": "rua_recolhimento", "condicao_saude": "ferido",
			"endereco": gin.H{"logradouro": "Av. Brasil", "numero": "50", "cep": "59000-000", "uf": "RN"}},
	})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var criado struct {
		Animal  domain.Animal
		Entrada domain.Entrada
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &criado))
	id, entrada := criado.Animal.ID, criado.Entrada.ID
	assert.Equal(t, domain.StatusEmTratamento, criado.Animal.Status)
	assert.Contains(t, chamar(http.MethodGet, "/api/animais", "", nil).Body.String(), "[]")

	// 2. Vacina e castração; recupera e entra no catálogo
	assert.Equal(t, http.StatusCreated, chamar(http.MethodPost, fmt.Sprintf("/api/animais/%d/procedimentos", id), token,
		gin.H{"tipo": "vacina", "descricao": "V10", "data": "2026-11-02"}).Code)
	assert.Equal(t, http.StatusCreated, chamar(http.MethodPost, fmt.Sprintf("/api/animais/%d/procedimentos", id), token,
		gin.H{"tipo": "castracao", "data": "2026-11-03"}).Code)
	w = chamar(http.MethodPatch, fmt.Sprintf("/api/animais/%d/status", id), token, gin.H{"status": "disponivel"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), `"castracao":"sim"`)
	assert.Contains(t, chamar(http.MethodGet, "/api/animais", "", nil).Body.String(), `"nome":"Rex"`)

	// 3. Transferido: sai do abrigo
	assert.Equal(t, http.StatusCreated, chamar(http.MethodPost, fmt.Sprintf("/api/entradas/%d/desfecho", entrada), token,
		gin.H{"tipo": "transferencia"}).Code)
	assert.Contains(t, chamar(http.MethodGet, "/api/animais", "", nil).Body.String(), "[]")

	// 4. Volta meses depois: reentrada ligada ao mesmo animal
	assert.Equal(t, http.StatusCreated, chamar(http.MethodPost, fmt.Sprintf("/api/animais/%d/entradas", id), token,
		gin.H{"origem": "entrega_tutor", "condicao_saude": "saudavel"}).Code)

	// 5. Histórico: 2 entradas, a mais recente aberta, a antiga com desfecho
	w = chamar(http.MethodGet, fmt.Sprintf("/api/animais/%d/entradas", id), token, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var historico []service.EntradaComPermanencia
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &historico))
	require.Len(t, historico, 2)
	assert.Nil(t, historico[0].Desfecho)
	require.NotNil(t, historico[1].Desfecho)
	assert.Equal(t, domain.DesfechoTransferencia, historico[1].Desfecho.Tipo)

	w = chamar(http.MethodGet, fmt.Sprintf("/api/animais/%d/procedimentos", id), token, nil)
	assert.Contains(t, w.Body.String(), `"descricao":"V10"`)
	assert.Contains(t, w.Body.String(), `"data":"2026-11-02"`)
}
