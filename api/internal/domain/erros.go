package domain

import "errors"

// Erros de domínio. Os handlers traduzem cada um para um código HTTP.
var (
	ErrNaoEncontrado        = errors.New("registro não encontrado")
	ErrEmailEmUso           = errors.New("e-mail já cadastrado")
	ErrCredenciaisInvalidas = errors.New("credenciais inválidas")
	ErrTokenInvalido        = errors.New("token inválido ou expirado")
	ErrUsuarioInativo       = errors.New("usuário inativo")
)

// ErrValidacao indica dados de entrada mal preenchidos: campo faltando, valor fora da lista (HTTP 400).
type ErrValidacao struct {
	Mensagem string
}

func (e ErrValidacao) Error() string { return e.Mensagem }

// ErrRegra indica dados bem preenchidos que violam uma regra de negócio (HTTP 422).
// Exemplo: endereço onde o animal foi encontrado é o endereço do abrigo.
type ErrRegra struct {
	Mensagem string
}

func (e ErrRegra) Error() string { return e.Mensagem }

// ErrConflito indica que a operação não combina com o estado atual (HTTP 409).
// Exemplo: registrar desfecho numa entrada que já tem desfecho.
type ErrConflito struct {
	Mensagem string
}

func (e ErrConflito) Error() string { return e.Mensagem }
