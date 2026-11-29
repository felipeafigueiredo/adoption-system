package repository

import (
	"context"

	"adocao/internal/domain"
)

// FiltroAnimais: campos vazios não filtram.
type FiltroAnimais struct {
	Status  domain.StatusAnimal
	Especie domain.Especie
}

// AnimalRepository guarda animais, entradas, desfechos e procedimentos.
//
// As operações que mexem em mais de uma tabela (ex.: gravar desfecho E mudar o status)
// são um método só, executado numa transação: ou tudo acontece, ou nada.
//
// Mudanças de status usam "compare-and-set": recebem o status antigo (de) e o novo (para)
// e só gravam se o animal ainda estiver no status antigo. Se outra requisição mudou o
// status no meio do caminho, devolvem ErrConflito em vez de sobrescrever.
type AnimalRepository interface {
	CriarComEntrada(ctx context.Context, a *domain.Animal, e *domain.Entrada) error
	BuscarPorID(ctx context.Context, id int64) (domain.Animal, error)
	Listar(ctx context.Context, f FiltroAnimais) ([]domain.Animal, error)
	// Atualizar grava os dados permanentes. Não mexe no status.
	Atualizar(ctx context.Context, a domain.Animal) error
	MudarStatus(ctx context.Context, id int64, de, para domain.StatusAnimal) error

	BuscarEntrada(ctx context.Context, id int64) (domain.Entrada, error)
	// ListarEntradas devolve as entradas do animal (mais recente primeiro), cada uma com seu desfecho.
	ListarEntradas(ctx context.Context, animalID int64) ([]domain.Entrada, error)
	// RegistrarEntrada grava a reentrada e muda o status do animal.
	RegistrarEntrada(ctx context.Context, e *domain.Entrada, de, para domain.StatusAnimal) error
	// RegistrarDesfecho grava o desfecho e muda o status. ErrConflito se a entrada já tem desfecho.
	RegistrarDesfecho(ctx context.Context, d *domain.Desfecho, animalID int64, de, para domain.StatusAnimal) error

	ListarProcedimentos(ctx context.Context, animalID int64) ([]domain.Procedimento, error)
	// RegistrarProcedimento grava o procedimento; se castrar = true, marca o animal como castrado (RN12).
	RegistrarProcedimento(ctx context.Context, p *domain.Procedimento, castrar bool) error
}

// erroStatusMudou é devolvido quando o compare-and-set falha.
var erroStatusMudou = domain.ErrConflito{
	Mensagem: "o status do animal mudou enquanto a operação acontecia; recarregue e tente de novo",
}
