// Package domain guarda as entidades e regras que não dependem de HTTP nem de banco.
package domain

import "time"

// Papel define o que um usuário pode fazer no sistema.
type Papel string

const (
	PapelAdmin       Papel = "admin"
	PapelFuncionario Papel = "funcionario"
	PapelAdotante    Papel = "adotante"
)

// Valido diz se o papel é um dos três conhecidos.
func (p Papel) Valido() bool {
	switch p {
	case PapelAdmin, PapelFuncionario, PapelAdotante:
		return true
	}
	return false
}

// Usuario é uma conta que pode fazer login.
// A tag json:"-" garante que o hash da senha nunca saia em uma resposta da API.
type Usuario struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	SenhaHash string    `json:"-"`
	Papel     Papel     `json:"papel"`
	Ativo     bool      `json:"ativo"`
	CriadoEm  time.Time `json:"criado_em"`
}
