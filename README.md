# Adote Pet

![CI](https://github.com/felipeafigueiredo/adoption-system/actions/workflows/ci.yml/badge.svg)

Sistema de adoção de cães e gatos de um abrigo fictício, o **Adote Pet**. Trabalho da disciplina de Engenharia de Software. Acompanha cada animal do abrigo da entrada até o desfecho, com foco em adoções e devoluções.

No site: catálogo de animais (clicar num animal abre um painel lateral com os detalhes e o botão "Quero adotar"), páginas "Sobre nós" e "Contato" (dados fictícios), área do adotante, telas da equipe do abrigo e painel de indicadores.

- Planejamento: [plano.md](plano.md)
- Guia de estudo (explica tudo o que foi feito): [estudo.md](estudo.md)
- Endpoints e exemplos: [docs/api.md](docs/api.md)
- Padrões de projeto usados: [docs/padroes.md](docs/padroes.md)

## Como rodar

Precisa só do Docker (Docker Desktop no Windows/Mac). Funciona em qualquer máquina: basta clonar o repositório.

```bash
git clone <url-do-repositorio>
cd adoption-system
cp .env.example .env          # no PowerShell: Copy-Item .env.example .env
docker compose up -d --build
```

A primeira subida demora alguns minutos (baixa as imagens e compila). Depois, abra **http://localhost:3000**.

| Serviço | Endereço |
|---|---|
| Sistema (front-end) | http://localhost:3000 |
| API (pelo front) | http://localhost:3000/api |
| API (direto, para testes) | http://localhost:8080/api |
| Banco (só para os testes) | localhost:5440 |

O banco já sobe com dados de demonstração (`db/seed.sql`): 15 animais, 4 adotantes (um deles é a conta do professor), pedidos, adoções e uma devolução.

### Contas de demonstração

Valores de **teste**, públicos, só para a apresentação. Nunca use em um sistema real.

| Papel | E-mail | Senha | O que dá para mostrar |
|---|---|---|---|
| Administrador | `admin@abrigo.local` | `admin-demo-123` | Indicadores, cadastro de funcionário e tudo da equipe |
| Funcionário | `funcionario@abrigo.local` | `func-demo-123` | Animais, pedidos (o Simba tem dois pedidos em análise, do João e da Maria), adotantes, devolução |
| Adotante (triagem aprovada) | `maria@demo.local` | `adotante-demo-123` | Pedir um animal do catálogo, ver as adoções dela |
| Adotante (triagem pendente) | `joao@demo.local` | `adotante-demo-123` | Pedido em análise; a triagem barra a aprovação |
| Adotante (triagem aprovada) | `carla@demo.local` | `adotante-demo-123` | Histórico com adoção |
| Adotante (triagem aprovada) | `professor@demo.local` | `12345678` | Conta para a avaliação: cadastro completo, pronta para pedir um animal do catálogo |

A conta de administrador é criada pela API na primeira subida, a partir do `.env`.

Para apagar tudo e voltar aos dados de demonstração (necessário quando `db/init.sql` ou `db/seed.sql` mudam):

```bash
docker compose down -v
docker compose up -d
```

## Como testar

### API (Go)

```bash
cd api
go test ./...                       # unidade (sem banco)
```

Com o banco do Compose de pé, os testes de integração também rodam:

```bash
TEST_DATABASE_URL="postgres://adocao:adocao-senha-local@localhost:5440/adocao_teste?sslmode=disable" \
  go test ./... -coverpkg=./internal/... -coverprofile=coverage.out
go tool cover -func=coverage.out     # cobertura total
```

No PowerShell (a variável precisa estar no mesmo terminal do `go test`):

```powershell
$env:TEST_DATABASE_URL = "postgres://adocao:adocao-senha-local@localhost:5440/adocao_teste?sslmode=disable"
go test ./... "-coverpkg=./internal/..." "-coverprofile=coverage.out"
```

### Ponta a ponta (Cypress)

Com o sistema de pé (`docker compose up -d`), o Cypress roda em um contêiner próprio. Não precisa instalar nada além do Docker:

```bash
docker compose --profile e2e run --rm e2e
```

São 4 cenários: o fluxo de adoção inteiro pela tela, a devolução, a autorização (tela e API) e a sessão (entrar, sair e expirar). Os vídeos ficam em `web/cypress/videos/`.

### Front-end em modo de desenvolvimento (opcional)

Precisa do Node 24. A API continua no Docker; o Vite repassa `/api` para `localhost:8080`.

```bash
cd web
npm ci
npm run dev       # http://localhost:5173
```

## Estrutura

```
api/        API em Go + Gin (domínio, services, repositórios, handlers)
web/        front-end em React + Vite, servido pelo nginx
web/cypress testes ponta a ponta
db/         esquema (init.sql) e dados de demonstração (seed.sql)
docs/       documentação da API e dos padrões
.github/    pipeline de CI (backend, front-end, sistema completo + Cypress)
```
