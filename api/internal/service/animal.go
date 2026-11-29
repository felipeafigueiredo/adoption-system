package service

import (
	"context"
	"regexp"
	"strings"
	"time"

	"adocao/internal/domain"
	"adocao/internal/repository"
)

// AnimalService tem as regras de animais, entradas, desfechos e procedimentos.
type AnimalService struct {
	repo           repository.AnimalRepository
	enderecoAbrigo string           // RN02: entradas com este endereço são recusadas
	agora          func() time.Time // trocável nos testes
}

func NovoAnimalService(repo repository.AnimalRepository, enderecoAbrigo string) *AnimalService {
	return &AnimalService{repo: repo, enderecoAbrigo: enderecoAbrigo, agora: time.Now}
}

// EntradaComPermanencia é a entrada mais os dias de permanência calculados.
type EntradaComPermanencia struct {
	domain.Entrada
	PermanenciaDias int `json:"permanencia_dias"`
}

// ---------- Animais ----------

// Cadastrar cria o animal junto com a primeira entrada, numa única operação.
func (s *AnimalService) Cadastrar(ctx context.Context, a domain.Animal, e domain.Entrada) (domain.Animal, domain.Entrada, error) {
	a = completarPadroes(a)
	if err := validarAnimal(a, s.agora()); err != nil {
		return a, e, err
	}
	e, err := s.prepararEntrada(e)
	if err != nil {
		return a, e, err
	}
	a.Status = domain.StatusInicial(e.CondicaoSaude)

	if err := s.repo.CriarComEntrada(ctx, &a, &e); err != nil {
		return a, e, err
	}
	return a, e, nil
}

// Listar: quem não é da equipe do abrigo só vê o catálogo (animais disponíveis).
func (s *AnimalService) Listar(ctx context.Context, f repository.FiltroAnimais, ehEquipe bool) ([]domain.Animal, error) {
	if !ehEquipe {
		f.Status = domain.StatusDisponivel
	}
	if f.Status != "" && !f.Status.Valido() {
		return nil, domain.ErrValidacao{Mensagem: "status inválido"}
	}
	if f.Especie != "" && !f.Especie.Valido() {
		return nil, domain.ErrValidacao{Mensagem: "espécie inválida"}
	}
	return s.repo.Listar(ctx, f)
}

// Buscar: para quem não é da equipe, animal que não está disponível "não existe" (404).
func (s *AnimalService) Buscar(ctx context.Context, id int64, ehEquipe bool) (domain.Animal, error) {
	a, err := s.repo.BuscarPorID(ctx, id)
	if err != nil {
		return a, err
	}
	if !ehEquipe && a.Status != domain.StatusDisponivel {
		return domain.Animal{}, domain.ErrNaoEncontrado
	}
	return a, nil
}

// AlteracaoAnimal: só os campos não nulos são alterados (PATCH).
type AlteracaoAnimal struct {
	Nome               *string
	Especie            *domain.Especie
	Filhote            *bool
	Sexo               *domain.Sexo
	Castracao          *domain.Castracao
	RacaPrincipal      *string
	CorPrincipal       *string
	CorSecundaria      *string
	DataNascimento     *domain.Data
	NascimentoEstimado *bool
	FotoURL            *string
}

func (s *AnimalService) Atualizar(ctx context.Context, id int64, alt AlteracaoAnimal) (domain.Animal, error) {
	a, err := s.repo.BuscarPorID(ctx, id)
	if err != nil {
		return a, err
	}
	aplicar(&a.Nome, alt.Nome)
	aplicar(&a.Especie, alt.Especie)
	aplicar(&a.Filhote, alt.Filhote)
	aplicar(&a.Sexo, alt.Sexo)
	aplicar(&a.Castracao, alt.Castracao)
	aplicar(&a.RacaPrincipal, alt.RacaPrincipal)
	aplicar(&a.CorPrincipal, alt.CorPrincipal)
	aplicar(&a.CorSecundaria, alt.CorSecundaria)
	aplicar(&a.DataNascimento, alt.DataNascimento)
	aplicar(&a.NascimentoEstimado, alt.NascimentoEstimado)
	aplicar(&a.FotoURL, alt.FotoURL)

	if err := validarAnimal(a, s.agora()); err != nil {
		return a, err
	}
	return a, s.repo.Atualizar(ctx, a)
}

// MudarStatusManual: a equipe só alterna entre "disponível" e "em tratamento".
// Reservado, adotado e fora do abrigo só acontecem pelos fluxos próprios
// (pedido de adoção, aprovação, desfecho), para nunca ficarem incoerentes.
func (s *AnimalService) MudarStatusManual(ctx context.Context, id int64, novo domain.StatusAnimal) (domain.Animal, error) {
	if novo != domain.StatusDisponivel && novo != domain.StatusEmTratamento {
		return domain.Animal{}, domain.ErrValidacao{
			Mensagem: "manualmente, o status só pode ser 'disponivel' ou 'em_tratamento'",
		}
	}
	a, err := s.repo.BuscarPorID(ctx, id)
	if err != nil {
		return a, err
	}
	// A máquina de estados permite fora_do_abrigo → disponivel, mas só via REENTRADA.
	// Aqui, só se mexe em animal que está no abrigo e sem pedido em aberto.
	if a.Status != domain.StatusDisponivel && a.Status != domain.StatusEmTratamento {
		return a, domain.ErrConflito{
			Mensagem: "o status só muda à mão para animais disponíveis ou em tratamento; animal fora do abrigo precisa de uma reentrada",
		}
	}
	novo, err = a.Status.IrPara(novo) // a máquina de estados decide
	if err != nil {
		return a, err
	}
	if err := s.repo.MudarStatus(ctx, id, a.Status, novo); err != nil {
		return a, err
	}
	a.Status = novo
	return a, nil
}

// ---------- Entradas e desfechos ----------

// RegistrarReentrada: o animal volta ao abrigo depois de ter saído (RN10: só uma entrada aberta).
func (s *AnimalService) RegistrarReentrada(ctx context.Context, animalID int64, e domain.Entrada) (domain.Entrada, error) {
	a, err := s.repo.BuscarPorID(ctx, animalID)
	if err != nil {
		return e, err
	}
	switch a.Status {
	case domain.StatusAdotado:
		return e, domain.ErrConflito{Mensagem: "animal adotado: registre uma devolução da adoção"}
	case domain.StatusForaDoAbrigo:
		// ok, segue
	default:
		return e, domain.ErrConflito{Mensagem: "o animal já está no abrigo (há uma entrada aberta)"}
	}

	e, err = s.prepararEntrada(e)
	if err != nil {
		return e, err
	}
	e.AnimalID = animalID
	novo, err := a.Status.IrPara(domain.StatusInicial(e.CondicaoSaude))
	if err != nil {
		return e, err
	}
	return e, s.repo.RegistrarEntrada(ctx, &e, a.Status, novo)
}

func (s *AnimalService) ListarEntradas(ctx context.Context, animalID int64) ([]EntradaComPermanencia, error) {
	if _, err := s.repo.BuscarPorID(ctx, animalID); err != nil {
		return nil, err
	}
	entradas, err := s.repo.ListarEntradas(ctx, animalID)
	if err != nil {
		return nil, err
	}
	agora := s.agora()
	lista := make([]EntradaComPermanencia, len(entradas))
	for i, e := range entradas {
		lista[i] = EntradaComPermanencia{Entrada: e, PermanenciaDias: e.PermanenciaDias(agora)}
	}
	return lista, nil
}

// RegistrarDesfecho encerra uma entrada por transferência, óbito ou devolução ao tutor.
// O desfecho "adocao" só nasce da aprovação de um pedido (semana 3).
func (s *AnimalService) RegistrarDesfecho(ctx context.Context, entradaID int64, tipo domain.TipoDesfecho, data time.Time) (domain.Desfecho, error) {
	d := domain.Desfecho{EntradaID: entradaID, Tipo: tipo, Data: data}
	if !tipo.Valido() {
		return d, domain.ErrValidacao{Mensagem: "tipo de desfecho inválido"}
	}
	if tipo == domain.DesfechoAdocao {
		return d, domain.ErrRegra{Mensagem: "adoção é registrada pela aprovação de um pedido, não por aqui"}
	}

	e, err := s.repo.BuscarEntrada(ctx, entradaID)
	if err != nil {
		return d, err
	}
	if !e.Aberta() {
		return d, domain.ErrConflito{Mensagem: "esta entrada já tem desfecho"}
	}
	if d.Data.IsZero() {
		d.Data = s.agora()
	}
	if d.Data.Before(e.DataHora) {
		return d, domain.ErrValidacao{Mensagem: "a data do desfecho não pode ser anterior à entrada"}
	}
	if d.Data.After(s.agora().Add(5 * time.Minute)) {
		return d, domain.ErrValidacao{Mensagem: "a data do desfecho não pode estar no futuro"}
	}

	a, err := s.repo.BuscarPorID(ctx, e.AnimalID)
	if err != nil {
		return d, err
	}
	novo, err := a.Status.IrPara(domain.StatusForaDoAbrigo) // reservado → fora: proibido (409)
	if err != nil {
		return d, err
	}
	return d, s.repo.RegistrarDesfecho(ctx, &d, a.ID, a.Status, novo)
}

// ---------- Procedimentos ----------

func (s *AnimalService) ListarProcedimentos(ctx context.Context, animalID int64) ([]domain.Procedimento, error) {
	if _, err := s.repo.BuscarPorID(ctx, animalID); err != nil {
		return nil, err
	}
	return s.repo.ListarProcedimentos(ctx, animalID)
}

// RegistrarProcedimento grava vacina, castração ou tratamento. Castração marca o animal como castrado (RN12).
func (s *AnimalService) RegistrarProcedimento(ctx context.Context, p domain.Procedimento) (domain.Procedimento, error) {
	if !p.Tipo.Valido() {
		return p, domain.ErrValidacao{Mensagem: "tipo de procedimento inválido: use vacina, castracao ou tratamento"}
	}
	if !p.Data.Informada() {
		return p, domain.ErrValidacao{Mensagem: "a data do procedimento é obrigatória"}
	}
	if p.Data.After(s.agora()) {
		return p, domain.ErrValidacao{Mensagem: "a data do procedimento não pode estar no futuro"}
	}
	if _, err := s.repo.BuscarPorID(ctx, p.AnimalID); err != nil {
		return p, err
	}
	p.Descricao = strings.TrimSpace(p.Descricao)
	return p, s.repo.RegistrarProcedimento(ctx, &p, p.Tipo == domain.ProcedimentoCastracao)
}

// ---------- Validações ----------

var soDigitos = regexp.MustCompile(`\D`)

// prepararEntrada valida e normaliza uma entrada (RN01, RN02, RN03).
func (s *AnimalService) prepararEntrada(e domain.Entrada) (domain.Entrada, error) {
	if e.CondicaoSaude == "" {
		return e, domain.ErrValidacao{Mensagem: "a condição de saúde é obrigatória"} // RN01
	}
	if !e.CondicaoSaude.Valido() {
		return e, domain.ErrValidacao{Mensagem: "condição de saúde inválida"}
	}
	if !e.Origem.Valido() {
		return e, domain.ErrValidacao{Mensagem: "origem inválida"}
	}
	if e.Origem == domain.OrigemDevolucao {
		return e, domain.ErrRegra{Mensagem: "entradas por devolução são criadas ao registrar a devolução da adoção"}
	}

	if e.DataHora.IsZero() {
		e.DataHora = s.agora()
	}
	if e.DataHora.After(s.agora().Add(5 * time.Minute)) {
		return e, domain.ErrValidacao{Mensagem: "a data da entrada não pode estar no futuro"}
	}

	// RN03: CEP separado, só com os 8 dígitos ("59000-000" vira "59000000").
	if e.Endereco.CEP != "" {
		e.Endereco.CEP = soDigitos.ReplaceAllString(e.Endereco.CEP, "")
		if len(e.Endereco.CEP) != 8 {
			return e, domain.ErrValidacao{Mensagem: "o CEP deve ter 8 dígitos"}
		}
	}
	e.Endereco.UF = strings.ToUpper(strings.TrimSpace(e.Endereco.UF))
	if e.Endereco.UF != "" && len(e.Endereco.UF) != 2 {
		return e, domain.ErrValidacao{Mensagem: "a UF deve ter 2 letras"}
	}

	// RN02: o endereço do próprio abrigo não pode ser o local onde o animal foi encontrado.
	if s.ehEnderecoDoAbrigo(e.Endereco) {
		return e, domain.ErrRegra{Mensagem: "o endereço informado é o do próprio abrigo; informe onde o animal foi encontrado"}
	}
	return e, nil
}

// ehEnderecoDoAbrigo compara "logradouro + número" com o endereço do abrigo, ignorando
// maiúsculas, espaços e pontuação. "RUA do  Abrigo , 100" e "Rua do Abrigo 100" batem.
func (s *AnimalService) ehEnderecoDoAbrigo(end domain.Endereco) bool {
	if s.enderecoAbrigo == "" || strings.TrimSpace(end.Logradouro) == "" {
		return false
	}
	informado := normalizarTexto(end.Logradouro + " " + end.Numero)
	return informado == normalizarTexto(s.enderecoAbrigo)
}

var naoAlfanumerico = regexp.MustCompile(`[^\p{L}\p{N}]+`)

// normalizarTexto: minúsculas, pontuação vira espaço, espaços repetidos viram um só.
func normalizarTexto(t string) string {
	t = naoAlfanumerico.ReplaceAllString(strings.ToLower(t), " ")
	return strings.Join(strings.Fields(t), " ")
}

func completarPadroes(a domain.Animal) domain.Animal {
	if a.Sexo == "" {
		a.Sexo = domain.SexoDesconhecido
	}
	if a.Castracao == "" {
		a.Castracao = domain.CastracaoDesconhecida // RN04: sem informação = desconhecido
	}
	a.Nome = strings.TrimSpace(a.Nome)
	return a
}

func validarAnimal(a domain.Animal, agora time.Time) error {
	switch {
	case !a.Especie.Valido():
		return domain.ErrValidacao{Mensagem: "espécie inválida: use cao ou gato"}
	case !a.Sexo.Valido():
		return domain.ErrValidacao{Mensagem: "sexo inválido"}
	case !a.Castracao.Valido():
		return domain.ErrValidacao{Mensagem: "castração inválida: use sim, nao ou desconhecido"}
	case a.DataNascimento.After(agora):
		return domain.ErrValidacao{Mensagem: "a data de nascimento não pode estar no futuro"}
	case a.FotoURL != "" && !strings.HasPrefix(a.FotoURL, "http://") && !strings.HasPrefix(a.FotoURL, "https://"):
		return domain.ErrValidacao{Mensagem: "a foto deve ser um link http:// ou https://"}
	}
	return nil
}

// aplicar copia o valor novo só se ele foi enviado (ponteiro não nulo).
func aplicar[T any](destino *T, novo *T) {
	if novo != nil {
		*destino = *novo
	}
}
