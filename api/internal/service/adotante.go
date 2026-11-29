package service

import (
	"context"
	"strings"

	"adocao/internal/domain"
	"adocao/internal/repository"
)

// AdotanteService cuida do cadastro do adotante e da avaliação da triagem.
type AdotanteService struct {
	repo repository.AdocaoRepository
}

func NovoAdotanteService(repo repository.AdocaoRepository) *AdotanteService {
	return &AdotanteService{repo: repo}
}

// SalvarMeu cria ou atualiza o cadastro do adotante logado.
// A triagem sempre volta para "pendente": a equipe precisa reavaliar dados novos,
// e o adotante nunca consegue aprovar a si mesmo mandando status_triagem no JSON.
func (s *AdotanteService) SalvarMeu(ctx context.Context, usuarioID int64, dados domain.Adotante) (domain.Adotante, error) {
	a := domain.Adotante{
		UsuarioID:     usuarioID,
		Nome:          strings.TrimSpace(dados.Nome),
		CPF:           domain.NormalizarCPF(dados.CPF),
		Telefone:      strings.TrimSpace(dados.Telefone),
		Cidade:        strings.TrimSpace(dados.Cidade),
		TipoMoradia:   dados.TipoMoradia,
		TemOutrosPets: dados.TemOutrosPets,
		StatusTriagem: domain.TriagemPendente,
	}
	switch {
	case a.Nome == "":
		return a, domain.ErrValidacao{Mensagem: "o nome é obrigatório"}
	case !domain.CPFValido(a.CPF):
		return a, domain.ErrValidacao{Mensagem: "CPF inválido"}
	case !a.TipoMoradia.Valido():
		return a, domain.ErrValidacao{Mensagem: "tipo de moradia inválido: use casa ou apartamento"}
	}
	if err := s.repo.SalvarAdotante(ctx, &a); err != nil {
		return a, err
	}
	return s.repo.BuscarAdotante(ctx, a.ID) // devolve completo (com o e-mail da conta)
}

func (s *AdotanteService) Meu(ctx context.Context, usuarioID int64) (domain.Adotante, error) {
	return s.repo.BuscarAdotantePorUsuario(ctx, usuarioID)
}

func (s *AdotanteService) Listar(ctx context.Context, triagem domain.StatusTriagem) ([]domain.Adotante, error) {
	if triagem != "" && !triagem.Valido() {
		return nil, domain.ErrValidacao{Mensagem: "status de triagem inválido"}
	}
	return s.repo.ListarAdotantes(ctx, triagem)
}

// AvaliarTriagem: a equipe aprova, reprova ou volta para pendente.
func (s *AdotanteService) AvaliarTriagem(ctx context.Context, adotanteID int64, status domain.StatusTriagem) (domain.Adotante, error) {
	if !status.Valido() {
		return domain.Adotante{}, domain.ErrValidacao{Mensagem: "status de triagem inválido: use pendente, aprovado ou reprovado"}
	}
	if err := s.repo.MudarTriagem(ctx, adotanteID, status); err != nil {
		return domain.Adotante{}, err
	}
	return s.repo.BuscarAdotante(ctx, adotanteID)
}
