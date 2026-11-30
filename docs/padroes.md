# Princípios e padrões de projeto

> "Padrão é meio, não meta." Cada padrão abaixo existe porque resolve um problema real deste sistema.
> Para cada um: **problema, solução, código e consequências** (os quatro elementos de um padrão).

| Padrão | Categoria | Onde | Princípio que aplica |
|---|---|---|---|
| [Strategy](#strategy-triagem-do-adotante) | Comportamental | `api/internal/triagem` | Aberto/Fechado, composição |
| [State](#state-status-do-animal) | Comportamental | `api/internal/domain/status.go` | Responsabilidade única |
| [Observer](#observer-eventos-da-adoção) | Comportamental | `api/internal/events` | Aberto/Fechado, baixo acoplamento |
| [Façade](#façade-adocaoservice) | Estrutural | `api/internal/service/adocao.go` | Responsabilidade única, programar para interfaces |
| [Repository + injeção de dependência](#repository--injeção-de-dependência) | Arquitetural | `api/internal/repository`, `cmd/api/main.go` | Inversão de dependência, Liskov |
| [Chain of Responsibility](#chain-of-responsibility-middlewares) | Comportamental | `api/internal/middleware` (do Gin) | Responsabilidade única |

---

## Strategy: triagem do adotante

**Problema.** Para aprovar uma adoção, o abrigo confere várias regras sobre o adotante e o animal. As regras mudam com a política do abrigo. Escritas como um `if` grande dentro da aprovação, cada mudança mexeria no fluxo inteiro.

**Antes (o que não foi feito):**

```go
func aprovar(ad Adotante, an Animal, devolucoes int) []string {
    var motivos []string
    if ad.StatusTriagem != "aprovado" { motivos = append(motivos, "triagem não aprovada") }
    if ad.Telefone == "" || ad.Cidade == "" { motivos = append(motivos, "cadastro incompleto") }
    if ad.TipoMoradia == "apartamento" && an.Especie == "cao" && !an.Filhote { motivos = append(motivos, "cão adulto em apartamento") }
    if devolucoes >= 2 { motivos = append(motivos, "muitas devoluções") }
    // regra nova = mais um if aqui
    return motivos
}
```

**Depois (Strategy):** cada regra é um tipo com o mesmo método; o avaliador só percorre a lista.

```go
type Regra interface {
    Avaliar(c Caso) error // nil = passou
}

type MoradiaCompativel struct{}

func (MoradiaCompativel) Avaliar(c Caso) error {
    if c.Adotante.TipoMoradia == domain.MoradiaApartamento &&
        c.Animal.Especie == domain.EspecieCao && !c.Animal.Filhote {
        return fmt.Errorf("cão adulto não é indicado para apartamento")
    }
    return nil
}

func Padrao() *Avaliador {
    return NovoAvaliador(TriagemAprovada{}, CadastroCompleto{}, MoradiaCompativel{}, LimiteDevolucoes{Maximo: 2})
}
```

Como no slide do xadrez: a `Peca` tinha uma lista de `MovimentoStrategy`, e a Rainha era a soma dos movimentos da Torre e do Bispo. Aqui, a política do abrigo é a lista de regras.

**Consequências.**
- ✅ Regra nova = tipo novo + uma linha em `Padrao()`. O teste `TestAvaliador_AceitaRegraNovaSemMudarCodigo` prova isso com uma regra criada dentro do próprio teste.
- ✅ Cada regra tem seu teste isolado (`TestRegras`, 10 casos).
- ✅ O avaliador roda todas e devolve todos os motivos (`GET /pedidos/:id/triagem`).
- ⚠️ Mais tipos pequenos para quem lê o código pela primeira vez.

---

## State: status do animal

**Problema.** O animal passa por disponível, em tratamento, reservado, adotado e fora do abrigo. Nem toda transição faz sentido: um animal em tratamento não pode ser adotado, e um adotado não pode ser reservado. Espalhar `if status == ...` pelos services deixaria regras repetidas e fáceis de esquecer.

**Solução.** Uma tabela de transições no domínio. É uma versão enxuta do padrão (uma tabela em vez de uma classe por estado), suficiente para cinco estados:

```go
var transicoes = map[StatusAnimal][]StatusAnimal{
    StatusDisponivel:   {StatusEmTratamento, StatusReservado, StatusAdotado, StatusForaDoAbrigo},
    StatusEmTratamento: {StatusDisponivel, StatusForaDoAbrigo},
    StatusReservado:    {StatusDisponivel, StatusAdotado},
    StatusAdotado:      {StatusDisponivel, StatusEmTratamento},
    StatusForaDoAbrigo: {StatusDisponivel, StatusEmTratamento},
}

novo, err := animal.Status.IrPara(domain.StatusAdotado) // proibido → ErrConflito → HTTP 409
```

**Consequências.**
- ✅ A regra "quem pode ir para onde" está em um lugar só e tem 20 casos de teste (feitos com TDD).
- ✅ Todos os fluxos (pedido, aprovação, recusa, desfecho, reentrada, devolução) passam por `IrPara`.
- ✅ Mudar a regra do pedido (o animal segue disponível até a aprovação) foi acrescentar `StatusAdotado` na linha de `StatusDisponivel`.
- ⚠️ A tabela diz o que é *possível*, não o que cada operação *deve* fazer. A troca manual de status precisou de uma regra própria (erro E11 do `estudo.md`).

---

## Observer: eventos da adoção

**Problema.** Quando uma adoção é aprovada, recusada ou devolvida, é preciso registrar auditoria e avisar o adotante. Se o service chamasse cada ação diretamente, ele conheceria todas, e um aviso novo exigiria mudar o service.

**Solução.** O service publica um evento; quem tem interesse se inscreve uma vez, no `main.go`.

```go
// main.go
eventos := events.NovoPublicador()
eventos.Registrar(events.LogAuditoria{Log: log.Default()})
eventos.Registrar(events.NotificadorAdotante{Log: log.Default()})

// AdocaoService.Aprovar, depois que a transação deu certo:
s.publicar(events.AdocaoAprovada, adocao.AnimalID, adocao.AdotanteID, "")
```

Saída no log da API:

```
[auditoria] adocao_aprovada animal=2 adotante=1 em=2026-11-29T18:00:23Z
[aviso ao adotante 1] Seu pedido foi aprovado! O animal 2 é seu.
```

**Consequências.**
- ✅ Assinante novo (ex.: e-mail) = tipo novo com `Receber` + uma linha no `main.go`. O service não muda.
- ✅ Publicar só depois do `COMMIT` garante que ninguém é avisado de algo que foi desfeito.
- ⚠️ Os assinantes rodam na hora (síncronos). Um assinante lento atrasaria a resposta; em produção seria uma fila.

---

## Façade: `AdocaoService`

**Problema.** Aprovar um pedido envolve 3 repositórios, a triagem, a máquina de estados, a entrada aberta, uma transação com 4 comandos e a publicação do evento. O handler não deveria conhecer nada disso.

**Solução.** O `AdocaoService` oferece poucas operações simples e esconde a coordenação:

```go
// O handler inteiro da aprovação:
a, err := h.adocao.Aprovar(c.Request.Context(), id)
```

```
handler ──▶ AdocaoService.Aprovar ──┬──▶ triagem.Avaliador   (Strategy)
                                    ├──▶ Status.IrPara       (State)
                                    ├──▶ AdocaoRepository    (transação)
                                    └──▶ Publicador          (Observer)
```

**Consequências.**
- ✅ Handler, testes e front usam a mesma porta: `Solicitar`, `Aprovar`, `Recusar`, `Devolver`.
- ⚠️ Uma fachada pode crescer até virar um "objeto deus". Por isso o cadastro de adotante ficou num service separado (`AdotanteService`) e as regras de triagem ficaram fora (Strategy).

---

## Repository + injeção de dependência

**Problema.** As regras de negócio precisam ser testadas sem banco, em milissegundos.

**Solução.** Os services dependem de interfaces. Quem escolhe a implementação é quem monta o sistema:

```go
// service/adocao.go: depende do "o quê"
type AdocaoService struct {
    adocoes repository.AdocaoRepository
    animais repository.AnimalRepository
    ...
}

// cmd/api/main.go (produção): Postgres
service.NovoAdocaoService(repository.NovoAdocaoPostgres(db), repository.NovoAnimalPostgres(db), triagem.Padrao(), eventos)

// service/adocao_test.go (testes): memória
service.NovoAdocaoService(repository.NovoAdocaoMemoria(animais), animais, triagem.Padrao(), pub)
```

**Consequências.**
- ✅ Inversão de dependência: o `main.go` é o único lugar que conhece as classes concretas.
- ✅ Liskov: o repositório em memória substitui o Postgres e os mesmos testes passam.
- ⚠️ O repositório em memória não tem transações nem restrições do banco. Por isso existem também os testes de integração com Postgres real.

---

## Chain of Responsibility: middlewares

**Problema.** Toda rota protegida precisa conferir token, conta ativa e papel antes de rodar.

**Solução.** O Gin já encadeia funções. Cada elo deixa seguir (`c.Next()`) ou barra (`c.Abort...`):

```go
equipe := api.Group("", autenticado, soEquipe)   // Autenticar → RequerPapel → handler
equipe.POST("/pedidos/:id/aprovar", adocaoH.Aprovar)
```

Não criamos nada para isso; o padrão vem pronto no framework. Vale citar porque explica por que a ordem importa: `RequerPapel` só funciona depois de `Autenticar`.

---

## Padrões vistos em aula que não usamos

| Padrão | Por que não |
|---|---|
| Factory Method / Abstract Factory | Criar objetos aqui é simples (`domain.Animal{...}`); uma fábrica só acrescentaria uma camada |
| Decorator | Não há comportamento para acrescentar em camadas a um mesmo objeto |
| Command / Memento | Não existe "desfazer" no domínio; correções viram registros novos (ex.: devolução) |
| Adapter | Só faria sentido com a importação da base de Austin, que saiu do escopo |
| Singleton | O que é único (conexão com o banco, publicador) é criado uma vez no `main.go` e injetado; não precisa de estado global |

## Princípios SOLID no código

| Princípio | Exemplo concreto |
|---|---|
| **S** Responsabilidade única | `handler` só traduz HTTP; `service` só regra; `repository` só SQL. Cada regra de triagem é um tipo |
| **O** Aberto/Fechado | Regra de triagem nova ou assinante de evento novo entram sem editar o avaliador ou o service |
| **L** Substituição de Liskov | `AnimalMemoria` e `AnimalPostgres` cumprem o mesmo contrato, inclusive o compare-and-set |
| **I** Segregação de interface | `triagem.Regra`, `events.Assinante` e `middleware.VerificadorUsuario` têm um método cada |
| **D** Inversão de dependência | Services recebem interfaces no construtor; o `main.go` decide as implementações |
