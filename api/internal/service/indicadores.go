package service

import (
	"context"

	"adocao/internal/domain"
	"adocao/internal/repository"
)

// IndicadoresService entrega os indicadores do painel do admin.
// O cálculo é feito no banco (SQL); aqui fica só a porta de entrada, para o handler
// continuar falando apenas com services.
type IndicadoresService struct {
	repo repository.IndicadoresRepository
}

func NovoIndicadoresService(repo repository.IndicadoresRepository) *IndicadoresService {
	return &IndicadoresService{repo: repo}
}

func (s *IndicadoresService) Calcular(ctx context.Context) (domain.Indicadores, error) {
	return s.repo.Calcular(ctx)
}
