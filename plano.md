# Plano do Projeto: Adote Pet, sistema de adoção de pets

Projeto de avaliação da disciplina de Engenharia de Software.

> **Premissa do projeto.** O sistema é um trabalho de graduação que será demonstrado em sala. Ele precisa atender a todos os pontos da especificação e aos critérios do professor, ser funcional e simples. Não é um sistema de produção, então evitamos complexidade que não rende nota. A exceção é a segurança: ela faz o básico, mas bem feito.

Este plano cobre o projeto do zero até os testes. Ele se baseia no material em `docs-especificacao/` (pasta que fica só no computador, fora do repositório):

| Material | O que usamos dele |
|---|---|
| `requisitos-sistema-adocao.md` | Modelo de dados, regras de negócio, qualidade de dados e indicadores |
| `slides-devops.pdf` | Docker (multi-stage, volumes, portas, `.dockerignore`), API REST, códigos HTTP, CI, TBD e feature flags |
| `slides-principios-padroes-de-projetos.pdf` | Princípios de projeto, SOLID, padrões GoF e o alerta "padrão é meio, não meta" |
| `slides-testes.pdf` | Pirâmide de testes, unidade/integração/E2E, AAA, FIRST, mocks, TDD, cobertura |
| `tutorial-rest-auth/web-service-gin` | Base da API: Go + Gin, login com JWT (HS256), `authMiddleware` e `adminMiddleware` |

---

## 0. Mapa de avaliação

| Critério | Peso | Onde no plano | Entrega que comprova |
|---|---|---|---|
| Conteinerizado | 10% | Etapa 7 | `Dockerfile` da API e do front (multi-stage), `docker-compose.yml` com Postgres em volume; `docker compose up` sobe tudo |
| API com os principais requisitos | 20% | Etapas 2, 3 e 5 | Endpoints REST de animais, entradas, desfechos, saúde, adotantes, pedidos, adoções, devoluções e indicadores |
| Autenticação e Autorização | 20% | Etapa 6 | JWT, senhas com bcrypt, três papéis, middleware por papel, regra de dono, testes de segurança |
| CI e Testes | 20% | Etapas 8 e 9 | GitHub Actions com lint, testes de unidade, integração e E2E, cobertura ≥ 60% |
| Front-End e Demonstração | 20% | Etapas 10 e 12 | SPA React com as telas de cada papel; roteiro de demonstração |
| Princípios e padrões de projeto | 10% | Etapa 4 | Cinco padrões, cada um ligado a um problema real e a um princípio SOLID |

---

## 1. Concepção e escopo

### 1.1 Problema

O abrigo hoje só registra **entradas** de animais (base de Austin: 19.341 entradas, de 04/05/2025 a 08/11/2026). Não há registro de adoções, devoluções, desfechos ou adotantes. Também há problemas de qualidade de dados: condição de saúde preenchida em só 16,1% das entradas, datas de nascimento estimadas sem indicação, castração com dois estados quando deveria ter três, e endereço do próprio abrigo usado como local onde o animal foi encontrado.

### 1.2 Objetivo

Um sistema web que acompanhe o animal da entrada até o desfecho, com foco em adoção e devolução. A **taxa de devolução** é o principal indicador de sucesso de uma adoção.

### 1.3 Atores

| Ator | Papel no sistema | O que faz |
|---|---|---|
| Administrador | `admin` | Cria contas de funcionário, vê os indicadores, faz tudo o que o funcionário faz |
| Funcionário do abrigo | `funcionario` | Registra animais e entradas, faz triagem, registra saúde, aprova adoções, registra devoluções e desfechos |
| Adotante | `adotante` | Cria conta, preenche cadastro, navega no catálogo, pede adoção, acompanha os próprios pedidos |
| Visitante | sem login | Vê o catálogo de animais disponíveis |

### 1.4 Escopo

**Dentro do escopo** (tudo o que a especificação pede)
- Cadastro de animal e de entradas (relação 1:N, com reentrada)
- Condição de saúde obrigatória na entrada
- Status do animal: disponível, em tratamento, reservado, adotado (e fora do abrigo, para quem saiu sem ser adotado)
- Adotantes: cadastro, triagem e histórico de adoções e devoluções
- Pedido de adoção, aprovação ou recusa
- Devolução ligada à adoção original e ao adotante, com motivo
- Desfecho de cada entrada (adoção, devolução ao tutor, transferência, óbito) com data
- Tempo de permanência calculado
- Saúde e procedimentos: vacinas, castração no abrigo, tratamentos
- Fotos do animal (por URL)
- Indicadores: taxa de adoção, tempo até a adoção, taxa de devolução, taxa de reentrada

**Fora do escopo**
- Importação da base de Austin (o documento de requisitos lista como reaproveitável, não como obrigatória). Um seed pequeno alimenta a demo.
- Upload de arquivos de imagem, pagamento, e-mail real, app mobile, vários abrigos

### 1.5 Histórias de usuário

| ID | História | Critério de aceitação |
|---|---|---|
| HU01 | Como funcionário, quero registrar a entrada de um animal | Animal novo ou existente; origem de lista fixa; saúde obrigatória; CEP separado; endereço do abrigo rejeitado |
| HU02 | Como funcionário, quero registrar a reentrada de um animal | Entrada nova ligada ao mesmo animal |
| HU03 | Como visitante, quero ver os animais disponíveis com fotos | Lista com filtro por espécie; só status `disponivel` |
| HU04 | Como adotante, quero criar minha conta e preencher meu cadastro | Conta com papel `adotante`; senha com mínimo de 8 caracteres |
| HU05 | Como adotante, quero pedir a adoção de um animal | Pedido fica `em_analise`; o animal segue `disponivel` no catálogo até a aprovação |
| HU06 | Como funcionário, quero aprovar ou recusar um pedido | Triagem do adotante; aprovação gera adoção e desfecho; recusa, com motivo opcional, não muda o animal |
| HU07 | Como funcionário, quero registrar uma devolução | Ligada à adoção e ao adotante; motivo obrigatório; gera nova entrada com origem "Devolução" |
| HU08 | Como funcionário, quero registrar vacinas, castração e tratamentos | Procedimento com data; castração no abrigo muda o estado para `sim` |
| HU09 | Como funcionário, quero registrar o desfecho de uma entrada | Tipo e data; tempo de permanência calculado |
| HU10 | Como admin, quero ver os indicadores | Taxa de adoção, tempo até a adoção, taxa de devolução, taxa de reentrada |
| HU11 | Como admin, quero criar contas de funcionário | Novo usuário com papel `funcionario` |
| HU12 | Como adotante, quero acompanhar meus pedidos e adoções | Só vê os próprios registros |

### 1.6 Requisitos não funcionais

- Sobe com um comando (`docker compose up`)
- Senhas nunca guardadas em texto puro
- Segredos (JWT, senha do banco, senha do admin) só por variável de ambiente
- Respostas da API em JSON com códigos HTTP corretos
- Cobertura de testes do backend ≥ 60%
- CI verde em todo push para `main`

---

## 2. Modelo de domínio e dados

### 2.1 Entidades

```
Usuario 1 ── 0..1 Adotante
Animal 1 ── N Entrada
Entrada 1 ── 0..1 Desfecho
Animal 1 ── N Procedimento
Adotante 1 ── N PedidoAdocao N ── 1 Animal
PedidoAdocao 1 ── 0..1 Adocao
Adocao 1 ── 0..1 Devolucao
Devolucao 1 ── 1 Entrada (a reentrada gerada)
```

### 2.2 Tabelas e campos

Os IDs são inteiros autoincrementados (`SERIAL`), mais simples de ler na demo.

**usuario**: id, email (único), senha_hash (bcrypt), papel (`admin`, `funcionario`, `adotante`), ativo (bool), criado_em.

**animal** (dados permanentes)
| Campo | Regra |
|---|---|
| nome | pode ser vazio |
| especie | `cao`, `gato` |
| filhote | bool (gera "cão", "filhote de cão", etc.) |
| sexo | `macho`, `femea`, `desconhecido` |
| castracao | `sim`, `nao`, `desconhecido` (três estados) |
| raca_principal | texto |
| cor_principal, cor_secundaria | texto; secundária opcional |
| data_nascimento | data |
| nascimento_estimado | bool, obrigatório |
| foto_url | texto, opcional |
| status | `disponivel`, `em_tratamento`, `reservado`, `adotado`, `fora_do_abrigo` (saiu por transferência, óbito ou devolução ao tutor) |

**entrada** (cada chegada ao abrigo)
| Campo | Regra |
|---|---|
| animal_id | FK animal |
| data_hora | obrigatório |
| origem | `rua_recolhimento`, `programa_comunitario`, `entrega_tutor`, `devolucao`, `outras` |
| condicao_saude | obrigatório: `saudavel`, `ferido`, `doente`, `gestante`, `outro` |
| logradouro, numero, bairro, cidade, uf | endereço estruturado |
| cep | separado, 8 dígitos |
| devolucao_id | FK, preenchido quando origem = `devolucao` |

**desfecho**: id, entrada_id (único), tipo (`adocao`, `devolucao_ao_tutor`, `transferencia`, `obito`), data (≥ data da entrada).
Tempo de permanência = `desfecho.data − entrada.data_hora`, calculado na consulta.

**adotante**: id, usuario_id, nome, cpf (único), telefone, cidade, tipo_moradia (`casa`, `apartamento`), tem_outros_pets (bool), status_triagem (`pendente`, `aprovado`, `reprovado`).

**pedido_adocao**: id, adotante_id, animal_id, status (`em_analise`, `aprovado`, `recusado`), criado_em, motivo_recusa.

**adocao**: id, pedido_id, animal_id, adotante_id, entrada_id, data.

**devolucao**: id, adocao_id, adotante_id, data, motivo (`comportamento`, `saude`, `incompatibilidade`, `mudanca`, `outro`), detalhe.

**procedimento**: id, animal_id, tipo (`vacina`, `castracao`, `tratamento`), descricao, data.

### 2.3 Regras de negócio

| ID | Regra |
|---|---|
| RN01 | Uma entrada exige condição de saúde. |
| RN02 | O endereço onde foi encontrado não pode ser o endereço do abrigo (configurado por variável de ambiente). |
| RN03 | CEP fica separado e tem 8 dígitos. |
| RN04 | Castração tem três estados. |
| RN05 | Só animais `disponivel` podem receber pedido de adoção. |
| RN06 | Só adotante com triagem `aprovado` pode ter pedido aprovado. |
| RN07 | Um animal pode ter vários pedidos `em_analise`, mas cada adotante só um por animal. Aprovar um recusa os outros. |
| RN08 | Aprovar um pedido cria a adoção, o desfecho `adocao` da entrada aberta, muda o animal para `adotado` e recusa os outros pedidos em análise do animal, numa única transação. |
| RN09 | Devolução exige adoção existente, motivo e condição de saúde do animal; gera nova entrada com origem `devolucao` e o animal volta a `disponivel` (ou `em_tratamento`, pela RN13). |
| RN10 | Um animal só tem uma entrada aberta (sem desfecho) por vez. |
| RN11 | Transições de status seguem a máquina de estados (seção 4). Transição inválida retorna 409. |
| RN12 | Castração feita no abrigo muda `animal.castracao` para `sim`. |
| RN13 | Animal que entra saudável fica `disponivel`; nas demais condições de saúde, `em_tratamento`. |
| RN14 | A mudança manual de status só alterna entre `disponivel` e `em_tratamento`. Os outros status só mudam pelos fluxos próprios (pedido, aprovação, desfecho, reentrada, devolução). |
| RN15 | O adotante não escolhe o resultado da própria triagem: todo cadastro novo ou alterado fica `pendente` até a equipe avaliar. |
| RN16 | Para aprovar um pedido, todas as regras da triagem precisam passar: triagem `aprovado`, telefone e cidade preenchidos, cão adulto não vai para apartamento, menos de 2 devoluções anteriores. |

### 2.4 Indicadores

| Indicador | Cálculo |
|---|---|
| Taxa de adoção | entradas com desfecho `adocao` ÷ entradas com desfecho |
| Tempo até a adoção | média de dias entre a entrada e o desfecho `adocao` |
| Taxa de devolução | devoluções ÷ adoções |
| Taxa de reentrada | reentradas (entradas que não foram a primeira do animal) ÷ total de entradas, por espécie |

Cada indicador é uma consulta SQL.

---

## 3. Arquitetura

### 3.1 Stack

| Camada | Tecnologia | Motivo |
|---|---|---|
| API | Go + Gin | Base do tutorial do professor |
| Autenticação | `golang-jwt/jwt/v5` + `golang.org/x/crypto/bcrypt` | Mesmo pacote JWT do tutorial |
| Banco | PostgreSQL 16 | Chaves estrangeiras, transações; roda em contêiner com volume |
| Acesso a dados | `database/sql` + driver `pgx`, SQL escrito à mão | Simples e fácil de explicar |
| Esquema do banco | `db/init.sql` + `db/seed.sql`, rodados pelo Postgres na primeira subida | Sem ferramenta de migração |
| Front-end | React + Vite, em JavaScript | SPA leve |
| Gráficos | Barras em CSS puro (sem biblioteca) | Quatro indicadores não justificam uma dependência a mais |
| Testes backend | `testing` + `testify` + `httptest` | |
| Testes E2E | Cypress com seletores `data-cy`, rodando na imagem oficial `cypress/included` | Mesma ferramenta dos slides; não precisa instalar nada além do Docker |
| Contêineres | Docker multi-stage + Docker Compose | Slides de DevOps |
| CI | GitHub Actions | |

### 3.2 Arquitetura em camadas

```
handler (HTTP, Gin)        → lê a requisição, valida formato, devolve JSON
   ↓
service (regra de negócio) → regras RN01..RN12, transações, eventos
   ↓
repository (interface)     → abstração do acesso a dados
   ↓
postgres (implementação)   → SQL
```

Cada camada depende da interface da camada de baixo. Isso deixa o `service` testável com repositórios falsos, como no exemplo `BookService` dos slides de testes.

### 3.3 Estrutura de pastas

```
adoption-system/
├── api/
│   ├── cmd/api/main.go          # monta as dependências e sobe o servidor
│   ├── internal/
│   │   ├── domain/              # entidades, enums, erros, máquina de estados
│   │   ├── service/             # regras de negócio
│   │   ├── repository/          # interfaces + implementação Postgres
│   │   ├── handler/             # rotas HTTP
│   │   ├── middleware/          # autenticação, papel, limite de login
│   │   ├── auth/                # JWT e hash de senha
│   │   ├── events/              # Observer
│   │   ├── triagem/             # Strategy
│   │   └── config/              # variáveis de ambiente e feature flags
│   ├── Dockerfile
│   ├── .dockerignore
│   └── go.mod
├── db/
│   ├── init.sql
│   └── seed.sql
├── web/
│   ├── src/ (paginas/, componentes/, api.js, sessao.jsx, rotulos.jsx)
│   ├── cypress/e2e/
│   ├── cypress.config.cjs
│   ├── Dockerfile
│   ├── nginx.conf
│   └── package.json
├── docs/
│   ├── api.md
│   └── padroes.md
├── docker-compose.yml
├── .github/workflows/ci.yml
├── .env.example
├── plano.md
├── estudo.md
└── README.md
```

---

## 4. Princípios e padrões de projeto (10%)

O slide final diz "padrão é meio, não meta". Por isso usamos só padrões que resolvem um problema real do sistema.

### 4.1 Princípios aplicados

| Princípio (slides) | Onde aparece |
|---|---|
| Separe o que varia do que permanece igual | As regras de triagem variam (Strategy); o fluxo de aprovação não |
| Programe para interfaces | Services dependem de `AnimalRepository`, não da implementação Postgres |
| Prefira composição a herança | A triagem compõe várias regras; middlewares são compostos na rota |
| **S** Responsabilidade única | Handler só traduz HTTP; service só regra; repository só SQL |
| **O** Aberto/Fechado | Regra de triagem nova = tipo novo, sem editar o avaliador. Assinante novo de evento = sem editar o service |
| **L** Substituição de Liskov | O repositório em memória substitui o Postgres nos testes |
| **I** Segregação de interface | `triagem.Regra` e `events.Assinante` têm um único método |
| **D** Inversão de dependência | `main.go` cria as implementações concretas e injeta nos construtores |

### 4.2 Padrões aplicados

| Padrão | Categoria | Problema real no sistema | Solução |
|---|---|---|---|
| **Strategy** | Comportamental | A triagem do adotante tem regras que podem mudar (apartamento × cão adulto, outros pets, devolução anterior) | Interface `triagem.Regra { Avaliar(c Caso) error }`, em que `Caso` traz adotante, animal e número de devoluções anteriores. O `triagem.Avaliador` guarda uma lista de regras e roda todas, como `Peca` com sua lista de `MovimentoStrategy` |
| **State** | Comportamental | O status do animal tem transições permitidas e proibidas (não se adota um animal `em_tratamento`) | Um mapa de transições no `domain`: cada status sabe para quais pode ir. Evita `if status == ...` espalhados |
| **Observer** | Comportamental | Uma adoção ou devolução precisa registrar log de auditoria e avisar o adotante | `Publicador` com `Registrar(assinante)` e `Notificar(evento)`. Assinantes: `LogAuditoria` e `NotificadorAdotante` (só escreve no log). Mesmo desenho do `ObservadorTabuleiro` |
| **Façade** | Estrutural | Adotar envolve pedido, triagem, adoção, desfecho, status e eventos | `AdocaoService` expõe só `Solicitar`, `Aprovar`, `Recusar` e `Devolver`. O handler fala só com ele |
| **Repository + injeção de dependência** | Arquitetural | Testar regras sem banco | Interfaces de repositório e construtores que recebem as dependências |

A cadeia de middlewares do Gin (autenticação → papel → handler) é um exemplo de **Chain of Responsibility**. Não criamos nada para isso; vale citar na apresentação.

**Não usados, com motivo:** Factory Method e Abstract Factory (a criação de objetos é simples), Decorator (não há comportamento para acrescentar em camadas), Command e Memento (não há "desfazer" no domínio), Adapter (sem importação de base externa).

### 4.3 Entregável

`docs/padroes.md` com, para cada padrão: problema, solução, trecho de código e consequências (os quatro elementos de um padrão vistos em aula). Também um "antes e depois" da triagem: primeiro como um `if/else` grande, depois com Strategy, no estilo do slide da Rainha.

---

## 5. API REST (20%)

Base: `/api`. JSON em todas as respostas. Erros no formato `{"erro": "mensagem"}`.

### 5.1 Endpoints

| Método | Rota | Acesso | Descrição | Respostas |
|---|---|---|---|---|
| POST | `/auth/registrar` | público | Cria conta de adotante | 201, 400, 409 |
| POST | `/auth/login` | público | Devolve JWT | 200, 400, 401, 429 |
| GET | `/auth/eu` | autenticado | Dados do usuário logado | 200, 401 |
| GET | `/animais` | público | Lista com filtro `?status=` e `?especie=` | 200 |
| GET | `/animais/:id` | público | Detalhe | 200, 404 |
| POST | `/animais` | funcionário, admin | Cria animal com a primeira entrada | 201, 400, 422 |
| PATCH | `/animais/:id` | funcionário, admin | Alteração parcial dos dados | 200, 400, 404 |
| PATCH | `/animais/:id/status` | funcionário, admin | Muda status pela máquina de estados | 200, 404, 409 |
| GET | `/animais/:id/entradas` | funcionário, admin | Histórico de entradas com desfecho e permanência | 200, 404 |
| POST | `/animais/:id/entradas` | funcionário, admin | Registra reentrada | 201, 400, 404, 409, 422 |
| POST | `/entradas/:id/desfecho` | funcionário, admin | Registra desfecho | 201, 400, 404, 409 |
| GET | `/animais/:id/procedimentos` | funcionário, admin | Vacinas, castração, tratamentos | 200 |
| POST | `/animais/:id/procedimentos` | funcionário, admin | Registra procedimento | 201, 400 |
| GET | `/adotantes` | funcionário, admin | Lista adotantes | 200 |
| GET | `/adotantes/eu` | adotante | Vê o próprio cadastro | 200, 404 |
| PUT | `/adotantes/eu` | adotante | Preenche ou atualiza o próprio cadastro (a triagem volta a `pendente`) | 200, 400, 409 |
| PATCH | `/adotantes/:id/triagem` | funcionário, admin | Aprova ou reprova a triagem | 200, 404 |
| POST | `/pedidos` | adotante | Pede adoção | 201, 400, 409, 422 |
| GET | `/pedidos` | adotante (os seus), funcionário, admin (todos) | Lista pedidos | 200 |
| GET | `/pedidos/:id/triagem` | funcionário, admin | Resultado das regras de triagem, com os motivos | 200, 404 |
| POST | `/pedidos/:id/aprovar` | funcionário, admin | Aprova e gera a adoção | 200, 404, 409, 422 |
| POST | `/pedidos/:id/recusar` | funcionário, admin | Recusa, com motivo opcional | 200, 404, 409 |
| GET | `/adocoes` | adotante (as suas), funcionário, admin | Lista adoções | 200 |
| POST | `/adocoes/:id/devolucao` | funcionário, admin | Registra devolução e reentrada | 201, 400, 404, 409 |
| GET | `/indicadores` | admin | Os quatro indicadores | 200 |
| POST | `/usuarios` | admin | Cria funcionário | 201, 400, 409 |
| GET | `/health` | público | Checagem usada pelo CI | 200 |

### 5.2 Validação

- `400` para JSON malformado ou campo obrigatório ausente (o slide lembra: "campo obrigatório ausente também precisa de validação", o que o tutorial não faz).
- `422` para regra de negócio violada (endereço do abrigo, adotante não aprovado na triagem).
- `409` para conflito de estado (transição inválida, pedido já em análise).
- Validação de formato com as tags `binding` do Gin; validação de regra no service.

### 5.3 Documentação

`docs/api.md` com a tabela de endpoints e exemplos de `curl` para cada fluxo, no estilo "Verificação da API" dos slides.

---

## 6. Autenticação e autorização (20%)

Esta parte faz o básico de segurança bem feito. O tutorial é o ponto de partida; o plano corrige o que ele deixa de fora.

| Item | Tutorial | Este sistema |
|---|---|---|
| Usuários | Lista fixa em memória | Tabela `usuario` no banco |
| Senha | Texto puro, comparação com `==` | Hash bcrypt; comparação com `bcrypt.CompareHashAndPassword` |
| Token | JWT HS256 com `sub`, `role`, `exp` de 1 h | Mesmo, com `iat`; `sub` é o id do usuário |
| Segredo | `JWT_SECRET` ≥ 32 bytes, checado na inicialização | Mantido |
| Validação do token | Método fixo HS256, `exp` obrigatório | Mantido; também confere se o usuário ainda está ativo |
| Papéis | `user`, `admin` | `adotante`, `funcionario`, `admin` |
| Autorização | `adminMiddleware` | `RequerPapel(papeis ...)` genérico + regra de dono no service |

### 6.1 Fluxo

1. `POST /auth/login` com e-mail e senha.
2. A API busca o usuário, compara o hash e devolve `{"token": "..."}`.
3. O front guarda o token em `sessionStorage` e envia `Authorization: Bearer <token>` em cada requisição.
4. `AuthMiddleware` valida assinatura, algoritmo e expiração, confere se o usuário está ativo e põe `usuario_id` e `papel` no contexto.
5. `RequerPapel("funcionario", "admin")` barra com 403 quem não tem o papel.
6. Regra de dono: no service, um adotante só lê os próprios pedidos e adoções. A rota `GET /pedidos` filtra pelo usuário logado quando o papel é `adotante`. É a parte da autorização que um middleware sozinho não resolve.

### 6.2 Matriz de permissões

| Recurso | Visitante | Adotante | Funcionário | Admin |
|---|---|---|---|---|
| Catálogo de animais disponíveis | ler | ler | ler | ler |
| Animais (todos os status), entradas, saúde, desfechos | | | criar, ler, alterar | tudo |
| Próprio cadastro de adotante | | ler, alterar | | |
| Adotantes e triagem | | | ler, avaliar | tudo |
| Pedidos | | criar e ler os seus | ler, aprovar, recusar | tudo |
| Adoções | | ler as suas | ler | tudo |
| Devoluções | | | criar | tudo |
| Indicadores | | | | ler |
| Criar funcionário | | | | sim |

### 6.3 Cuidados básicos de segurança

- Senha mínima de 8 caracteres no cadastro.
- Mesma mensagem para e-mail inexistente e senha errada ("credenciais inválidas"), para não revelar quais e-mails existem.
- Limite simples de tentativas de login: 5 por minuto por IP, contado em memória, com resposta 429.
- CORS liberado só para a origem do front.
- A API cria o admin na primeira subida com a senha vinda da variável `ADMIN_PASSWORD`, nunca escrita no código. O `seed.sql` não cria admin.
- O nginx do front manda cabeçalhos de segurança (`X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Content-Security-Policy`) e esconde a versão (`server_tokens off`).
- O nginx sobrescreve `X-Forwarded-For` com o IP real da conexão, e a API só confia nesse cabeçalho quando ele vem do IP fixo do nginx (`TRUSTED_PROXIES`). Assim o limite de login não é burlado com um cabeçalho falso.
- O token fica no `sessionStorage`: some ao fechar a aba.
- `.env` no `.gitignore`; só o `.env.example` vai para o repositório.
- Consultas SQL sempre com parâmetros (`$1`, `$2`), nunca concatenando texto, para evitar SQL injection.
- O `senha_hash` nunca sai em nenhuma resposta da API.

### 6.4 Testes de segurança

Sem token → 401. Token expirado → 401. Token assinado com outro segredo → 401. Token com `alg: none` → 401. Usuário desativado com token válido → 401. Adotante em rota de funcionário → 403. Funcionário em rota de admin → 403. Adotante listando pedidos só vê os seus. Senha salva no banco é diferente da enviada. Login errado 6 vezes → 429. Resposta de login e de `/auth/eu` não contém `senha_hash`.

---

## 7. Conteinerização (10%)

### 7.1 Dockerfile da API

Segue o modelo dos slides: multi-stage, dependências antes do código para aproveitar o cache, imagem final `scratch` e usuário sem privilégio.

```dockerfile
FROM golang:1.25-bookworm AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /api ./cmd/api

FROM scratch
COPY --from=build /api /api
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/api"]
```

Dois ajustes em relação ao tutorial:
- A API escuta em `0.0.0.0:8080`. Com `localhost:8080`, como no tutorial, ela só aceitaria conexões de dentro do próprio contêiner.
- A imagem `scratch` não tem dados de fuso horário. A API grava datas em UTC e importa `time/tzdata` para embutir esses dados no executável.

### 7.2 Dockerfile do front

Estágio `node:24-alpine` para `npm ci && npm run build`; estágio final `nginx:1.28-alpine` servindo os arquivos estáticos e repassando `/api` para o serviço `api`. Front e API ficam na mesma origem (`localhost:3000`), então o navegador não precisa de CORS. Qualquer rota desconhecida devolve `index.html` (o React Router decide a tela).

### 7.3 docker-compose.yml

| Serviço | Imagem | Porta publicada | Observação |
|---|---|---|---|
| `db` | `postgres:16-alpine` | `127.0.0.1:5440:5432` (só para os testes de integração locais) | Volume `dados-pg`; `db/` montada em `/docker-entrypoint-initdb.d` para criar o banco de teste, as tabelas e o seed; `healthcheck` com `pg_isready` |
| `api` | build `./api` | `127.0.0.1:8080:8080` | `depends_on: db (healthy)` |
| `web` | build `./web` | `127.0.0.1:3000:80` | IP fixo `172.28.0.10` na rede do Compose (o proxy confiável da API) |
| `e2e` | `cypress/included:16.4.0` | nenhuma | Só sobe com `--profile e2e`; acessa o front em `http://web` |

O volume `dados-pg` faz os dados sobreviverem a `docker compose down`. Eles só somem com `docker compose down -v`, que também é o jeito de recriar o banco do zero quando o `init.sql` mudar.

### 7.4 Boas práticas dos slides

- Tags fixas em todas as imagens (`postgres:16-alpine`, não `latest`)
- Imagens oficiais
- Um processo por contêiner
- `.dockerignore` em `api/` e `web/`
- `ENTRYPOINT` para o executável
- Configuração por variáveis de ambiente (`.env`)
- Portas publicadas só em `127.0.0.1`

### 7.5 Critério de pronto

Em uma máquina só com Docker: `git clone`, `cp .env.example .env`, `docker compose up -d --build`, abrir `http://localhost:3000` e fazer login.

---

## 8. Testes (20%, junto com CI)

Segue a pirâmide de testes: muitos testes de unidade, menos de integração, poucos E2E.

### 8.1 Testes de unidade

Alvo: `domain`, `service`, `triagem`, `auth`.

- Padrão AAA (Arrange, Act, Assert).
- Princípios FIRST.
- Testes de tabela (*table-driven*, comuns em Go) quando a mesma função é testada com várias entradas.
- Repositórios falsos em memória no lugar do Postgres (mock manual, como o `MockBookService` dos slides).

| Unidade | Casos |
|---|---|
| Máquina de estados | Cada transição válida e cada transição inválida |
| Validação de entrada | Sem condição de saúde; CEP inválido; endereço do abrigo |
| Triagem (Strategy) | Cada regra isolada; avaliador com várias regras |
| AdocaoService | Pedido para animal indisponível; adotante não aprovado; segundo pedido em análise; aprovação muda status e cria desfecho; recusa volta a `disponivel`; devolução cria reentrada |
| Observer | Evento chega a todos os assinantes |
| Auth | Hash diferente da senha; senha certa e errada; token válido, expirado, com outro segredo, com `alg: none` |

### 8.2 Testes de integração

- Router completo (com middlewares) + services + Postgres real, com requisições feitas por `httptest`.
- O Postgres é o do `docker compose` localmente e um serviço do GitHub Actions no CI.
- Cada teste começa com as tabelas limpas (`TRUNCATE`), como o exemplo do ESM Forum nos slides, para manter os testes independentes.
- Casos: o caminho feliz e os erros principais de cada endpoint; o fluxo completo entrada → pedido → aprovação → devolução → reentrada; todos os testes de segurança da seção 6.4.

### 8.3 Testes de sistema (E2E)

Cypress contra o `docker compose` completo, com seletores `data-cy` como nos slides. Três cenários:

| Cenário | Passos |
|---|---|
| Fluxo de adoção | Funcionário cadastra animal → adotante se registra e preenche cadastro → funcionário aprova triagem → adotante pede adoção → funcionário aprova → animal aparece como adotado |
| Devolução | Funcionário registra devolução com motivo → animal volta a disponível com nova entrada |
| Autorização | Visitante vai para o login; adotante tenta abrir uma página de funcionário e é redirecionado; a API responde 401/403 mesmo pulando a tela |

Para evitar testes flaky: nada de espera fixa (`sleep`), usar as esperas automáticas do Cypress, criar os dados de cada teste pela API.

### 8.4 Cobertura

- Backend: cobertura de comandos ≥ 60% (o mínimo citado nos slides). O CI falha abaixo disso.
- Olhar o relatório HTML (`go tool cover -html`) para achar caminhos de `if` sem teste. Os slides mostram por quê: 100% de comandos pode esconder 50% de branches.

### 8.5 TDD

As regras centrais (máquina de estados, triagem e `AdocaoService`) são escritas com TDD: vermelho, verde, refatorar. O histórico de commits mostra o teste antes da implementação. Um exemplo passo a passo vai para o `estudo.md`.

---

## 9. Integração contínua (20%, junto com testes)

### 9.1 Fluxo de trabalho

- **Trunk-based development**: commits pequenos e frequentes direto em `main`.
- **Feature flag**: uma flag simples para mostrar o conceito, `FEATURE_INDICADORES`, lida das variáveis de ambiente. Desligada, a rota `/indicadores` e a tela do painel não aparecem.

### 9.2 Pipeline (`.github/workflows/ci.yml`)

Roda em todo push e pull request para `main`.

| Job | Passos | Falha se |
|---|---|---|
| `backend` | `gofmt -l`, `go vet`, `govulncheck`; Postgres como serviço; `go test ./... -coverprofile`; checagem de cobertura ≥ 60% | Lint, vulnerabilidade conhecida, teste ou cobertura |
| `frontend` | `npm ci`, `npm audit --omit=dev --audit-level=high`, `npm run build` | Vulnerabilidade alta ou build falha |
| `e2e` (depois dos dois) | `docker compose up -d --build`, espera `/api/health` pelo nginx, roda `docker compose --profile e2e run --rm e2e`, guarda vídeos e prints como artefatos | Algum cenário E2E falha |

Badge do CI no `README.md`.

---

## 10. Front-end (20%, junto com a demonstração)

### 10.1 Telas

| Tela | Rota | Papel | Conteúdo |
|---|---|---|---|
| Catálogo | `/` | todos | Cards com foto (ou um desenho da espécie quando não há foto), nome, espécie e idade (com "aprox." quando estimada); filtro por espécie. Clicar num animal abre um painel lateral com todos os detalhes e, no fim, o botão "Quero adotar" (para adotante) |
| Sobre nós | `/sobre` | todos | Parágrafo de apresentação do abrigo (texto fictício) |
| Contato | `/contato` | todos | Telefone, e-mail, endereço em Natal/RN e horário de visitas (dados fictícios) |
| Login e cadastro | `/login`, `/registrar` | visitante | |
| Minha área | `/minha-area` | adotante | Pedidos e adoções numa lista só, cadastro e status da triagem |
| Animais | `/abrigo/animais` | funcionário, admin | Lista com status; formulário de animal e entrada (origem em lista, saúde obrigatória, CEP separado, "data estimada"); detalhe com histórico de entradas, procedimentos e desfecho |
| Pedidos | `/abrigo/pedidos` | funcionário, admin | Resultado da triagem, aprovar ou recusar, adoções feitas e devolução com motivo |
| Adotantes | `/abrigo/adotantes` | funcionário, admin | Dados de contato e moradia, aprovar ou reprovar a triagem |
| Painel | `/admin` | admin | Quatro indicadores (cartões e barras de reentrada por espécie) e criação de funcionário |

### 10.2 Decisões

- Rotas protegidas por papel no front. O front só esconde; quem garante a permissão é a API.
- Um único arquivo `api.js` que põe o token em toda requisição e, em 401, limpa a sessão e volta para o login.
- Todos os elementos usados nos E2E têm `data-cy`.
- Visual simples e limpo, com rótulos nos campos de formulário.

---

## 11. Cronograma

Quatro semanas. Se o prazo for outro, a ordem continua a mesma.

| Semana | Etapa | Entregas | Critérios cobertos |
|---|---|---|---|
| 1 | Fundação e login | Repositório, `docker-compose` com Postgres, `init.sql`, API com `/health`, CI com lint e testes, usuários, bcrypt, JWT, middlewares, testes de segurança | Contêiner, Auth, CI |
| 2 | API principal | Animais, entradas, desfechos, procedimentos, máquina de estados (TDD), validações, testes de integração | API, Testes, Padrões |
| 3 | Adoção | Adotantes, triagem (Strategy), pedidos, adoção, devolução (Façade, Observer), indicadores, `docs/api.md` | API, Padrões, Testes |
| 4 | Front e fechamento | Todas as telas, Cypress no CI, cobertura ≥ 60%, `docs/padroes.md`, seed da demo, ensaio da apresentação | Front, Testes, todos |

---

## 12. Demonstração (parte dos 20% de front-end)

### 12.1 Preparação

- `docker compose up -d --build` testado antes em outra máquina ou com `down -v`.
- O `seed.sql` cria: 1 funcionário, 4 adotantes (três aprovados, entre eles a conta do professor, e um pendente), 15 animais e algumas adoções, uma recusa e uma devolução antigas para os indicadores terem dados. As datas são relativas a `now()`, então a demo parece recente em qualquer dia. O admin vem do `.env`. Os animais não têm foto: o card mostra um desenho da espécie (fotos de terceiros teriam direitos autorais e dependeriam de internet).
- As credenciais da demo ficam no `.env.example` e no `README.md`. São valores de teste, não senhas reais.

### 12.2 Roteiro (cerca de 10 minutos)

1. **Arquitetura (1 min)**: desenho das camadas e dos três contêineres.
2. **Contêineres (1 min)**: `docker compose ps`; mostrar que os dados sobrevivem a `down` e `up`.
3. **Visitante (1 min)**: catálogo com filtro.
4. **Adotante (2 min)**: cria conta, preenche cadastro, pede adoção; tenta abrir página de funcionário e é barrado.
5. **Funcionário (2 min)**: registra entrada (mostra erro sem condição de saúde e com endereço do abrigo), aprova triagem, aprova pedido; animal vira `adotado`.
6. **Devolução (1 min)**: registra devolução com motivo; animal volta com nova entrada.
7. **Admin (1 min)**: painel de indicadores atualizado.
8. **API (30 s)**: um `curl` sem token (401) e um com token de adotante numa rota de funcionário (403).
9. **CI e testes (1 min)**: último pipeline verde no GitHub, cobertura, vídeo do Cypress.
10. **Padrões (30 s)**: o "antes e depois" da triagem com Strategy.

### 12.3 Plano B

Vídeo gravado da demo completa, caso algo falhe no dia.

---

## 13. Documentação a entregar

| Arquivo | Conteúdo |
|---|---|
| `README.md` | O que é, como rodar, como testar, badge do CI, credenciais da demo |
| `docs/api.md` | Endpoints e exemplos de `curl` |
| `docs/padroes.md` | Princípios e padrões com código |
| `estudo.md` | Guia de estudo completo do projeto |

---

## 14. Riscos

| Risco | Mitigação |
|---|---|
| Testes E2E flaky no CI | Sem `sleep`; dados criados por teste; só três cenários |
| Falta de tempo | A ordem do cronograma prioriza o que vale nota |
| Segredos no repositório | `.env` no `.gitignore`; segredos do CI em GitHub Secrets |
| Mudança no `init.sql` não aparece | Recriar o banco com `docker compose down -v` |
| Demo falha no dia | Ensaio antes e vídeo de reserva |

---

## 15. Definição de pronto

Uma funcionalidade só está pronta quando:

- [ ] Tem testes passando (unidade nas regras; integração se tocar HTTP ou banco)
- [ ] Respeita a matriz de permissões e tem teste de 401/403 se for rota protegida
- [ ] Está em `docs/api.md`
- [ ] Tem tela no front, se for voltada ao usuário
- [ ] CI verde
- [ ] Roda pelo `docker compose up`
- [ ] Está explicada no `estudo.md`

## 16. Checklist final de entrega

- [ ] `docker compose up -d --build` sobe banco, API e front
- [ ] Todos os endpoints da seção 5 funcionando
- [ ] bcrypt, JWT, três papéis, regra de dono, limite de login e testes de segurança passando
- [ ] Pipeline com lint, unidade, integração, E2E e cobertura ≥ 60%
- [ ] Front com as telas da seção 10 e roteiro de demo ensaiado
- [ ] `docs/padroes.md` ligando cada padrão a um problema real e a um princípio
- [ ] Os quatro indicadores no painel
