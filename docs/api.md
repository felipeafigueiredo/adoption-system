# API: endpoints e exemplos

Base: `http://localhost:8080/api`. Todas as respostas são JSON. Erros vêm como `{"erro": "mensagem"}`.

Rotas protegidas exigem o cabeçalho `Authorization: Bearer <token>`. "Equipe" = funcionário ou admin.

Formatos: datas sem hora como `"2024-03-01"`; data e hora como `"2026-11-29T14:30:00Z"`.

## Endpoints prontos

### Contas

| Método | Rota | Acesso | Respostas |
|---|---|---|---|
| GET | `/health` | público | 200, 503 se o banco não responde |
| POST | `/auth/registrar` | público | 201, 400, 409 |
| POST | `/auth/login` | público | 200, 400, 401, 429 |
| GET | `/auth/eu` | autenticado | 200, 401 |
| POST | `/usuarios` | admin | 201, 400, 401, 403, 409 |

### Animais, entradas, desfechos e procedimentos

| Método | Rota | Acesso | O que faz | Respostas |
|---|---|---|---|---|
| GET | `/animais?status=&especie=` | público | Catálogo. Visitante e adotante veem só `disponivel`; a equipe vê todos | 200, 400 |
| GET | `/animais/:id` | público | Detalhe. Fora da equipe, animal não disponível dá 404 | 200, 400, 404 |
| POST | `/animais` | equipe | Cria o animal **com a primeira entrada** | 201, 400, 422 |
| PATCH | `/animais/:id` | equipe | Altera só os campos enviados (não mexe no status) | 200, 400, 404 |
| PATCH | `/animais/:id/status` | equipe | Alterna entre `disponivel` e `em_tratamento` | 200, 400, 404, 409 |
| GET | `/animais/:id/entradas` | equipe | Histórico de entradas, com desfecho e `permanencia_dias` | 200, 404 |
| POST | `/animais/:id/entradas` | equipe | Reentrada de um animal que estava fora do abrigo | 201, 400, 404, 409, 422 |
| POST | `/entradas/:id/desfecho` | equipe | Encerra a entrada: `transferencia`, `obito` ou `devolucao_ao_tutor` | 201, 400, 404, 409, 422 |
| GET | `/animais/:id/procedimentos` | equipe | Vacinas, castrações e tratamentos | 200, 404 |
| POST | `/animais/:id/procedimentos` | equipe | Registra procedimento; `castracao` marca o animal como castrado | 201, 400, 404 |

*(Adotantes, pedidos, adoções, devoluções e indicadores entram na semana 3.)*

### Valores aceitos

| Campo | Valores |
|---|---|
| `especie` | `cao`, `gato` |
| `sexo` | `macho`, `femea`, `desconhecido` (padrão) |
| `castracao` | `sim`, `nao`, `desconhecido` (padrão) |
| `status` | `disponivel`, `em_tratamento`, `reservado`, `adotado`, `fora_do_abrigo` |
| `origem` | `rua_recolhimento`, `programa_comunitario`, `entrega_tutor`, `outras` (`devolucao` só pelo fluxo de devolução) |
| `condicao_saude` | `saudavel`, `ferido`, `doente`, `gestante`, `outro` (**obrigatório**) |
| desfecho `tipo` | `transferencia`, `obito`, `devolucao_ao_tutor` (`adocao` só pela aprovação de pedido) |
| procedimento `tipo` | `vacina`, `castracao`, `tratamento` |

## Exemplos com curl

```bash
B=http://localhost:8080/api

# Saúde
curl -i $B/health                                  # 200

# Login (guarda o token numa variável)
TOKEN=$(curl -s -X POST $B/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@abrigo.local","senha":"admin-demo-123"}' \
  | sed -E 's/.*"token":"([^"]+)".*/\1/')

# Quem sou eu
curl -i $B/auth/eu -H "Authorization: Bearer $TOKEN"    # 200
curl -i $B/auth/eu                                      # 401 sem token

# Cadastro de adotante
curl -i -X POST $B/auth/registrar \
  -H 'Content-Type: application/json' \
  -d '{"email":"ana@teste.com","senha":"senha-segura"}'   # 201

# Admin cria funcionário
curl -i -X POST $B/usuarios \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"email":"bia@abrigo.local","senha":"senha-func-123"}'  # 201

# Cadastrar animal com a primeira entrada
curl -i -X POST $B/animais \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "nome": "Rex", "especie": "cao", "sexo": "macho",
    "data_nascimento": "2024-02-10", "nascimento_estimado": true,
    "foto_url": "https://exemplo.com/rex.jpg",
    "entrada": {
      "origem": "rua_recolhimento",
      "condicao_saude": "saudavel",
      "endereco": {"logradouro": "Av. Brasil", "numero": "50", "cidade": "Natal", "uf": "RN", "cep": "59000-000"}
    }
  }'                                                         # 201

# Catálogo público
curl -s $B/animais                                           # só disponíveis
curl -s "$B/animais?especie=gato"

# Vacina e castração
curl -i -X POST $B/animais/1/procedimentos \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"tipo":"vacina","descricao":"V10","data":"2026-11-20"}'   # 201

# Colocar em tratamento e devolver ao catálogo
curl -i -X PATCH $B/animais/1/status \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"status":"em_tratamento"}'                               # 200

# Histórico de entradas
curl -s $B/animais/1/entradas -H "Authorization: Bearer $TOKEN"

# Desfecho (transferência) e reentrada
curl -i -X POST $B/entradas/1/desfecho \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"tipo":"transferencia"}'                                 # 201
curl -i -X POST $B/animais/1/entradas \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"origem":"entrega_tutor","condicao_saude":"doente"}'     # 201
```

## Códigos de erro usados

| Código | Quando |
|---|---|
| 400 | JSON inválido, campo obrigatório ausente, valor fora da lista, data em formato errado ou no futuro, CEP sem 8 dígitos, id não numérico na URL |
| 401 | Sem token, token inválido/expirado, conta desativada, credenciais erradas |
| 403 | Logado, mas o papel não tem permissão |
| 404 | Registro não existe (ou não está visível para quem pediu) |
| 409 | Conflito com o estado atual: e-mail já cadastrado, transição de status proibida, entrada já tem desfecho, animal já está no abrigo, status mudou no meio da operação |
| 422 | Regra de negócio: endereço do abrigo como local encontrado, desfecho `adocao` ou origem `devolucao` fora do fluxo próprio |
| 429 | 5 logins errados do mesmo IP em 1 minuto |
| 503 | Banco fora do ar (só no `/health`) |
