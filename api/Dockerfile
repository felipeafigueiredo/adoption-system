# ---- Estágio 1: compilar (tem o Go e as ferramentas) ----
FROM golang:1.27-bookworm AS build
WORKDIR /app

# Dependências primeiro: mudam pouco, então esta camada fica no cache do Docker.
COPY go.mod go.sum ./
RUN go mod download

# Código depois: muda sempre, invalida só daqui para baixo.
COPY . .
RUN CGO_ENABLED=0 go build -o /api ./cmd/api

# ---- Estágio 2: imagem final vazia, só com o executável ----
FROM scratch
COPY --from=build /api /api
# Usuário sem privilégios (não roda como root).
USER 65532:65532
# Só documenta a porta; quem publica é o "ports:" do docker-compose.
EXPOSE 8080
ENTRYPOINT ["/api"]
