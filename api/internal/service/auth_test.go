package service

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"adocao/internal/auth"
	"adocao/internal/domain"
	"adocao/internal/repository"
)

func TestMain(m *testing.M) {
	auth.CustoBcrypt = bcrypt.MinCost
	os.Exit(m.Run())
}

// novoServico monta o service com o repositório em memória (mock manual).
func novoServico() (*AuthService, *repository.UsuarioMemoria, *auth.Tokens) {
	repo := repository.NovoUsuarioMemoria()
	tokens := auth.NovoTokens([]byte("segredo-de-teste-com-mais-de-32-bytes!!"), time.Hour)
	return NovoAuthService(repo, tokens), repo, tokens
}

var ctx = context.Background()

func TestRegistrar_CriaAdotanteComSenhaEmHash(t *testing.T) {
	svc, repo, _ := novoServico()

	u, err := svc.Registrar(ctx, "  Ana@Teste.com ", "senha-segura")

	require.NoError(t, err)
	assert.Equal(t, domain.PapelAdotante, u.Papel)
	assert.Equal(t, "ana@teste.com", u.Email, "e-mail deve ser normalizado")
	salvo, _ := repo.BuscarPorID(ctx, u.ID)
	assert.NotEqual(t, "senha-segura", salvo.SenhaHash)
	assert.True(t, auth.ConferirSenha(salvo.SenhaHash, "senha-segura"))
}

func TestRegistrar_ValidaEmailESenha(t *testing.T) {
	casos := []struct {
		nome, email, senha string
	}{
		{"e-mail sem arroba", "ana.teste.com", "senha-segura"},
		{"senha curta", "ana@teste.com", "1234567"},
		{"senha longa demais para o bcrypt", "ana@teste.com", strings.Repeat("a", 73)},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			svc, _, _ := novoServico()

			_, err := svc.Registrar(ctx, c.email, c.senha)

			var validacao domain.ErrValidacao
			assert.ErrorAs(t, err, &validacao)
		})
	}
}

func TestRegistrar_EmailRepetidoDaConflito(t *testing.T) {
	svc, _, _ := novoServico()
	_, _ = svc.Registrar(ctx, "ana@teste.com", "senha-segura")

	_, err := svc.Registrar(ctx, "ANA@teste.com", "outra-senha-123")

	assert.ErrorIs(t, err, domain.ErrEmailEmUso)
}

func TestCriarFuncionario_TemPapelFuncionario(t *testing.T) {
	svc, _, _ := novoServico()

	u, err := svc.CriarFuncionario(ctx, "bia@abrigo.com", "senha-segura")

	require.NoError(t, err)
	assert.Equal(t, domain.PapelFuncionario, u.Papel)
}

func TestLogin_ComCredenciaisCertasDevolveTokenValido(t *testing.T) {
	svc, _, tokens := novoServico()
	u, _ := svc.Registrar(ctx, "ana@teste.com", "senha-segura")

	token, err := svc.Login(ctx, "ana@teste.com", "senha-segura")

	require.NoError(t, err)
	claims, err := tokens.Validar(token)
	require.NoError(t, err)
	assert.Equal(t, u.ID, claims.UsuarioID)
}

func TestLogin_FalhasDevolvemSempreOMesmoErro(t *testing.T) {
	// Não importa o que deu errado: a resposta é igual, para não ajudar um atacante.
	svc, repo, _ := novoServico()
	_, _ = svc.Registrar(ctx, "ana@teste.com", "senha-segura")
	inativo, _ := svc.Registrar(ctx, "inativo@teste.com", "senha-segura")
	repo.Desativar(inativo.ID)

	casos := []struct{ nome, email, senha string }{
		{"e-mail inexistente", "ninguem@teste.com", "senha-segura"},
		{"senha errada", "ana@teste.com", "senha-errada"},
		{"conta inativa", "inativo@teste.com", "senha-segura"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := svc.Login(ctx, c.email, c.senha)
			assert.ErrorIs(t, err, domain.ErrCredenciaisInvalidas)
		})
	}
}

func TestGarantirAdmin_CriaSoNaPrimeiraVez(t *testing.T) {
	svc, repo, _ := novoServico()

	require.NoError(t, svc.GarantirAdmin(ctx, "admin@abrigo.com", "senha-admin-1"))
	require.NoError(t, svc.GarantirAdmin(ctx, "outro@abrigo.com", "senha-admin-2"))

	_, err := repo.BuscarPorEmail(ctx, "admin@abrigo.com")
	assert.NoError(t, err)
	_, err = repo.BuscarPorEmail(ctx, "outro@abrigo.com")
	assert.ErrorIs(t, err, domain.ErrNaoEncontrado, "não deve criar um segundo admin")
}

func TestBuscarAtivo(t *testing.T) {
	svc, repo, _ := novoServico()
	u, _ := svc.Registrar(ctx, "ana@teste.com", "senha-segura")

	_, err := svc.BuscarAtivo(ctx, u.ID)
	assert.NoError(t, err)

	repo.Desativar(u.ID)
	_, err = svc.BuscarAtivo(ctx, u.ID)
	assert.ErrorIs(t, err, domain.ErrUsuarioInativo)

	_, err = svc.BuscarAtivo(ctx, 999)
	assert.ErrorIs(t, err, domain.ErrNaoEncontrado)
}
