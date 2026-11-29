package domain

import (
	"strings"
	"time"
)

// ---------- Listas fixas (enums) ----------

type TipoMoradia string

const (
	MoradiaCasa        TipoMoradia = "casa"
	MoradiaApartamento TipoMoradia = "apartamento"
)

type StatusTriagem string

const (
	TriagemPendente  StatusTriagem = "pendente"
	TriagemAprovado  StatusTriagem = "aprovado"
	TriagemReprovado StatusTriagem = "reprovado"
)

type StatusPedido string

const (
	PedidoEmAnalise StatusPedido = "em_analise"
	PedidoAprovado  StatusPedido = "aprovado"
	PedidoRecusado  StatusPedido = "recusado"
)

type MotivoDevolucao string

const (
	MotivoComportamento     MotivoDevolucao = "comportamento"
	MotivoSaude             MotivoDevolucao = "saude"
	MotivoIncompatibilidade MotivoDevolucao = "incompatibilidade"
	MotivoMudanca           MotivoDevolucao = "mudanca"
	MotivoOutro             MotivoDevolucao = "outro"
)

func (t TipoMoradia) Valido() bool { return valido(t, MoradiaCasa, MoradiaApartamento) }
func (s StatusTriagem) Valido() bool {
	return valido(s, TriagemPendente, TriagemAprovado, TriagemReprovado)
}
func (s StatusPedido) Valido() bool {
	return valido(s, PedidoEmAnalise, PedidoAprovado, PedidoRecusado)
}
func (m MotivoDevolucao) Valido() bool {
	return valido(m, MotivoComportamento, MotivoSaude, MotivoIncompatibilidade, MotivoMudanca, MotivoOutro)
}

// ---------- Entidades ----------

// Adotante é o cadastro de quem quer adotar. Cada conta de adotante tem no máximo um.
type Adotante struct {
	ID            int64         `json:"id"`
	UsuarioID     int64         `json:"usuario_id"`
	Email         string        `json:"email"` // vem da conta (usuario), só leitura
	Nome          string        `json:"nome"`
	CPF           string        `json:"cpf"`
	Telefone      string        `json:"telefone"`
	Cidade        string        `json:"cidade"`
	TipoMoradia   TipoMoradia   `json:"tipo_moradia"`
	TemOutrosPets bool          `json:"tem_outros_pets"`
	StatusTriagem StatusTriagem `json:"status_triagem"`
}

// PedidoAdocao é o pedido de um adotante por um animal.
type PedidoAdocao struct {
	ID           int64        `json:"id"`
	AdotanteID   int64        `json:"adotante_id"`
	AnimalID     int64        `json:"animal_id"`
	Status       StatusPedido `json:"status"`
	CriadoEm     time.Time    `json:"criado_em"`
	MotivoRecusa string       `json:"motivo_recusa"`
	// Preenchidos nas listagens, para a tela não precisar buscar um por um.
	AnimalNome   string `json:"animal_nome"`
	AdotanteNome string `json:"adotante_nome"`
}

// Adocao nasce da aprovação de um pedido. Fica ligada à entrada que ela encerrou.
type Adocao struct {
	ID           int64      `json:"id"`
	PedidoID     int64      `json:"pedido_id"`
	AnimalID     int64      `json:"animal_id"`
	AdotanteID   int64      `json:"adotante_id"`
	EntradaID    int64      `json:"entrada_id"`
	Data         time.Time  `json:"data"`
	Devolucao    *Devolucao `json:"devolucao"` // nil = o animal continua com o adotante
	AnimalNome   string     `json:"animal_nome"`
	AdotanteNome string     `json:"adotante_nome"`
}

// Devolucao é o animal adotado voltando ao abrigo. Gera uma nova entrada (RN09).
type Devolucao struct {
	ID         int64           `json:"id"`
	AdocaoID   int64           `json:"adocao_id"`
	AdotanteID int64           `json:"adotante_id"`
	Data       time.Time       `json:"data"`
	Motivo     MotivoDevolucao `json:"motivo"`
	Detalhe    string          `json:"detalhe"`
}

// ---------- CPF ----------

// NormalizarCPF tira pontos, traços e espaços: "123.456.789-09" vira "12345678909".
func NormalizarCPF(cpf string) string {
	var b strings.Builder
	for _, r := range cpf {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// CPFValido confere os 11 dígitos e os dois dígitos verificadores.
// O cálculo é o oficial: cada dígito verificador é uma soma ponderada dos anteriores.
func CPFValido(cpf string) bool {
	if len(cpf) != 11 {
		return false
	}
	iguais := true
	for i := 1; i < 11; i++ {
		if cpf[i] != cpf[0] {
			iguais = false
		}
	}
	if iguais { // 000.000.000-00, 111.111.111-11... passam na conta, mas não existem
		return false
	}
	digito := func(n int) byte {
		soma := 0
		for i := 0; i < n; i++ {
			soma += int(cpf[i]-'0') * (n + 1 - i)
		}
		resto := soma * 10 % 11
		if resto == 10 {
			resto = 0
		}
		return byte('0' + resto)
	}
	return cpf[9] == digito(9) && cpf[10] == digito(10)
}

// ---------- Indicadores ----------

// Indicadores do abrigo (seção 2.4 do plano). Taxas vão de 0 a 1.
type Indicadores struct {
	EntradasEncerradas   int                   `json:"entradas_encerradas"`
	Adocoes              int                   `json:"adocoes"`
	TaxaAdocao           float64               `json:"taxa_adocao"`
	TempoMedioAdocaoDias float64               `json:"tempo_medio_adocao_dias"`
	Devolucoes           int                   `json:"devolucoes"`
	TaxaDevolucao        float64               `json:"taxa_devolucao"`
	ReentradaPorEspecie  []ReentradaPorEspecie `json:"reentrada_por_especie"`
}

// ReentradaPorEspecie: Reentradas são as entradas que não foram a primeira do animal.
type ReentradaPorEspecie struct {
	Especie    Especie `json:"especie"`
	Entradas   int     `json:"entradas"`
	Reentradas int     `json:"reentradas"`
	Taxa       float64 `json:"taxa"`
}
