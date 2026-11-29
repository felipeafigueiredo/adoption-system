// Package auth cuida do hash de senhas e dos tokens JWT.
package auth

import "golang.org/x/crypto/bcrypt"

// CustoBcrypt define quanto trabalho o bcrypt faz. Cada +1 dobra o tempo.
// 12 leva cerca de 0,25 s por senha: imperceptível no login, caro para quem
// tenta adivinhar milhões de senhas.
// Os testes baixam para bcrypt.MinCost no TestMain, para a suíte continuar rápida.
var CustoBcrypt = 12

// GerarHash transforma a senha em um hash bcrypt (com salt aleatório embutido).
func GerarHash(senha string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(senha), CustoBcrypt)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// ConferirSenha compara a senha digitada com o hash guardado.
func ConferirSenha(hash, senha string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(senha)) == nil
}
