// Package service contém as regras de negócio. Não sabe nada de HTTP nem de SQL.
package service

import (
	"context"
	"errors"
	"strings"
	"sync"

	"adocao/internal/auth"
	"adocao/internal/domain"
	"adocao/internal/repository"
)

const (
	senhaMinima = 8
	senhaMaxima = 72 // limite do bcrypt: bytes além de 72 seriam ignorados
)

// hashFalso é usado quando o e-mail não existe: o login confere a senha contra ele
// para gastar o mesmo tempo de um e-mail existente. Assim, medir o tempo de resposta
// não revela quais e-mails têm conta. É gerado uma única vez, no primeiro uso.
var hashFalso = sync.OnceValue(func() string {
	h, _ := auth.GerarHash("senha-de-uma-conta-que-nao-existe")
	return h
})

// AuthService cuida de cadastro, login e criação de contas.
type AuthService struct {
	usuarios repository.UsuarioRepository
	tokens   *auth.Tokens
}

func NovoAuthService(usuarios repository.UsuarioRepository, tokens *auth.Tokens) *AuthService {
	return &AuthService{usuarios: usuarios, tokens: tokens}
}

// Registrar cria uma conta de adotante (cadastro público).
func (s *AuthService) Registrar(ctx context.Context, email, senha string) (domain.Usuario, error) {
	return s.criar(ctx, email, senha, domain.PapelAdotante)
}

// CriarFuncionario é usado pelo admin.
func (s *AuthService) CriarFuncionario(ctx context.Context, email, senha string) (domain.Usuario, error) {
	return s.criar(ctx, email, senha, domain.PapelFuncionario)
}

// GarantirAdmin cria a conta de admin na primeira subida, se ainda não houver nenhuma.
func (s *AuthService) GarantirAdmin(ctx context.Context, email, senha string) error {
	existe, err := s.usuarios.ExisteAdmin(ctx)
	if err != nil || existe {
		return err
	}
	_, err = s.criar(ctx, email, senha, domain.PapelAdmin)
	return err
}

// Login confere e-mail e senha e devolve um token JWT.
// Qualquer falha (e-mail inexistente, senha errada, conta inativa) gera o MESMO erro,
// para não revelar a um atacante qual parte estava errada.
func (s *AuthService) Login(ctx context.Context, email, senha string) (string, error) {
	u, err := s.usuarios.BuscarPorEmail(ctx, normalizarEmail(email))
	if errors.Is(err, domain.ErrNaoEncontrado) {
		auth.ConferirSenha(hashFalso(), senha) // gasta o mesmo tempo
		return "", domain.ErrCredenciaisInvalidas
	}
	if err != nil {
		return "", err
	}
	if !auth.ConferirSenha(u.SenhaHash, senha) || !u.Ativo {
		return "", domain.ErrCredenciaisInvalidas
	}
	return s.tokens.Gerar(u)
}

// BuscarAtivo é usado pelo middleware: o token pode ser válido, mas a conta ter sido desativada.
func (s *AuthService) BuscarAtivo(ctx context.Context, id int64) (domain.Usuario, error) {
	u, err := s.usuarios.BuscarPorID(ctx, id)
	if err != nil {
		return u, err
	}
	if !u.Ativo {
		return u, domain.ErrUsuarioInativo
	}
	return u, nil
}

func (s *AuthService) criar(ctx context.Context, email, senha string, papel domain.Papel) (domain.Usuario, error) {
	email = normalizarEmail(email)
	if !strings.Contains(email, "@") {
		return domain.Usuario{}, domain.ErrValidacao{Mensagem: "e-mail inválido"}
	}
	if len(senha) < senhaMinima || len(senha) > senhaMaxima {
		return domain.Usuario{}, domain.ErrValidacao{Mensagem: "a senha deve ter entre 8 e 72 caracteres"}
	}

	hash, err := auth.GerarHash(senha)
	if err != nil {
		return domain.Usuario{}, err
	}
	u := domain.Usuario{Email: email, SenhaHash: hash, Papel: papel, Ativo: true}
	if err := s.usuarios.Criar(ctx, &u); err != nil {
		return domain.Usuario{}, err
	}
	return u, nil
}

// normalizarEmail evita contas duplicadas como "Ana@x.com" e "ana@x.com ".
func normalizarEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
