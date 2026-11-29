# Sistema de Adoção de Pets

Trabalho da disciplina de Engenharia de Software. Acompanha cada animal do abrigo da entrada até o desfecho, com foco em adoções e devoluções.

- Planejamento: [plano.md](plano.md)
- Guia de estudo (explica tudo o que foi feito): [estudo.md](estudo.md)
- Endpoints e exemplos: [docs/api.md](docs/api.md)

## Como rodar

Precisa só do Docker.

```bash
cp .env.example .env
docker compose up -d --build
```

| Serviço | Endereço |
|---|---|
| API | http://localhost:8080/api |
| Banco (só para os testes) | localhost:5440 |

Conta de administrador criada na primeira subida (valores de teste do `.env.example`):

| E-mail | Senha |
|---|---|
| `admin@abrigo.local` | `admin-demo-123` |

Para apagar tudo e começar do zero (necessário quando `db/init.sql` muda):

```bash
docker compose down -v
```

## Como testar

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

No PowerShell:

```powershell
$env:TEST_DATABASE_URL = "postgres://adocao:adocao-senha-local@localhost:5440/adocao_teste?sslmode=disable"
go test ./... "-coverpkg=./internal/..." "-coverprofile=coverage.out"
```

## Estrutura

```
api/        API em Go + Gin
db/         esquema do banco (rodado pelo Postgres na 1ª subida)
docs/       documentação da API e dos padrões
.github/    pipeline de CI
```
