package repository

import (
	"context"

	"adocao/internal/domain"
)

// FiltroPedidos: campos vazios (0 ou "") não filtram.
type FiltroPedidos struct {
	AdotanteID int64
	Status     domain.StatusPedido
}

// AdocaoRepository guarda adotantes, pedidos, adoções e devoluções.
//
// Como no AnimalRepository, cada operação que mexe em várias tabelas é um método só,
// numa transação, e as mudanças de status são compare-and-set.
type AdocaoRepository interface {
	// SalvarAdotante cria ou atualiza o cadastro da conta (um por conta). CPF repetido: ErrConflito.
	SalvarAdotante(ctx context.Context, a *domain.Adotante) error
	BuscarAdotante(ctx context.Context, id int64) (domain.Adotante, error)
	BuscarAdotantePorUsuario(ctx context.Context, usuarioID int64) (domain.Adotante, error)
	ListarAdotantes(ctx context.Context, triagem domain.StatusTriagem) ([]domain.Adotante, error)
	MudarTriagem(ctx context.Context, adotanteID int64, status domain.StatusTriagem) error
	ContarDevolucoes(ctx context.Context, adotanteID int64) (int, error)

	// CriarPedido grava o pedido. O animal não muda: segue disponível no catálogo.
	// O mesmo adotante já tem pedido em análise para o animal (RN07): ErrConflito.
	CriarPedido(ctx context.Context, p *domain.PedidoAdocao) error
	BuscarPedido(ctx context.Context, id int64) (domain.PedidoAdocao, error)
	ListarPedidos(ctx context.Context, f FiltroPedidos) ([]domain.PedidoAdocao, error)
	// AprovarPedido (RN08): pedido → aprovado, cria a adoção, o desfecho "adocao" da entrada,
	// muda o animal de disponível para adotado e recusa os outros pedidos em análise
	// do mesmo animal, com MotivoAnimalAdotado. Tudo ou nada.
	AprovarPedido(ctx context.Context, a *domain.Adocao) error
	// RecusarPedido: pedido → recusado. O animal não muda.
	RecusarPedido(ctx context.Context, pedidoID int64, motivo string) error

	BuscarAdocao(ctx context.Context, id int64) (domain.Adocao, error)
	// ListarAdocoes: adotanteID = 0 lista todas.
	ListarAdocoes(ctx context.Context, adotanteID int64) ([]domain.Adocao, error)
	// RegistrarDevolucao (RN09): grava a devolução, a nova entrada (origem devolução)
	// e muda o animal de adotado para "para". Adoção já devolvida: ErrConflito.
	RegistrarDevolucao(ctx context.Context, d *domain.Devolucao, e *domain.Entrada, para domain.StatusAnimal) error
}

// IndicadoresRepository calcula os indicadores direto no banco (uma consulta SQL para cada).
type IndicadoresRepository interface {
	Calcular(ctx context.Context) (domain.Indicadores, error)
}

// MotivoAnimalAdotado é o motivo gravado nos pedidos recusados porque outro pedido
// do mesmo animal foi aprovado.
const MotivoAnimalAdotado = "o animal foi adotado por outra pessoa"

var (
	erroPedidoDecidido     = domain.ErrConflito{Mensagem: "este pedido já foi aprovado ou recusado"}
	erroPedidoEmAnalise    = domain.ErrConflito{Mensagem: "você já tem um pedido em análise para este animal"}
	erroAdocaoDevolvida    = domain.ErrConflito{Mensagem: "esta adoção já tem devolução registrada"}
	erroCPFEmUso           = domain.ErrConflito{Mensagem: "CPF já cadastrado em outra conta"}
	erroEntradaComDesfecho = domain.ErrConflito{Mensagem: "a entrada do animal já tem desfecho"}
)
