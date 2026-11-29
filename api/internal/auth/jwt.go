package auth

import (
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"adocao/internal/domain"
)

// Claims são as informações que a API tira de um token válido.
type Claims struct {
	UsuarioID int64
	Papel     domain.Papel
}

// claimsJWT é o formato gravado dentro do token.
// RegisteredClaims traz os campos padrão: sub, exp, iat.
type claimsJWT struct {
	Papel string `json:"papel"`
	jwt.RegisteredClaims
}

// Tokens gera e valida JWTs assinados com HS256.
type Tokens struct {
	segredo  []byte
	validade time.Duration
	agora    func() time.Time // trocável nos testes para simular a passagem do tempo
}

func NovoTokens(segredo []byte, validade time.Duration) *Tokens {
	return &Tokens{segredo: segredo, validade: validade, agora: time.Now}
}

// Gerar cria um token para o usuário, válido por t.validade.
func (t *Tokens) Gerar(u domain.Usuario) (string, error) {
	agora := t.agora()
	claims := claimsJWT{
		Papel: string(u.Papel),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(u.ID, 10),
			IssuedAt:  jwt.NewNumericDate(agora),
			ExpiresAt: jwt.NewNumericDate(agora.Add(t.validade)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.segredo)
}

// Validar confere assinatura, algoritmo e expiração e devolve as claims.
func (t *Tokens) Validar(token string) (Claims, error) {
	var c claimsJWT
	_, err := jwt.ParseWithClaims(token, &c,
		func(*jwt.Token) (any, error) { return t.segredo, nil },
		jwt.WithValidMethods([]string{"HS256"}), // recusa "alg: none" e outros algoritmos
		jwt.WithExpirationRequired(),            // token sem exp não vale
		jwt.WithTimeFunc(t.agora),
	)
	if err != nil {
		return Claims{}, domain.ErrTokenInvalido
	}

	id, err := strconv.ParseInt(c.Subject, 10, 64)
	papel := domain.Papel(c.Papel)
	if err != nil || id <= 0 || !papel.Valido() {
		return Claims{}, domain.ErrTokenInvalido
	}
	return Claims{UsuarioID: id, Papel: papel}, nil
}
