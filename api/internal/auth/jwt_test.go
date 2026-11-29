package auth

import (
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"adocao/internal/domain"
)

var segredoTeste = []byte("segredo-de-teste-com-mais-de-32-bytes!!")

func TestMain(m *testing.M) {
	CustoBcrypt = bcrypt.MinCost // testes rápidos
	os.Exit(m.Run())
}

func usuarioTeste() domain.Usuario {
	return domain.Usuario{ID: 7, Email: "ana@teste.com", Papel: domain.PapelFuncionario, Ativo: true}
}

func TestToken_GeradoEValidadoDevolveAsClaims(t *testing.T) {
	// Arrange
	tokens := NovoTokens(segredoTeste, time.Hour)
	token, err := tokens.Gerar(usuarioTeste())
	require.NoError(t, err)

	// Act
	claims, err := tokens.Validar(token)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, Claims{UsuarioID: 7, Papel: domain.PapelFuncionario}, claims)
}

func TestToken_ExpiradoEhRecusado(t *testing.T) {
	tokens := NovoTokens(segredoTeste, time.Hour)
	token, _ := tokens.Gerar(usuarioTeste())

	// Simula que se passaram 2 horas, sem esperar de verdade (teste determinístico).
	tokens.agora = func() time.Time { return time.Now().Add(2 * time.Hour) }
	_, err := tokens.Validar(token)

	assert.ErrorIs(t, err, domain.ErrTokenInvalido)
}

func TestToken_AssinadoComOutroSegredoEhRecusado(t *testing.T) {
	outro := NovoTokens([]byte("um-segredo-totalmente-diferente-32b!!"), time.Hour)
	token, _ := outro.Gerar(usuarioTeste())

	_, err := NovoTokens(segredoTeste, time.Hour).Validar(token)

	assert.ErrorIs(t, err, domain.ErrTokenInvalido)
}

func TestToken_ComAlgNoneEhRecusado(t *testing.T) {
	// Ataque clássico: o token diz "não tenho assinatura" e espera ser aceito.
	claims := claimsJWT{
		Papel: "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "1",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).
		SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	_, err = NovoTokens(segredoTeste, time.Hour).Validar(token)

	assert.ErrorIs(t, err, domain.ErrTokenInvalido)
}

func TestToken_SemExpiracaoEhRecusado(t *testing.T) {
	claims := claimsJWT{Papel: "admin", RegisteredClaims: jwt.RegisteredClaims{Subject: "1"}}
	token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(segredoTeste)

	_, err := NovoTokens(segredoTeste, time.Hour).Validar(token)

	assert.ErrorIs(t, err, domain.ErrTokenInvalido)
}

func TestToken_ComPapelDesconhecidoEhRecusado(t *testing.T) {
	claims := claimsJWT{
		Papel: "superusuario",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "1",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(segredoTeste)

	_, err := NovoTokens(segredoTeste, time.Hour).Validar(token)

	assert.ErrorIs(t, err, domain.ErrTokenInvalido)
}

func TestToken_LixoEhRecusado(t *testing.T) {
	_, err := NovoTokens(segredoTeste, time.Hour).Validar("isto.nao.e-um-token")

	assert.ErrorIs(t, err, domain.ErrTokenInvalido)
}
