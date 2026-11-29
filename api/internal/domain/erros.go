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

// ErrValidacao indica dados de entrada que não seguem as regras (vira HTTP 400).
type ErrValidacao struct {
	Mensagem string
}

func (e ErrValidacao) Error() string { return e.Mensagem }
