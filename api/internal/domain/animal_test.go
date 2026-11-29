package domain

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestData_JSONNoFormatoAnoMesDia(t *testing.T) {
	b, err := json.Marshal(NovaData(2024, time.March, 1))

	require.NoError(t, err)
	assert.Equal(t, `"2024-03-01"`, string(b))
}

func TestData_NaoInformadaViraNull(t *testing.T) {
	b, _ := json.Marshal(Data{})

	assert.Equal(t, "null", string(b))
}

func TestData_LerDoJSON(t *testing.T) {
	var d Data
	require.NoError(t, json.Unmarshal([]byte(`"2024-03-01"`), &d))
	assert.Equal(t, NovaData(2024, time.March, 1), d)

	require.NoError(t, json.Unmarshal([]byte(`null`), &d))
	assert.False(t, d.Informada())

	assert.Error(t, json.Unmarshal([]byte(`"01/03/2024"`), &d), "formato brasileiro deve ser recusado")
}

func TestData_ScanEValue(t *testing.T) {
	var d Data
	require.NoError(t, d.Scan(time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)))
	assert.True(t, d.Informada())

	require.NoError(t, d.Scan(nil))
	assert.False(t, d.Informada())
	v, _ := d.Value()
	assert.Nil(t, v, "data não informada vira NULL no banco")

	assert.Error(t, d.Scan("texto"))
}

func TestEntrada_PermanenciaDias(t *testing.T) {
	entrou := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	agora := time.Date(2026, 11, 11, 9, 0, 0, 0, time.UTC)

	t.Run("sem desfecho conta até agora (dias completos)", func(t *testing.T) {
		e := Entrada{DataHora: entrou}
		assert.True(t, e.Aberta())
		assert.Equal(t, 9, e.PermanenciaDias(agora)) // 9 dias e 23 horas
	})

	t.Run("com desfecho conta até o desfecho", func(t *testing.T) {
		e := Entrada{DataHora: entrou, Desfecho: &Desfecho{Data: entrou.Add(72 * time.Hour)}}
		assert.False(t, e.Aberta())
		assert.Equal(t, 3, e.PermanenciaDias(agora))
	})

	t.Run("desfecho antes da entrada nunca dá número negativo", func(t *testing.T) {
		e := Entrada{DataHora: entrou, Desfecho: &Desfecho{Data: entrou.Add(-time.Hour)}}
		assert.Equal(t, 0, e.PermanenciaDias(agora))
	})
}

func TestEnums_Valido(t *testing.T) {
	assert.True(t, EspecieCao.Valido())
	assert.False(t, Especie("papagaio").Valido())
	assert.True(t, CastracaoDesconhecida.Valido())
	assert.False(t, Castracao("talvez").Valido())
	assert.True(t, OrigemRua.Valido())
	assert.False(t, Origem("").Valido())
	assert.True(t, SaudeGestante.Valido())
	assert.True(t, DesfechoObito.Valido())
	assert.True(t, ProcedimentoVacina.Valido())
	assert.True(t, SexoFemea.Valido())
	assert.False(t, StatusAnimal("perdido").Valido())
}
