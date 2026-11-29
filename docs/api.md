# API: endpoints e exemplos

Base: `http://localhost:8080/api`. Todas as respostas são JSON. Erros vêm como `{"erro": "mensagem"}`.

Rotas protegidas exigem o cabeçalho `Authorization: Bearer <token>`.

## Endpoints prontos

| Método | Rota | Acesso | Respostas |
|---|---|---|---|
| GET | `/health` | público | 200, 503 se o banco não responde |
| POST | `/auth/registrar` | público | 201, 400, 409 |
| POST | `/auth/login` | público | 200, 400, 401, 429 |
| GET | `/auth/eu` | autenticado | 200, 401 |
| POST | `/usuarios` | admin | 201, 400, 401, 403, 409 |

*(Os demais endpoints do [plano](../plano.md#51-endpoints) entram nas próximas etapas.)*

## Exemplos com curl

```bash
B=http://localhost:8080/api

# Saúde
curl -i $B/health                                  # 200

# Cadastro de adotante
curl -i -X POST $B/auth/registrar \
  -H 'Content-Type: application/json' \
  -d '{"email":"ana@teste.com","senha":"senha-segura"}'   # 201

# Login (guarda o token numa variável)
TOKEN=$(curl -s -X POST $B/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@abrigo.local","senha":"admin-demo-123"}' \
  | sed -E 's/.*"token":"([^"]+)".*/\1/')

# Quem sou eu
curl -i $B/auth/eu -H "Authorization: Bearer $TOKEN"    # 200
curl -i $B/auth/eu                                      # 401 sem token

# Admin cria funcionário
curl -i -X POST $B/usuarios \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"email":"bia@abrigo.local","senha":"senha-func-123"}'  # 201
```

## Códigos de erro usados

| Código | Quando |
|---|---|
| 400 | JSON inválido, campo obrigatório ausente, senha fora de 8 a 72 caracteres, e-mail inválido |
| 401 | Sem token, token inválido/expirado, conta desativada, credenciais erradas |
| 403 | Logado, mas o papel não tem permissão |
| 409 | E-mail já cadastrado |
| 429 | 5 logins errados do mesmo IP em 1 minuto |
| 503 | Banco fora do ar (só no `/health`) |
