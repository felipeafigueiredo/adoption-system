package domain

import "time"

// ---------- Listas fixas (enums) ----------

type Especie string

const (
	EspecieCao  Especie = "cao"
	EspecieGato Especie = "gato"
)

type Sexo string

const (
	SexoMacho        Sexo = "macho"
	SexoFemea        Sexo = "femea"
	SexoDesconhecido Sexo = "desconhecido"
)

// Castracao tem três estados (RN04): animais sem histórico ficam "desconhecido",
// e não "nao", que era o erro da base de Austin.
type Castracao string

const (
	CastracaoSim          Castracao = "sim"
	CastracaoNao          Castracao = "nao"
	CastracaoDesconhecida Castracao = "desconhecido"
)

type Origem string

const (
	OrigemRua                 Origem = "rua_recolhimento"
	OrigemProgramaComunitario Origem = "programa_comunitario"
	OrigemEntregaTutor        Origem = "entrega_tutor"
	OrigemDevolucao           Origem = "devolucao"
	OrigemOutras              Origem = "outras"
)

type CondicaoSaude string

const (
	SaudeSaudavel CondicaoSaude = "saudavel"
	SaudeFerido   CondicaoSaude = "ferido"
	SaudeDoente   CondicaoSaude = "doente"
	SaudeGestante CondicaoSaude = "gestante"
	SaudeOutro    CondicaoSaude = "outro"
)

type TipoDesfecho string

const (
	DesfechoAdocao           TipoDesfecho = "adocao"
	DesfechoDevolucaoAoTutor TipoDesfecho = "devolucao_ao_tutor"
	DesfechoTransferencia    TipoDesfecho = "transferencia"
	DesfechoObito            TipoDesfecho = "obito"
)

type TipoProcedimento string

const (
	ProcedimentoVacina     TipoProcedimento = "vacina"
	ProcedimentoCastracao  TipoProcedimento = "castracao"
	ProcedimentoTratamento TipoProcedimento = "tratamento"
)

// valido é um ajudante genérico: o valor está na lista?
func valido[T comparable](v T, lista ...T) bool {
	for _, item := range lista {
		if v == item {
			return true
		}
	}
	return false
}

func (e Especie) Valido() bool { return valido(e, EspecieCao, EspecieGato) }
func (s Sexo) Valido() bool    { return valido(s, SexoMacho, SexoFemea, SexoDesconhecido) }
func (c Castracao) Valido() bool {
	return valido(c, CastracaoSim, CastracaoNao, CastracaoDesconhecida)
}
func (o Origem) Valido() bool {
	return valido(o, OrigemRua, OrigemProgramaComunitario, OrigemEntregaTutor, OrigemDevolucao, OrigemOutras)
}
func (c CondicaoSaude) Valido() bool {
	return valido(c, SaudeSaudavel, SaudeFerido, SaudeDoente, SaudeGestante, SaudeOutro)
}
func (t TipoDesfecho) Valido() bool {
	return valido(t, DesfechoAdocao, DesfechoDevolucaoAoTutor, DesfechoTransferencia, DesfechoObito)
}
func (t TipoProcedimento) Valido() bool {
	return valido(t, ProcedimentoVacina, ProcedimentoCastracao, ProcedimentoTratamento)
}

// ---------- Entidades ----------

// Animal guarda os dados permanentes do pet. O que muda a cada chegada fica em Entrada.
type Animal struct {
	ID                 int64        `json:"id"`
	Nome               string       `json:"nome"`
	Especie            Especie      `json:"especie"`
	Filhote            bool         `json:"filhote"`
	Sexo               Sexo         `json:"sexo"`
	Castracao          Castracao    `json:"castracao"`
	RacaPrincipal      string       `json:"raca_principal"`
	CorPrincipal       string       `json:"cor_principal"`
	CorSecundaria      string       `json:"cor_secundaria"`
	DataNascimento     Data         `json:"data_nascimento"`
	NascimentoEstimado bool         `json:"nascimento_estimado"`
	FotoURL            string       `json:"foto_url"`
	Status             StatusAnimal `json:"status"`
}

// Endereco de onde o animal foi encontrado. CEP fica separado (RN03).
type Endereco struct {
	Logradouro string `json:"logradouro"`
	Numero     string `json:"numero"`
	Bairro     string `json:"bairro"`
	Cidade     string `json:"cidade"`
	UF         string `json:"uf"`
	CEP        string `json:"cep"`
}

// Entrada é cada chegada do animal ao abrigo (um animal tem várias: relação 1:N).
type Entrada struct {
	ID            int64         `json:"id"`
	AnimalID      int64         `json:"animal_id"`
	DataHora      time.Time     `json:"data_hora"`
	Origem        Origem        `json:"origem"`
	CondicaoSaude CondicaoSaude `json:"condicao_saude"`
	Endereco      Endereco      `json:"endereco"`
	DevolucaoID   *int64        `json:"devolucao_id"`
	Desfecho      *Desfecho     `json:"desfecho"`
}

// Desfecho é como uma entrada terminou.
type Desfecho struct {
	ID        int64        `json:"id"`
	EntradaID int64        `json:"entrada_id"`
	Tipo      TipoDesfecho `json:"tipo"`
	Data      time.Time    `json:"data"`
}

// Aberta diz se o animal ainda está no abrigo por causa desta entrada.
func (e Entrada) Aberta() bool { return e.Desfecho == nil }

// PermanenciaDias conta os dias completos entre a entrada e o desfecho.
// Se ainda não houve desfecho, conta até "agora".
func (e Entrada) PermanenciaDias(agora time.Time) int {
	fim := agora
	if e.Desfecho != nil {
		fim = e.Desfecho.Data
	}
	if fim.Before(e.DataHora) {
		return 0
	}
	return int(fim.Sub(e.DataHora).Hours() / 24)
}

// Procedimento de saúde: vacina, castração ou tratamento.
type Procedimento struct {
	ID        int64            `json:"id"`
	AnimalID  int64            `json:"animal_id"`
	Tipo      TipoProcedimento `json:"tipo"`
	Descricao string           `json:"descricao"`
	Data      Data             `json:"data"`
}
