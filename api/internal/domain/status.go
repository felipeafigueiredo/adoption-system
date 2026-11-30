package domain

import "fmt"

// StatusAnimal é o status atual do animal.
type StatusAnimal string

const (
	StatusDisponivel   StatusAnimal = "disponivel"
	StatusEmTratamento StatusAnimal = "em_tratamento"
	StatusReservado    StatusAnimal = "reservado"
	StatusAdotado      StatusAnimal = "adotado"
	StatusForaDoAbrigo StatusAnimal = "fora_do_abrigo" // transferido, óbito ou devolvido ao tutor
)

// transicoes é a máquina de estados (padrão State, em versão de tabela):
// para cada status, a lista de status para os quais ele pode ir.
// Toda mudança de status do sistema passa por aqui (RN11).
// Regra nova = mudar uma linha desta tabela, sem caçar "if status == ..." pelo código.
//
// O pedido de adoção não reserva o animal: ele continua disponível no catálogo
// até a aprovação, que o leva direto de disponível para adotado (RN08).
// "Reservado" segue na tabela porque faz parte dos status pedidos na especificação.
var transicoes = map[StatusAnimal][]StatusAnimal{
	StatusDisponivel:   {StatusEmTratamento, StatusReservado, StatusAdotado, StatusForaDoAbrigo},
	StatusEmTratamento: {StatusDisponivel, StatusForaDoAbrigo},
	StatusReservado:    {StatusDisponivel, StatusAdotado},
	StatusAdotado:      {StatusDisponivel, StatusEmTratamento},
	StatusForaDoAbrigo: {StatusDisponivel, StatusEmTratamento},
}

func (s StatusAnimal) Valido() bool {
	_, ok := transicoes[s]
	return ok
}

// PodeIrPara diz se a transição s → novo é permitida.
func (s StatusAnimal) PodeIrPara(novo StatusAnimal) bool {
	return valido(novo, transicoes[s]...)
}

// IrPara devolve o novo status, ou um ErrConflito (HTTP 409) se a transição é proibida.
func (s StatusAnimal) IrPara(novo StatusAnimal) (StatusAnimal, error) {
	if !s.PodeIrPara(novo) {
		return s, ErrConflito{Mensagem: fmt.Sprintf("o animal não pode passar de %q para %q", s, novo)}
	}
	return novo, nil
}

// NoAbrigo diz se o animal está fisicamente no abrigo.
func (s StatusAnimal) NoAbrigo() bool {
	return valido(s, StatusDisponivel, StatusEmTratamento, StatusReservado)
}

// StatusInicial: animal que chega saudável vai para adoção; os demais, para tratamento.
func StatusInicial(c CondicaoSaude) StatusAnimal {
	if c == SaudeSaudavel {
		return StatusDisponivel
	}
	return StatusEmTratamento
}
