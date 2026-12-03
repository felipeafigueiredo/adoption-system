# Guia de Estudo: Adote Pet, sistema de adoção de pets

> **Para que serve este documento.** Ele explica tudo o que foi feito no projeto: o que o sistema faz, como foi planejado, quais ferramentas foram usadas e por quê, os conceitos por trás de cada parte, os erros que apareceram e as decisões tomadas. A ideia é que você consiga estudar e entender o sistema inteiro lendo só este arquivo.
>
> **Como ler.** Siga a ordem das seções na primeira leitura. Depois use o índice para revisar um assunto específico. Cada conceito tem três partes: **o que é**, **por que importa** e **onde aparece no projeto**.
>
> **Estado atual do projeto:** as quatro semanas foram implementadas. O sistema está completo: API, front, dados de demonstração, testes e CI.
> - Semana 1: Docker Compose com Postgres e API, esquema do banco, cadastro, login com JWT, permissões por papel, limite de tentativas de login, CI.
> - Semana 2: animais, entradas e reentradas, desfechos, procedimentos de saúde, máquina de estados do status (feita com TDD), catálogo público.
> - Semana 3: cadastro de adotante, triagem (Strategy, com TDD), pedidos, aprovação e recusa, devolução (Façade e Observer), indicadores com feature flag.
> - Semana 4: front em React servido pelo nginx, dados de demonstração (`db/seed.sql`), três cenários Cypress, CI com front e E2E, `docs/padroes.md`.
> - Testes de unidade, do router e de integração; cobertura total de 90%.
>
> Próximo: ensaiar a demonstração (seção 9.7) e subir o repositório para o GitHub, para o CI rodar.
>
> **Premissa:** é um trabalho de graduação, demonstrado em sala. Precisa atender a toda a especificação e aos critérios do professor, ser funcional e simples. Não é um sistema de produção. A exceção é a segurança, que faz o básico bem feito.
> Este documento é atualizado a cada etapa. O [Diário do projeto](#10-diário-do-projeto) mostra o que mudou e quando.

---

## Índice

1. [Visão geral em uma página](#1-visão-geral-em-uma-página)
2. [Escopo: o problema e o que o sistema faz](#2-escopo-o-problema-e-o-que-o-sistema-faz)
3. [Planejamento: como o projeto foi organizado](#3-planejamento-como-o-projeto-foi-organizado)
4. [Ferramentas e por que cada uma foi escolhida](#4-ferramentas-e-por-que-cada-uma-foi-escolhida)
5. [Conceitos fundamentais](#5-conceitos-fundamentais)
6. [Decisões de projeto](#6-decisões-de-projeto)
7. [Erros e problemas encontrados](#7-erros-e-problemas-encontrados)
8. [Como o sistema funciona por dentro](#8-como-o-sistema-funciona-por-dentro)
9. [Como rodar e testar](#9-como-rodar-e-testar)
10. [Diário do projeto](#10-diário-do-projeto)
11. [Glossário](#11-glossário)
12. [Perguntas para revisar](#12-perguntas-para-revisar)

---

## 1. Visão geral em uma página

**O que é:** um sistema web para um abrigo de animais acompanhar cada pet desde a chegada até a saída: adoção, transferência, óbito ou devolução ao tutor. Também cobre o caso de o animal ser devolvido depois de adotado.

**Por que existe:** o abrigo de Austin só registrava as **entradas** dos animais. Não havia como saber quantos foram adotados, quanto tempo ficaram no abrigo, nem quantas adoções deram errado (devoluções).

**Peças principais:**

```
 Navegador (React)  ──HTTP/JSON──▶  API (Go + Gin)  ──SQL──▶  Banco (PostgreSQL)
      porta 3000                       porta 8080                 volume Docker
```

- **Front-end**: as telas que o usuário vê.
- **API**: recebe pedidos do front, aplica as regras de negócio e fala com o banco.
- **Banco de dados**: guarda tudo de forma permanente.
- As três peças rodam em **contêineres Docker** e sobem juntas com um comando.
- Um **pipeline de CI** no GitHub roda todos os testes a cada mudança no código.

**Como o projeto é avaliado pelo professor:**

| Critério | Peso | Em uma frase |
|---|---|---|
| Conteinerizado | 10% | O sistema sobe inteiro com Docker |
| API com os principais requisitos | 20% | A API cobre animais, entradas, adoções, devoluções e indicadores |
| Autenticação e Autorização | 20% | Login seguro e cada tipo de usuário só faz o que pode |
| CI e Testes | 20% | Testes automáticos rodando no GitHub a cada mudança |
| Front-End e Demonstração | 20% | Telas usáveis e uma apresentação que mostra tudo funcionando |
| Princípios e padrões de projeto | 10% | O código usa os padrões vistos em aula onde eles resolvem um problema real |

---

## 2. Escopo: o problema e o que o sistema faz

### 2.1 De onde vieram os requisitos

O professor forneceu a pasta `docs-especificacao/` (ela fica só no computador e não vai para o GitHub, erro E16) com:

| Arquivo | O que ensina |
|---|---|
| `requisitos-sistema-adocao.md` | O que foi aprendido analisando a base de dados de Austin e o que o sistema precisa ter |
| `slides-devops.pdf` | Virtualização, Docker, API REST, Integração Contínua, Deployment Contínuo |
| `slides-principios-padroes-de-projetos.pdf` | Princípios de projeto, SOLID e padrões GoF, com um jogo de xadrez como exemplo |
| `slides-testes.pdf` | Tipos de teste, TDD, mocks, cobertura (baseado no livro *Engenharia de Software Moderna*) |
| `tutorial-rest-auth/web-service-gin/` | Uma API pequena em Go, com login por JWT, que serve de ponto de partida |

### 2.2 O que a análise da base de Austin revelou

A base tinha 19.341 entradas (04/05/2025 a 08/11/2026). Os problemas encontrados viraram regras do sistema:

| Problema na base | O que o sistema faz para evitar |
|---|---|
| Condição de saúde preenchida em só 16,1% das entradas | Campo **obrigatório** na triagem |
| Datas de nascimento eram estimativas, sem aviso | Campo "data estimada: sim/não" |
| Animais sem histórico apareciam como "não castrados" | Castração com **três** estados: sim, não, desconhecido |
| O endereço do próprio abrigo aparecia como local onde o animal foi achado | Validação que rejeita esse endereço; CEP guardado separado |
| Não havia registro de adoção, devolução ou desfecho | Entidades novas: adotante, pedido, adoção, devolução, desfecho |

**Lição para estudar:** requisitos bons muitas vezes nascem de olhar dados reais. Cada regra acima tem um motivo concreto.

### 2.3 Quem usa o sistema

| Ator | O que faz |
|---|---|
| **Visitante** (sem login) | Vê o catálogo de animais disponíveis |
| **Adotante** | Cria conta, preenche cadastro, pede adoção, acompanha os próprios pedidos |
| **Funcionário** | Registra animais e entradas, faz triagem, cuida da saúde, aprova adoções, registra devoluções |
| **Administrador** | Tudo do funcionário + gerencia usuários + vê os indicadores |

### 2.4 Entidades principais (o "vocabulário" do sistema)

- **Animal**: dados que não mudam (nome, espécie, sexo, raça, cor, nascimento, castração) e o **status** atual: disponível, em tratamento, reservado, adotado ou fora do abrigo (decisão D17).
- **Entrada**: cada vez que o animal chega ao abrigo. Um animal pode ter várias (isso é uma relação **1:N**).
- **Desfecho**: como uma entrada terminou (adoção, devolução ao tutor, transferência, óbito) e quando.
- **Adotante**: a pessoa que quer adotar, com dados usados na triagem.
- **Pedido de adoção**: o adotante pede um animal; o funcionário aprova ou recusa.
- **Adoção**: o pedido aprovado.
- **Devolução**: o animal adotado volta. Fica ligada à adoção original e gera uma nova entrada.
- **Procedimento**: vacina, castração ou tratamento.
- **Foto** do animal (guardada como um link para a imagem).

**Ponto-chave:** separar *animal* de *entrada* é o que permite contar reentradas. Se tudo ficasse numa tabela só, um animal que voltou três vezes pareceria três animais diferentes.

### 2.5 Fora do escopo

Pagamento, envio real de e-mail, app de celular, vários abrigos, upload de arquivos de imagem e a importação da base de Austin. Ficaram de fora pelo princípio **YAGNI** (veja o [Glossário](#11-glossário)): não construir o que ninguém pediu.

A importação da base de Austin merece uma nota: o documento de requisitos a lista como algo que *pode ser reaproveitado*, não como obrigação. No lugar dela, um arquivo de dados iniciais (`seed.sql`) cria alguns animais, adotantes e adoções para a demonstração.

---

## 3. Planejamento: como o projeto foi organizado

O plano completo está em [plano.md](plano.md). Aqui está o resumo e o raciocínio.

### 3.1 Por que planejar antes de programar

Programar sem plano costuma levar a retrabalho: descobrir no fim que o banco não guarda uma informação necessária, ou que a autenticação não combina com as telas. O plano define antes **o que** construir e **em que ordem**.

### 3.2 Como o plano foi montado

1. **Ler todo o material do professor** e anotar o que cada parte pedia.
2. **Mapear cada critério de avaliação** para uma etapa concreta (seção 0 do plano). Assim nada que vale nota fica esquecido.
3. **Escrever as histórias de usuário** (seção 1.5 do plano). Formato: *"Como [ator], quero [ação] para que [benefício]"*, com critérios de aceitação.
4. **Modelar os dados e as regras de negócio** (seção 2 do plano).
5. **Escolher a arquitetura e as ferramentas** (seção 3).
6. **Escolher os padrões de projeto** com base em problemas reais do sistema (seção 4).
7. **Definir API, autenticação, contêineres, testes, CI e front** (seções 5 a 10).
8. **Montar um cronograma** em que o sistema fica demonstrável desde cedo (seção 11).
9. **Revisar o plano com o tamanho certo.** A primeira versão foi escrita como se o sistema fosse para produção. Na revisão, cortamos o que dá trabalho sem render nota e mantivemos a segurança completa (veja [D09](#d09-versão-enxuta-do-plano-com-segurança-mantida) e [E03](#e03-plano-inicial-maior-do-que-o-necessário)).

### 3.3 Cronograma resumido

| Semana | Foco |
|---|---|
| 1 | Fundação e login: Docker, banco, API mínima, CI, usuários, JWT, permissões |
| 2 | API de animais, entradas, desfechos, saúde; máquina de estados |
| 3 | Fluxo de adoção e devolução; triagem; indicadores |
| 4 | Telas, testes ponta a ponta, documentação, ensaio da demo |

**Por que essa ordem:** a fundação (Docker e CI) vem primeiro porque tudo o que vier depois já nasce testado e conteinerizado. Login vem junto porque quase todas as rotas dependem dele.

### 3.4 Definição de pronto

Uma funcionalidade só conta como pronta quando tem testes passando, respeita as permissões, está documentada, tem tela (se for para o usuário), passa no CI e roda no Docker. Isso evita o "está pronto, só falta testar".

---

## 4. Ferramentas e por que cada uma foi escolhida

| Ferramenta | Para que serve | Por que esta |
|---|---|---|
| **Go** | Linguagem da API | É a linguagem do tutorial do professor; compila para um único executável, o que deixa a imagem Docker pequena |
| **Gin** | Framework web em Go (rotas, middlewares, JSON) | Mesmo framework do tutorial |
| **golang-jwt** | Criar e validar tokens JWT | Mesmo pacote do tutorial |
| **bcrypt** | Transformar senha em hash seguro | Padrão do mercado; é lento de propósito, o que dificulta ataques |
| **PostgreSQL** | Banco de dados relacional | Suporta chaves estrangeiras, transações e tipos enumerados, necessários para as regras do sistema |
| **database/sql + pgx** | Go falar com o Postgres | `database/sql` é da biblioteca padrão; `pgx` é o driver. O SQL é escrito à mão, o que deixa claro o que vai ao banco |
| **init.sql / seed.sql** | Criar as tabelas e os dados iniciais | O Postgres roda esses arquivos sozinho na primeira vez que sobe. Sem ferramenta extra |
| **React + Vite** (JavaScript) | Front-end | React é o mais usado; Vite é rápido. JavaScript puro em vez de TypeScript para manter simples |
| **Barras em CSS** | "Gráfico" de reentrada no painel | Planejado com Recharts; quatro números não justificam uma biblioteca (D33) |
| **React Router** | Trocar de tela sem recarregar a página | Biblioteca padrão de rotas do React |
| **nginx** | Servir o front e repassar `/api` para a API | Servidor web leve; a imagem oficial é pequena |
| **Docker / Docker Compose** | Empacotar e subir o sistema | Conteúdo dos slides; vale 10% |
| **GitHub Actions** | Rodar o CI | Gratuito para repositórios no GitHub e configurado em um arquivo YAML |
| **testing + testify + httptest** | Testes em Go | `testing` é nativo; `testify` deixa os asserts mais legíveis; `httptest` simula requisições HTTP sem abrir porta |
| **govulncheck** | Procurar vulnerabilidades conhecidas nas dependências Go | Ferramenta oficial do Go; roda no CI em segundos |
| **Cypress** | Testes ponta a ponta no navegador | É a ferramenta usada nos slides de testes. Roda na imagem oficial `cypress/included`, sem instalar nada (D36) |

**Versões em uso** (semana 1):

| Ferramenta | Versão |
|---|---|
| Go | 1.27.4 (fixada no `go.mod` com a linha `toolchain go1.27.4`) |
| Gin | 1.12.0 |
| golang-jwt | 5.3.1 |
| pgx | 5.13.0 |
| testify | 1.12.1 |
| PostgreSQL | 16 (imagem `postgres:16-alpine`) |
| Imagem de build | `golang:1.27-bookworm` |

*(Ferramentas do front e do Cypress entram na semana 4.)*

---

## 5. Conceitos fundamentais

Esta é a parte mais importante para a prova. Os conceitos estão agrupados por tema.

### 5.1 Arquitetura e API

#### API REST
- **O que é:** um jeito de organizar a comunicação pela web. Cada coisa do sistema é um **recurso** com um endereço (URI), por exemplo `/animais/42`. O **método HTTP** diz o que fazer com ele.
- **Métodos:**

  | Método | Significado | Exemplo |
  |---|---|---|
  | GET | Consultar | `GET /animais` lista os animais |
  | POST | Criar ou processar | `POST /pedidos` cria um pedido |
  | PUT | Substituir por inteiro | `PUT /animais/42` |
  | PATCH | Alterar uma parte | `PATCH /animais/42/status` |
  | DELETE | Remover | `DELETE /fotos/7` |

- **Códigos de resposta** (o servidor diz como foi):

  | Código | Significa | Quando usamos |
  |---|---|---|
  | 200 OK | Deu certo | Consulta ou alteração |
  | 201 Created | Criado | Animal, pedido, entrada novos |
  | 204 No Content | Deu certo, sem corpo | Remoção |
  | 400 Bad Request | Pedido malformado | JSON quebrado, campo obrigatório faltando |
  | 401 Unauthorized | Não sei quem você é | Sem token ou token inválido |
  | 403 Forbidden | Sei quem você é, mas não pode | Adotante tentando aprovar adoção |
  | 404 Not Found | Não existe | Animal inexistente |
  | 409 Conflict | Conflita com o estado atual | Pedir um animal que já foi adotado |
  | 422 Unprocessable Entity | Formato certo, regra violada | Endereço do abrigo como local encontrado |
  | 500 | Erro inesperado no servidor | Falha não prevista |

- **Dica de prova:** a diferença entre 401 e 403 cai muito. 401 é "quem é você?"; 403 é "você não tem permissão".

#### Arquitetura em camadas
- **O que é:** dividir o código em camadas, cada uma com uma função:
  ```
  handler     → entende HTTP (lê a requisição, devolve JSON)
  service     → aplica as regras de negócio
  repository  → conversa com o banco
  ```
- **Por que importa:** cada camada muda por um motivo diferente. Trocar o banco mexe só no repository. Mudar uma regra mexe só no service. E dá para testar as regras sem subir servidor nem banco.
- **Exemplo dos slides:** o `IMCServlet` era difícil de testar porque o cálculo estava misturado com o HTTP. Quando o cálculo foi para uma classe `IMCModel`, ficou fácil testar. Nosso `service` é o `IMCModel` do projeto.

### 5.2 Autenticação e autorização

#### Autenticação × autorização
- **Autenticação:** provar **quem você é** (login com e-mail e senha).
- **Autorização:** decidir **o que você pode fazer** (só funcionário aprova adoção).

#### Hash de senha (bcrypt)
- **O que é:** uma função que transforma a senha em um texto embaralhado sem volta. O sistema guarda só o hash. No login, faz o hash da senha digitada e compara.
- **Por que importa:** se o banco vazar, as senhas não aparecem. O tutorial do professor guardava senha em texto puro. Isso foi corrigido no plano (veja [Erros](#7-erros-e-problemas-encontrados)).
- **Por que bcrypt:** ele é lento de propósito e adiciona um valor aleatório (*salt*) a cada senha, o que torna inviável testar milhões de senhas por segundo.

#### JWT (JSON Web Token)
- **O que é:** um "crachá" digital que a API entrega depois do login. Tem três partes separadas por ponto: cabeçalho, conteúdo (*claims*) e assinatura.
- **Claims usadas:** `sub` (quem é o usuário), `role`/`papel` (o que ele é), `exp` (quando expira), `iat` (quando foi emitido).
- **Como funciona:** a API assina o token com um segredo (`JWT_SECRET`). Em cada requisição, o front manda `Authorization: Bearer <token>` e a API confere a assinatura. Se alguém alterar o conteúdo, a assinatura deixa de bater.
- **Cuidado:** o conteúdo do JWT **não é criptografado**, só assinado. Qualquer um consegue ler. Nunca coloque senha dentro dele.
- **HS256:** o algoritmo de assinatura, que usa um segredo compartilhado. O tutorial exige pelo menos 32 bytes de segredo e só aceita HS256. Isso impede o ataque `alg: none`, em que o atacante diz que o token não tem assinatura.

#### Middleware
- **O que é:** uma função que roda antes do handler e pode deixar a requisição seguir (`c.Next()`) ou barrá-la (`c.Abort...`).
- **No projeto:** `AuthMiddleware` (verifica o token) → `RequerPapel(...)` (verifica o papel) → handler.
- **Ligação com padrões:** é o padrão Chain of Responsibility (seção 5.4).

#### Regra de dono
- O middleware sabe que você é "adotante", mas não sabe se o pedido 15 é seu. Essa checagem fica no service: "este pedido pertence ao usuário logado?". Sem ela, um adotante poderia ler os pedidos de outro só trocando o número na URL.

#### O básico de segurança que o projeto faz
Mesmo sendo um trabalho de aula, a segurança não foi enxugada (decisão [D09](#d09-versão-enxuta-do-plano-com-segurança-mantida)). Cada item tem um motivo:

| Cuidado | Que ataque ou problema evita |
|---|---|
| Senha com hash bcrypt | Vazamento do banco expor as senhas |
| Mensagem única "credenciais inválidas" | Atacante descobrir quais e-mails têm conta |
| Limite de 5 tentativas de login por minuto (resposta 429) | Ataque de força bruta, que testa muitas senhas seguidas |
| Senha mínima de 8 caracteres | Senhas fáceis de adivinhar |
| Segredos só em variáveis de ambiente, `.env` fora do Git | Segredos publicados junto com o código |
| Só aceitar HS256 e exigir `exp` | Tokens forjados com `alg: none` ou que nunca expiram |
| Conferir se o usuário ainda está ativo | Conta desativada continuar usando um token antigo |
| CORS liberado só para o front | Outro site usar a API pelo navegador da vítima |
| `senha_hash` nunca sai nas respostas | Vazamento do hash pela própria API |
| Consultas SQL com parâmetros | SQL injection (veja abaixo) |
| Regra de dono no service | Adotante ler pedidos e adoções de outro adotante |
| DTO sem campos protegidos (`status_triagem`) | Atribuição em massa: o adotante se autoaprovar na triagem |
| CPF validado e único | Cadastros falsos ou duplicados |
| nginx reescreve `X-Forwarded-For` e a API só confia no IP do nginx | Burlar o limite de login inventando um IP por tentativa |
| Cabeçalhos de segurança no nginx (CSP, `X-Frame-Options`, `nosniff`) | Script injetado rodar na página; o site ser embutido em outro para enganar cliques |
| Token no `sessionStorage` | Sessão continuar aberta depois de fechar a aba (demo no computador de outra pessoa) |
| Feature flag que remove a rota | Funcionalidade desligada ainda acessível pela API |

#### Ataque de tempo (timing attack) no login
- **O problema:** conferir uma senha com bcrypt leva cerca de 0,25 s. Se o e-mail não existe e a API responde na hora, sem rodar o bcrypt, um atacante mede o tempo e descobre quais e-mails têm conta: resposta lenta quer dizer que o e-mail existe.
- **A solução no projeto:** quando o e-mail não existe, a API roda o bcrypt mesmo assim, contra um hash falso. As duas respostas levam o mesmo tempo. Veja `Login` em [api/internal/service/auth.go](api/internal/service/auth.go).

#### Regra de dono na prática (semana 3)
- `GET /pedidos` e `GET /adocoes` aceitam qualquer usuário logado. O **middleware** só garante que há login.
- O **service** decide o que cada um vê: se não é da equipe, ele descobre qual cadastro de adotante pertence ao usuário do token e filtra por ele. O id do adotante **nunca** vem da URL ou do JSON, sempre do token.
  ```go
  if !ehEquipe {
      id, err := s.adotanteDoUsuario(ctx, usuarioID)   // usuarioID veio do token
      ...
      f.AdotanteID = id                                 // só os pedidos dele
  }
  ```
- O teste `TestAdocao_RegraDeDono` cria duas adotantes e confere que uma não vê os pedidos da outra.

#### Atribuição em massa (*mass assignment*)
- **O ataque:** o cliente manda no JSON um campo que ele não deveria poder escolher. Exemplo: o adotante envia `"status_triagem": "aprovado"` junto com o próprio cadastro.
- **Como o projeto evita (duas barreiras):**
  1. O formato do pedido (`adotanteRequest`) simplesmente **não tem** o campo `status_triagem`. O Gin ignora campos desconhecidos.
  2. O service monta o adotante campo a campo e coloca `pendente` sempre, qualquer que seja a entrada.
- **Como foi testado:** o teste "adotante não se autoaprova mandando status_triagem" e a verificação com `curl` (diário da semana 3) mandaram o campo, e a resposta veio com `pendente`.
- **Lição:** nunca leia o JSON direto para a struct do banco. Use um formato de pedido (DTO) só com o que o cliente pode mudar.

#### Proxies confiáveis e o IP do cliente
- O limite de tentativas conta falhas **por IP**. Só que existe um cabeçalho HTTP, `X-Forwarded-For`, que os proxies usam para dizer "o cliente original era este IP".
- Se a API acreditasse nesse cabeçalho vindo de qualquer um, o atacante poderia inventar um IP novo a cada tentativa e nunca ser bloqueado.
- Por isso o router chama `SetTrustedProxies` com uma lista vazia por padrão: só acredita no cabeçalho se ele vier de um proxy configurado em `TRUSTED_PROXIES`.
- **Na semana 4** o nginx do front ficou na frente da API, e foram precisas duas peças juntas (D31):
  1. O nginx **sobrescreve** o cabeçalho com o IP real da conexão: `proxy_set_header X-Forwarded-For $remote_addr;`. O que o navegador mandou é jogado fora.
  2. O nginx tem um **IP fixo** na rede do Compose (`172.28.0.10`), e a API recebe `TRUSTED_PROXIES=172.28.0.10`. Ela só aceita o cabeçalho vindo dali.
- **Como foi testado:** 6 logins errados seguidos pelo nginx, cada um com um `X-Forwarded-For` inventado diferente. O sexto recebeu 429 mesmo assim.
- **Por que as duas peças:** só a 1 não bastaria se a API confiasse em qualquer um (alguém falando direto com a porta 8080 mandaria o cabeçalho falso). Só a 2 não bastaria se o nginx apenas *acrescentasse* o IP ao que o cliente mandou (a API poderia ler o valor inventado).

#### Cabeçalhos de segurança do nginx
Quem serve o front é o nginx ([web/nginx.conf](web/nginx.conf)). Ele acrescenta em toda resposta:

| Cabeçalho | O que diz ao navegador | Ataque que dificulta |
|---|---|---|
| `Content-Security-Policy: default-src 'self'; img-src 'self' https: data:; frame-ancestors 'none'` | Só rode scripts e estilos vindos deste mesmo site; imagens podem vir de HTTPS; ninguém pode me embutir num `<iframe>` | XSS: mesmo que alguém consiga injetar um `<script src="site-do-atacante">`, o navegador recusa |
| `X-Frame-Options: DENY` | Não me mostre dentro de um `<iframe>` (versão antiga do `frame-ancestors`) | *Clickjacking*: um site falso põe o nosso por baixo, invisível, e engana o clique |
| `X-Content-Type-Options: nosniff` | Confie no tipo de arquivo que eu informei, não adivinhe | Um arquivo de texto ser executado como script |
| `Referrer-Policy: strict-origin-when-cross-origin` | Ao sair para outro site, conte só o domínio, não a URL inteira | Vazar dados que estejam na URL |
| `server_tokens off` | (não manda a versão do nginx) | Atacante saber qual versão procurar em listas de falhas |

- **Como conferir:** `curl -sI http://localhost:3000/` mostra os cabeçalhos.
- **Por que o React ajuda:** o React escapa todo texto que coloca na tela. Se um adotante cadastrar o nome `<script>alert(1)</script>`, aparece o texto, não roda nada. A CSP é a segunda barreira, para o caso de a primeira falhar.

#### Onde guardar o token no navegador
| Lugar | Vantagem | Problema |
|---|---|---|
| `localStorage` | Sobrevive ao fechar o navegador | A sessão fica aberta para sempre no computador; qualquer script da página lê |
| `sessionStorage` (**escolhido**) | Some ao fechar a aba | Qualquer script da página também lê |
| Cookie `HttpOnly` | Script nenhum lê | Exige proteção contra CSRF e mudar a API para ler cookies |

A escolha (D32) é o meio-termo simples: o risco de "script lendo o token" é reduzido pela CSP e pelo escape do React, e o token vence em 1 hora de qualquer jeito.

#### SQL injection
- **O que é:** quando o texto digitado pelo usuário é colado direto numa consulta SQL, ele pode virar comando. Exemplo: `"SELECT * FROM usuario WHERE email = '" + email + "'"` com o e-mail `' OR '1'='1` devolve todos os usuários.
- **Como evitar:** usar parâmetros. `db.Query("SELECT * FROM usuario WHERE email = $1", email)`. O banco trata o valor sempre como dado, nunca como comando.
- **No projeto:** todas as consultas usam `$1`, `$2`...

### 5.3 Princípios de projeto e SOLID

O ponto de partida dos slides: **a única certeza no desenvolvimento de software é a mudança**. Os princípios servem para que mudar o código custe pouco.

| Princípio | Em uma frase | Exemplo no xadrez (slides) | Exemplo no nosso sistema |
|---|---|---|---|
| Separe o que varia do que fica igual | Isole o que muda | A regra de movimento muda por peça | As regras de triagem mudam; o fluxo de aprovação não |
| Programe para interfaces | Dependa do "o quê", não do "como" | `Tabuleiro` fazia `new Torre(...)` direto | Service depende de `AnimalRepository`, não de Postgres |
| Prefira composição a herança | "Tem um" costuma ser melhor que "é um" | Rainha = movimento da Torre + do Bispo | Triagem = lista de regras |
| **S** Responsabilidade única | Um motivo para mudar | `Xadrez.main` fazia tudo | Handler, service e repository separados |
| **O** Aberto/Fechado | Estender sem editar | Movimento novo sem mexer em `MovTorre` | Regra de triagem nova sem mexer no avaliador |
| **L** Liskov | Subtipo funciona onde o tipo é esperado | O pinguim que não voa quebra o laço | Repositório em memória substitui o Postgres nos testes |
| **I** Segregação de interface | Interfaces pequenas | `MovimentoStrategy` tem um método | `triagem.Regra` e `events.Assinante` têm um método cada |
| **D** Inversão de dependência | Quem monta o sistema escolhe o concreto | `Tabuleiro(FabricaDePecas)` | `main.go` cria as implementações e injeta |

**Frase para lembrar:** *"Padrão é meio, não meta."* Usar padrão sem um problema real só aumenta a complexidade.

### 5.4 Padrões de projeto usados

Um **padrão de projeto** é uma solução testada para um problema que se repete. Não é código pronto, é uma ideia. Cada padrão tem quatro elementos: **nome, problema, solução e consequências**. Os 23 padrões do livro do GoF se dividem em **criacionais** (como criar objetos), **estruturais** (como compor objetos) e **comportamentais** (como distribuir responsabilidades).

| Padrão | Tipo | Problema no nosso sistema | Como resolve |
|---|---|---|---|
| **Strategy** | Comportamental | As regras de triagem do adotante variam | Cada regra é um objeto; o avaliador roda todas |
| **State** | Comportamental | O animal não pode ir de qualquer status para qualquer outro | Um mapa diz, para cada status, para quais ele pode ir |
| **Observer** | Comportamental | Uma adoção precisa registrar auditoria e avisar o adotante | O service publica um evento; quem tem interesse se inscreve |
| **Façade** | Estrutural | Adotar envolve vários passos e entidades | `AdocaoService` oferece poucas operações simples |
| **Repository + injeção de dependência** | Arquitetural | Testar as regras sem banco | Interfaces de repositório recebidas pelo construtor |

A cadeia de middlewares do Gin (autenticação → papel → handler) é um exemplo de **Chain of Responsibility** que já vem pronto no framework. Vale citar, mas não criamos nada para isso.

**Padrões vistos em aula que não usamos, e por quê:** Factory e Abstract Factory (criar objetos aqui é simples), Decorator (não há comportamento para acrescentar em camadas), Command e Memento (não há "desfazer"), Adapter (só faria sentido com a importação da base de Austin, que saiu do escopo). Saber explicar por que **não** usar um padrão também mostra domínio do assunto.

#### State na prática (semana 2)

Arquivo: [api/internal/domain/status.go](api/internal/domain/status.go).

O status do animal segue este diagrama. Cada seta é uma transição permitida; tudo o que não tem seta é proibido.

```
                    ┌──────────── aprovação de um pedido ────────────┐
                    │   (pedidos em análise não mudam o status)       ▼
  chegada     ┌────────────┐   adoece    ┌───────────────┐          ┌─────────┐
  saudável ──▶│ disponivel │◀──────────▶ │ em_tratamento │          │ adotado │
              └────────────┘  recupera   └───────────────┘          └─────────┘
                ▲   │                      ▲     │      ▲              │    │
                │   │                      │     │      └─ devolução ──┘    │
                │   │ saída                │     │ saída   (doente)         │
                │   ▼                      │     ▼                          │
                │ ┌────────────────┐       │                                │
                └─│ fora_do_abrigo │───────┘  reentrada                     │
     reentrada    └────────────────┘                                        │
     (saudável)           ▲                                                 │
                          └─ disponivel ◀── devolução (saudável) ───────────┘

  reservado: continua na tabela (é um status da especificação), mas desde a
  decisão D42 nenhum fluxo o usa. O pedido não reserva o animal.
```

Em vez de várias classes, uma por estado, como no livro do GoF, o projeto usa uma **tabela de transições**. É uma versão mais simples do mesmo padrão, e suficiente aqui:

```go
var transicoes = map[StatusAnimal][]StatusAnimal{
    StatusDisponivel:   {StatusEmTratamento, StatusReservado, StatusAdotado, StatusForaDoAbrigo},
    StatusEmTratamento: {StatusDisponivel, StatusForaDoAbrigo},
    StatusReservado:    {StatusDisponivel, StatusAdotado},
    StatusAdotado:      {StatusDisponivel, StatusEmTratamento},
    StatusForaDoAbrigo: {StatusDisponivel, StatusEmTratamento},
}
```

Quando o pedido deixou de reservar o animal (D42), a mudança na máquina de estados foi uma palavra: `StatusAdotado` entrou na linha de `StatusDisponivel`. É o ganho do padrão: a regra está num lugar só.

Quem quer mudar um status pergunta à tabela:

```go
novo, err := a.Status.IrPara(domain.StatusForaDoAbrigo)   // reservado → fora: devolve ErrConflito (409)
```

**Por que isso é bom:**
- **Responsabilidade única:** a regra "quem pode ir para onde" fica num lugar só.
- **Aberto/Fechado:** uma regra nova é uma linha na tabela, sem caçar `if status == ...` pelo código.
- **Fácil de testar:** o teste percorre a tabela inteira com 20 casos em milissegundos.

**Cuidado aprendido na prática (erro E11):** a máquina diz o que é *possível*, mas cada operação ainda decide o que *faz sentido* para ela. `fora_do_abrigo → disponivel` é uma transição válida, mas só numa reentrada, nunca na troca manual de status.

*(Quando cada padrão for implementado, esta seção vai ganhar o trecho de código real e a explicação linha a linha.)*

#### Strategy na prática: a triagem (semana 3)

Arquivo: [api/internal/triagem/triagem.go](api/internal/triagem/triagem.go).

**O problema.** Para aprovar uma adoção, o abrigo confere várias coisas sobre o adotante e o animal. Essas regras mudam com o tempo: hoje são quatro, amanhã o abrigo pode querer "gato só para quem não tem cachorro". Sem padrão, tudo viraria um `if` gigante dentro do `Aprovar`:

```go
// ANTES (o que NÃO foi feito): cada regra nova mexe nesta função
func aprovar(ad Adotante, an Animal, devolucoes int) []string {
    var motivos []string
    if ad.StatusTriagem != "aprovado" { motivos = append(motivos, "triagem não aprovada") }
    if ad.Telefone == "" || ad.Cidade == "" { motivos = append(motivos, "cadastro incompleto") }
    if ad.TipoMoradia == "apartamento" && an.Especie == "cao" && !an.Filhote { motivos = append(motivos, "...") }
    if devolucoes >= 2 { motivos = append(motivos, "...") }
    // regra nova? mais um if aqui, e o teste desta função inteira de novo
    return motivos
}
```

**A solução.** Cada regra vira um tipo separado com o mesmo método (a "estratégia"):

```go
type Regra interface {
    Avaliar(c Caso) error          // nil = passou; erro = o motivo da recusa
}

type MoradiaCompativel struct{}
func (MoradiaCompativel) Avaliar(c Caso) error {
    if c.Adotante.TipoMoradia == domain.MoradiaApartamento &&
       c.Animal.Especie == domain.EspecieCao && !c.Animal.Filhote {
        return fmt.Errorf("cão adulto não é indicado para apartamento")
    }
    return nil
}
```

O `Avaliador` só guarda uma lista e roda todas:

```go
func Padrao() *Avaliador {
    return NovoAvaliador(TriagemAprovada{}, CadastroCompleto{}, MoradiaCompativel{}, LimiteDevolucoes{Maximo: 2})
}
```

**Comparação com o slide do xadrez:** a `Peca` tinha uma lista de `MovimentoStrategy`, e a Rainha era "movimento da Torre + movimento do Bispo". Aqui, a política do abrigo é "lista de regras". Mudar a política é trocar a lista em `Padrao()`; o `Avaliador` e o `AdocaoService` não mudam.

**Princípios que aparecem:**
- **Aberto/Fechado:** o teste `TestAvaliador_AceitaRegraNovaSemMudarCodigo` cria uma regra nova *dentro do teste* e o avaliador a usa sem nenhuma mudança.
- **Responsabilidade única:** cada regra tem um motivo para mudar e um teste próprio.
- **Composição em vez de herança:** o avaliador *tem* regras; ninguém herda de ninguém.
- **Segregação de interface:** `Regra` tem um método só.

**Detalhe de projeto:** o avaliador roda **todas** as regras, não para na primeira que recusa. Assim a equipe vê todos os motivos de uma vez em `GET /pedidos/:id/triagem`.

#### Observer na prática: os eventos da adoção (semana 3)

Arquivo: [api/internal/events/events.go](api/internal/events/events.go).

**O problema.** Quando uma adoção é aprovada, recusada ou devolvida, outras coisas precisam acontecer: registrar na auditoria e avisar o adotante. Se o `AdocaoService` chamasse cada uma diretamente, ele precisaria conhecer todas, e um aviso novo (por e-mail, por exemplo) exigiria mudar o service.

**A solução.** O service só **publica** um evento. Quem tem interesse se **inscreve** antes:

```go
// main.go: a inscrição acontece uma vez, na montagem do sistema
eventos := events.NovoPublicador()
eventos.Registrar(events.LogAuditoria{Log: log.Default()})
eventos.Registrar(events.NotificadorAdotante{Log: log.Default()})

// AdocaoService.Aprovar: só publica, sem saber quem ouve
s.publicar(events.AdocaoAprovada, adocao.AnimalID, adocao.AdotanteID, "")
```

No log da API aparece:
```
[auditoria] adocao_aprovada animal=2 adotante=1 em=2026-11-29T18:00:23Z
[aviso ao adotante 1] Seu pedido foi aprovado! O animal 2 é seu.
```

**Decisões (D27):** o evento só é publicado **depois** que a transação deu certo; ninguém é avisado de uma adoção que foi desfeita. Os assinantes rodam na hora (síncronos) e só escrevem no log. O `NotificadorAdotante` não manda e-mail de verdade: para mostrar o padrão, isso basta.

**Comparação com o slide:** o `ObservadorTabuleiro` era avisado a cada jogada sem o tabuleiro saber o que ele fazia com a informação. Aqui é igual.

#### Façade na prática: o `AdocaoService` (semana 3)

Arquivo: [api/internal/service/adocao.go](api/internal/service/adocao.go).

**O problema.** Aprovar um pedido envolve: buscar o pedido, o adotante e o animal; contar devoluções anteriores; rodar a triagem; checar a máquina de estados; achar a entrada aberta; gravar a adoção, o desfecho e o status numa transação; publicar o evento. São 3 repositórios e 2 padrões no meio.

**A solução.** O handler não vê nada disso. Ele chama uma função:

```go
a, err := h.adocao.Aprovar(c.Request.Context(), id)
```

A **Façade** é uma "fachada": uma porta simples para um conjunto complicado. O `AdocaoService` oferece `Solicitar`, `Aprovar`, `Recusar` e `Devolver` e esconde a coordenação de tudo o que está atrás.

**Consequência boa:** a tela do front (semana 4) e os testes usam a mesma porta simples. **Consequência a vigiar:** uma fachada pode virar um "objeto deus" que faz tudo. Por isso o cadastro de adotante ficou num service separado (`AdotanteService`) e as regras de triagem ficaram fora (Strategy).

#### Os padrões trabalhando juntos

```
                 handler.Aprovar
                       │  (só conhece a Façade)
                       ▼
            ┌──────────────────────┐
            │ AdocaoService.Aprovar │  Façade
            └──────────────────────┘
               │        │        │
     Strategy  ▼        ▼ State  ▼  Repository (transação)
      Avaliador     IrPara()    AprovarPedido()
      (4 regras)  disponivel→       │
                    adotado         ▼ deu certo?
                               Publicador.Notificar   Observer
                                 ├─ LogAuditoria
                                 └─ NotificadorAdotante
```

### 5.5 Contêineres e Docker

#### Máquina virtual × contêiner
- **VM:** simula um computador inteiro, com sistema operacional próprio. É pesada e demora para iniciar.
- **Contêiner:** um processo isolado que **compartilha o kernel** do computador. É leve e inicia em segundos.
- **Como o Linux isola um contêiner:** **namespaces** (o processo só vê seus próprios processos, rede, arquivos), **cgroups** (limitam CPU e memória) e **union file systems** (imagem em camadas).

#### Vocabulário do Docker
| Termo | O que é | Analogia |
|---|---|---|
| Dockerfile | Receita para construir uma imagem | Receita de bolo |
| Imagem | Pacote pronto com arquivos e configuração | Bolo congelado |
| Contêiner | Uma imagem rodando | Bolo servido (dá para servir vários do mesmo) |
| Registro | Onde as imagens ficam guardadas | Padaria |
| Volume | Pasta que sobrevive ao contêiner | Geladeira |

#### Multi-stage build
- O Dockerfile tem dois estágios: um com o compilador Go, que gera o executável, e um final só com o executável. A imagem final fica pequena e sem ferramentas que um atacante poderia usar.
- O estágio final usa `FROM scratch`, uma imagem **vazia**, igual aos slides. Isso funciona porque o Go gera um executável que não depende de nada do sistema (`CGO_ENABLED=0`).
- Consequência: a imagem não tem shell, nem `curl`, nem dados de fuso horário. A API grava datas em UTC e embute os dados de fuso no próprio executável (`import _ "time/tzdata"`).

#### Cache de camadas
- Cada instrução do Dockerfile gera uma camada. Se uma camada muda, ela e todas as seguintes são refeitas. Por isso copiamos `go.mod` e baixamos as dependências **antes** de copiar o código: o código muda sempre, as dependências quase nunca.

#### Portas
- `-p 8080:80` significa "porta 8080 do computador → porta 80 do contêiner".
- `EXPOSE` no Dockerfile só **documenta** a porta. Quem publica é o `-p` (ou `ports:` no Compose).

#### Persistência
| Onde o dado fica | Quando some |
|---|---|
| Memória do processo | Quando o processo termina |
| Camada gravável do contêiner | Quando o contêiner é removido |
| Volume Docker | Só quando o volume é apagado |

**Pergunta clássica dos slides:** um volume torna persistente uma lista Go em memória? **Não.** O volume guarda arquivos. Se o dado só existe na memória do programa, ele some quando o programa para. Por isso usamos um banco que grava no volume.

#### Docker Compose
- Um arquivo YAML que descreve vários contêineres (banco, API, front), como se conectam e quais volumes usam. `docker compose up` sobe tudo.
- **Como as tabelas são criadas:** a imagem oficial do Postgres roda os arquivos `.sql` da pasta `/docker-entrypoint-initdb.d` **só na primeira vez**, quando o volume está vazio. Montamos a pasta `db/` ali. Se o `init.sql` mudar, é preciso apagar o volume com `docker compose down -v` para ele rodar de novo.

### 5.6 Integração e entrega contínuas

#### Integração Contínua (CI)
- **O que é:** integrar o código no ramo principal com frequência (pelo menos uma vez por dia), com **build e testes automáticos** a cada integração.
- **Por que importa:** antes, cada pessoa trabalhava semanas em seu ramo e o merge final virava um "merge hell". Os slides resumem: se uma tarefa dói, faça um pouco todo dia.
- **No projeto:** GitHub Actions roda lint, testes, build e testes E2E em todo push.

#### Trunk-Based Development
- Quase todo o desenvolvimento acontece direto no ramo principal (`main`), com commits pequenos. Ramos, quando existem, duram horas, não semanas.

#### Feature flag na prática (semana 3)
- A variável `FEATURE_INDICADORES` liga ou desliga o painel de indicadores.
- Desligada, a rota `/api/indicadores` **nem é registrada** no router: qualquer chamada recebe 404, como se ela não existisse.
  ```go
  if d.FeatureIndicadores {
      api.GET("/indicadores", autenticado, soAdmin, adocaoH.Indicadores)
  }
  ```
- O `GET /api/health` conta ao front o que está ligado (`"recursos":{"indicadores":true}`). O front lê isso ao abrir ([web/src/sessao.jsx](web/src/sessao.jsx)) e só mostra os indicadores no painel do admin se a flag estiver ligada.
- O teste `TestIndicadores_FeatureFlagDesligada` monta o router com a flag desligada e confere o 404.

#### Deployment Contínuo (CD)
- O passo seguinte: o que passa no CI vai direto para produção. Como este sistema não vai para produção, o projeto não implementa CD; basta saber explicar o conceito.

#### Feature flags
- **Problema:** com CD e trunk-based, código incompleto chega a `main`. Como não mostrar ao usuário?
- **Solução:** um "interruptor". No projeto, a variável de ambiente `FEATURE_INDICADORES`. Desligada, a rota `/indicadores` e a tela do painel não aparecem. O código existe, mas fica escondido até estar pronto.

### 5.7 Testes

#### Conceitos básicos
- **Defeito (bug):** código que não segue a especificação. **Falha:** o resultado errado que aparece quando esse código roda.
- *"Testes mostram a presença de bugs, não a sua ausência."* (Dijkstra)

#### Pirâmide de testes
```
        /\        E2E / sistema: poucos, lentos, testam tudo junto pela interface
       /  \
      /----\      Integração: testam partes juntas, com banco real
     /      \
    /--------\    Unidade: muitos, rápidos, testam uma peça isolada
```
- **Por que não só E2E?** São lentos, difíceis de manter, mais sujeitos a falhas aleatórias, e quando falham não dizem onde está o problema.

#### Padrão AAA
```go
func TestPedidoParaAnimalIndisponivel(t *testing.T) {
    // Arrange: prepara o cenário
    animal := Animal{Status: Reservado}
    // Act: executa o que está sendo testado
    _, err := servico.Solicitar(adotante, animal)
    // Assert: verifica o resultado
    assert.ErrorIs(t, err, ErrAnimalIndisponivel)
}
```

#### Princípios FIRST
| Letra | Significa |
|---|---|
| **F**ast | Rápido |
| **I**ndependent | Não depende da ordem nem de outro teste |
| **R**epeatable | Mesmo resultado toda vez (não é *flaky*) |
| **S**elf-checking | Diz sozinho se passou ou falhou |
| **T**imely | Escrito cedo, junto com o código |

#### Testes flaky
- Testes que às vezes passam e às vezes falham sem o código mudar. A causa mais comum é concorrência e espera por tempo fixo (`sleep`). No projeto: nada de `sleep`, relógio injetado nos testes de data, banco limpo a cada teste.

#### Mocks
- **O que é:** um objeto falso que imita um real, só que mais simples. Usado quando o real é lento ou difícil de controlar (um banco, um serviço externo).
- **No projeto:** repositórios em memória no lugar do Postgres nos testes de unidade.
- **Por que funciona:** como o service depende de uma interface (princípio D), dá para entregar a ele tanto o real quanto o mock.

#### TDD (Desenvolvimento Dirigido por Testes)
- Ciclo: 🔴 **vermelho** (escreve o teste, ele falha) → 🟢 **verde** (escreve o mínimo para passar) → 🟡 **refatorar** (melhora o código mantendo o teste verde).
- **Benefícios:** ninguém esquece de testar, o código nasce testável, e o desenvolvedor vira o primeiro usuário do próprio código.
- **No projeto:** usado nas regras de negócio centrais.

#### TDD de verdade: a máquina de estados (semana 2)

**🔴 Vermelho.** Primeiro foi escrito [status_test.go](api/internal/domain/status_test.go), com as 11 transições permitidas e 9 proibidas, *antes* de existir qualquer código de status. Rodando o teste:
```
internal\domain\status_test.go:11:35: undefined: StatusAnimal
internal\domain\status_test.go:12:4: undefined: StatusDisponivel
FAIL    adocao/internal/domain [build failed]
```
Em Go, "vermelho" muitas vezes é isso: o teste nem compila, porque o que ele usa ainda não existe. Conta como falha, e é o ponto de partida certo.

**🟢 Verde.** Depois foi escrito [status.go](api/internal/domain/status.go), com a tabela de transições e as funções `PodeIrPara`, `IrPara`, `NoAbrigo` e `StatusInicial`. Rodando de novo: `ok adocao/internal/domain`, com os 6 testes e 20 subcasos passando.

**🟡 Refatorar.** Nesta rodada, nada precisou mudar: o código já reaproveitava o ajudante `valido` dos enums e a tabela estava legível. Refatorar não é obrigatório em todo ciclo. É uma pausa para perguntar "dá para melhorar?", e às vezes a resposta é não.

**O que o TDD trouxe aqui:** escrever os casos proibidos antes obrigou a pensar em perguntas como "um animal reservado pode ir para tratamento?". A resposta (não, porque há um pedido em aberto) virou regra antes de virar código.

**Quando a regra mudou (D42):** o caso `disponivel → adotado` saiu da lista de proibidas ("adoção sempre passa por um pedido") e foi para a de permitidas ("pedido aprovado"). O teste mudou junto com a regra, antes do código, e a contagem continua em 20 subcasos.

#### TDD de novo: a triagem e o fluxo de adoção (semana 3)

**Triagem.** 🔴 Primeiro veio [triagem_test.go](api/internal/triagem/triagem_test.go): 10 casos para as regras isoladas e 4 testes para o avaliador. Resultado:
```
internal\triagem\triagem_test.go:26:10: undefined: Regra
internal\triagem\triagem_test.go:27:17: undefined: Caso
FAIL    adocao/internal/triagem [build failed]
```
🟢 Depois, [triagem.go](api/internal/triagem/triagem.go): todos os testes passaram.

🟡 **Desta vez a refatoração aconteceu.** A mensagem da regra de devoluções dizia "limite: 1" quando a configuração era `Maximo: 2`. Era confuso, mas nenhum teste checava o texto. A mensagem foi reescrita ("a partir de 2, a adoção precisa de conversa com a equipe") e os testes continuaram verdes. Isso é refatorar: melhorar sem mudar o comportamento, com os testes garantindo que nada quebrou.

**AdocaoService.** 🔴 Os 18 testes de [adocao_test.go](api/internal/service/adocao_test.go) foram escritos antes do service (`undefined: AdotanteService`). 🟢 O service passou em todos já na primeira execução. Escrever os testes antes obrigou a decidir, antes de programar, perguntas como "um adotante com triagem pendente pode *pedir*?" (pode; só a *aprovação* exige triagem aprovada, D24).

#### Cobertura mostrando o que falta
Depois de tudo verde, o relatório de cobertura (`go tool cover "-func=coverage.out"`) mostrou `RecusarPedido` do Postgres com **0%**. A recusa estava testada só com o repositório em memória. Como ela é uma transação real (pedido → recusado e animal → disponível), entrou o teste de integração `TestRecusarPostgres_DevolveAnimalEGuardaMotivo` (hoje `TestRecusarPostgres_GuardaMotivoEAnimalSegueDisponivel`, depois da D42). É para isso que a cobertura serve: não como nota, mas como mapa do que ninguém testou.

#### Testes que acharam bugs (semana 2)

Os testes de unidade do `AnimalService` falharam na primeira execução, e por bons motivos: acharam dois bugs reais no código, não no teste. Veja os erros E10 e E11. É o argumento mais forte a favor de testes: eles pegaram problemas que, sem eles, só apareceriam na demonstração ou nunca.

#### Cobertura
- **Cobertura de comandos:** % das linhas executadas pelos testes.
- **Cobertura de branches:** % dos caminhos de cada `if` (verdadeiro e falso) executados.
- **Por que olhar branches:** uma função `if preco > 1000 { desconto = 0.1 }` testada só com 1500 tem 100% de comandos, mas 50% de branches. O caso `preco <= 1000`, onde estava o bug, nunca foi testado.
- **Meta do projeto:** ≥ 60% de comandos, o mínimo citado nos slides (que também mostram 78% como mediana do Google). O CI falha abaixo disso.
- **Cuidado:** 100% de cobertura **não** significa ausência de bugs.

#### Testes que conferem o banco de verdade

Alguns testes de integração da semana 2 só fazem sentido com o Postgres real:

| Teste | O que prova |
|---|---|
| `TestAnimalPostgres_MudarStatusEhCompareAndSet` | Se duas operações leem o mesmo status, a segunda é recusada em vez de sobrescrever (seção 5.8) |
| `TestAnimalPostgres_DesfechoEmTransacao` | Se a mudança de status falha, o desfecho gravado logo antes é desfeito (rollback) |
| `TestBanco_RecusaCEPInvalidoMesmoSemPassarPeloService` | O `CHECK` e o `NOT NULL` do banco barram dados ruins mesmo que o código esqueça de validar |
| `TestFluxoDoAnimal` | A vida inteira de um animal pela API: chega ferido, é vacinado e castrado, recupera, é transferido, volta |

Na semana 3 entraram mais quatro:

| Teste | O que prova |
|---|---|
| `TestPedidoPostgres_IndiceUnicoPorAdotanteEAnimal` | Dois adotantes podem pedir o mesmo animal, mas o índice único parcial impede o mesmo adotante de pedir o mesmo animal duas vezes (RN07, D42) |
| `TestAprovarPostgres_RecusaOsOutrosPedidosDoAnimal` | Aprovar um pedido recusa, na mesma transação, os outros pedidos em análise daquele animal, e não mexe nos de outros animais (RN08, D42) |
| `TestAprovarPostgres_EmTransacao` | Se o desfecho falha no meio da aprovação, o pedido continua `em_analise` e nenhuma adoção é gravada |
| `TestAdotantePostgres_SalvarAtualizaEProtegeCPF` | O `ON CONFLICT` atualiza em vez de duplicar, e o `UNIQUE` do CPF vira 409 |
| `TestFluxoDeAdocao` | Entrada → pedido → aprovação → devolução → reentrada, e os quatro indicadores calculados pelo SQL com valores conferidos à mão |

O repositório em memória não consegue provar nada disso, porque não tem transações nem restrições. É por isso que a pirâmide precisa das duas camadas.

#### Os três níveis no projeto
| Nível | O que testa | Ferramenta | Quantidade |
|---|---|---|---|
| Unidade | Máquina de estados, triagem, `AdocaoService`, JWT e senha, com repositórios falsos | `testing` + `testify` | Muitos |
| Integração | As rotas da API de verdade, com middlewares e Postgres real | `httptest` + Postgres do Compose (ou do CI) | Um conjunto por endpoint |
| Sistema (E2E) | O navegador clicando nas telas | Cypress | Quatro cenários: adoção, devolução, acesso negado, sessão |

#### Testes E2E com Cypress na prática (semana 4)
- **O que o Cypress faz:** abre um navegador de verdade, visita as páginas, clica, digita e confere o que aparece. Ele não sabe nada do código: testa o sistema como um usuário.
- **Seletores `data-cy`**, como nos slides. O teste procura `[data-cy=btn-adotar]`, não `.botao.primario` nem "o terceiro botão". Assim, mudar o visual não quebra o teste; só tirar o atributo quebra, e aí é de propósito.
  ```jsx
  <button onClick={pedir} data-cy="btn-adotar">Quero adotar</button>
  ```
  ```js
  cy.contains('[data-cy=card-animal]', nomeAnimal).find('[data-cy=btn-adotar]').click()
  cy.get('[data-cy=mensagem]').should('contain', 'Pedido enviado')
  ```
- **Os cenários** ([web/cypress/e2e/](web/cypress/e2e/)):

| Arquivo | O que faz pela tela | O que prova |
|---|---|---|
| `adocao.cy.js` | Funcionário cadastra um gato (primeiro sem condição de saúde: a API recusa), adotante cria conta e preenche o cadastro, pede o gato, funcionário vê a triagem recusar, aprova a triagem, aprova o pedido | O fluxo principal inteiro, e que o erro da API (RN01) aparece na tela |
| `devolucao.cy.js` | Prepara uma adoção **pela API** e então registra a devolução **pela tela** (primeiro sem motivo: a API recusa) | Devolução com motivo, animal de volta a "Disponível", 2 entradas na ficha, de volta ao catálogo |
| `autorizacao.cy.js` | Visitante abre página protegida; adotante abre página da equipe; adotante chama a API direto | A tela redireciona **e** a API responde 401/403 mesmo pulando a tela |
| `sessao.cy.js` | Senha errada; sair; abrir o login já logado; token vencido; criar conta a partir de um animal | Cada situação mostra o aviso certo e leva à página certa (E19, E20) |

- **Regras contra testes flaky** usadas aqui:
  1. **Nenhuma espera fixa.** Nada de `cy.wait(2000)`. O `should` do Cypress tenta de novo sozinho por até 4 segundos, até a condição valer.
  2. **Dados únicos por execução.** Cada teste cria seu animal (`Bidu 1732912345`) e seu e-mail com um número baseado na hora (`unico()`). Rodar duas vezes seguidas não esbarra no "e-mail já cadastrado". O CPF é gerado com dígitos verificadores válidos (`gerarCPF()`).
  3. **Preparar pela API, testar pela tela.** O cenário de devolução não clica em 15 telas para chegar numa adoção: monta tudo com `cy.request` em milissegundos e só usa a tela para o que está sendo testado.
  4. **Login pela tela só onde importa.** O comando `cy.entrar` ([web/cypress/support/e2e.js](web/cypress/support/e2e.js)) preenche o formulário; `cy.tokenDe` pega um token direto da API para os preparos.
- **Onde roda:** num contêiner com a imagem oficial `cypress/included` (que já traz o Cypress e o navegador), na mesma rede do Compose. Por isso a `baseUrl` é `http://web`: é o nome do serviço do front dentro da rede.
- **Vídeo:** cada execução grava um vídeo em `web/cypress/videos/`. O CI guarda esses vídeos como artefato, e eles servem na apresentação (critério "CI e testes").

#### Técnicas de teste usadas na semana 1

**Testes de tabela (*table-driven tests*).** Em Go é comum listar vários casos numa tabela e rodar o mesmo teste para cada um. Cada linha vira um subteste com nome próprio (`t.Run`), e o relatório mostra exatamente qual caso falhou.
```go
casos := []struct{ nome, email, senha string }{
    {"e-mail inexistente", "ninguem@teste.com", "senha-segura"},
    {"senha errada", "ana@teste.com", "senha-errada"},
    {"conta inativa", "inativo@teste.com", "senha-segura"},
}
for _, c := range casos {
    t.Run(c.nome, func(t *testing.T) {
        _, err := svc.Login(ctx, c.email, c.senha)
        assert.ErrorIs(t, err, domain.ErrCredenciaisInvalidas)
    })
}
```
É a exceção à regra "um assert por teste" que os slides mostram com `Strings.repeat`: a mesma verificação aplicada a várias entradas.

**Relógio injetável.** O JWT expira em 1 hora e o limite de login dura 1 minuto. Esperar esse tempo deixaria o teste lento, e usar `time.Sleep` o deixaria *flaky*. A solução foi guardar a função que dá a hora atual num campo (`agora func() time.Time`). Em produção ela é `time.Now`; no teste, trocamos por um relógio falso que avançamos à vontade:
```go
tokens.agora = func() time.Time { return time.Now().Add(2 * time.Hour) }
_, err := tokens.Validar(token)   // o token "envelheceu" 2 horas em zero segundos
```

**Mock manual.** `UsuarioMemoria` ([api/internal/repository/usuario_memoria.go](api/internal/repository/usuario_memoria.go)) cumpre o mesmo contrato `UsuarioRepository` que o Postgres, mas guarda tudo num mapa. É o equivalente ao `MockBookService` dos slides.

**`httptest`.** Simula requisições HTTP sem abrir porta nenhuma. O teste monta o router inteiro, com os middlewares, e chama `router.ServeHTTP(w, req)`. Assim dá para testar 401, 403 e 429 em milissegundos.

**`TestMain`.** Função especial que roda uma vez antes de todos os testes de um pacote. Usamos para baixar o custo do bcrypt (de 12 para 4) e deixar a suíte rápida, e para preparar o banco no teste de integração.

**Teste de integração protegido.** O teste de integração apaga o banco que recebe. Por isso ele:
1. só roda se a variável `TEST_DATABASE_URL` existir (senão, `t.Skip`);
2. se recusa a rodar se o nome do banco não terminar em `_teste`;
3. aplica o mesmo `db/init.sql` usado pelo Docker, o que também testa o arquivo de esquema;
4. limpa as tabelas (`TRUNCATE`) antes de cada teste, para que eles sejam independentes.

**Cobertura de vários pacotes (`-coverpkg`).** Por padrão, o Go mede a cobertura de cada pacote só pelos testes daquele pacote. Mas os testes do router também exercitam os middlewares e o service. Com `-coverpkg=./internal/...`, toda linha executada por qualquer teste conta, e o número final reflete o que de fato foi testado.

#### Testabilidade
- Código fácil de testar é código com dependências trocáveis e responsabilidades separadas. Os princípios de projeto (5.3) e a testabilidade andam juntos.

### 5.8 Banco de dados: transações e concorrência

#### Transação
- **O que é:** um grupo de comandos SQL que acontece **por inteiro ou não acontece**. Começa com `BEGIN`, termina com `COMMIT` (confirma tudo) ou `ROLLBACK` (desfaz tudo).
- **Por que importa:** registrar um desfecho são dois comandos: `INSERT` no desfecho e `UPDATE` no status do animal. Se o segundo falhar e o primeiro ficar, o banco passa a dizer que o animal morreu enquanto ele continua "disponível" no catálogo.
- **No projeto:** a função `emTransacao` em [animal_postgres.go](api/internal/repository/animal_postgres.go):
  ```go
  func (r *AnimalPostgres) emTransacao(ctx context.Context, fn func(tx *sql.Tx) error) error {
      tx, err := r.db.BeginTx(ctx, nil)
      if err != nil { return err }
      if err := fn(tx); err != nil {
          _ = tx.Rollback()       // algo deu errado: desfaz tudo
          return err
      }
      return tx.Commit()          // tudo certo: confirma
  }
  ```
  Usada em: cadastrar animal + primeira entrada, reentrada + status, desfecho + status, castração + animal castrado.

#### Condição de corrida e compare-and-set
- **O problema (condição de corrida):** dois funcionários abrem o mesmo animal ao mesmo tempo. Os dois leem "disponível". Um registra uma transferência; o outro, um segundos depois, coloca o animal em tratamento. Sem cuidado, o segundo **sobrescreve** o primeiro e o animal transferido aparece "em tratamento".
- **A solução (compare-and-set, ou concorrência otimista):** a mudança de status diz de qual status está saindo:
  ```sql
  UPDATE animal SET status = 'em_tratamento' WHERE id = 7 AND status = 'disponivel'
  ```
  Se outro já mudou o status, o `WHERE` não encontra a linha, o comando altera 0 linhas e a API responde 409 com "o status do animal mudou enquanto a operação acontecia; recarregue e tente de novo".
- **Por que "otimista":** não trava nada antes; parte do princípio de que o conflito é raro e só confere na hora de gravar. A alternativa "pessimista" seria travar a linha (`SELECT ... FOR UPDATE`) enquanto se trabalha nela.

#### Mudando um banco que já existe
- O `init.sql` só roda com o volume vazio. Na semana 2 foi preciso acrescentar `fora_do_abrigo` ao tipo `status_animal` de um banco que já existia.
- **Opção 1:** `docker compose down -v` e subir de novo. Funciona, mas **apaga todos os dados**.
- **Opção 2 (a usada):** aplicar só a mudança no banco que está rodando:
  ```powershell
  docker compose exec -T db psql -U adocao -d adocao -c "ALTER TYPE status_animal ADD VALUE IF NOT EXISTS 'fora_do_abrigo'"
  ```
  E também mudar o `init.sql`, para que instalações novas já nasçam com o valor.
- **Lição:** é exatamente esse trabalho, repetido a cada mudança e em cada máquina, que as ferramentas de migração (como `golang-migrate`) automatizam. Num projeto pequeno, fazer à mão é aceitável; num projeto com equipe e produção, não.

#### SQL novo da semana 3

| Recurso | Para que | Onde |
|---|---|---|
| `INSERT ... ON CONFLICT (usuario_id) DO UPDATE` | "Upsert": cria se não existe, atualiza se já existe. Um adotante tem um cadastro só | `SalvarAdotante` |
| Índice único **parcial** (`... WHERE status = 'em_analise'`) | Unicidade só para parte das linhas: um pedido *em análise* por adotante e animal, mas vários recusados (D42) | `init.sql` |
| `count(*) FILTER (WHERE d.tipo = 'adocao')` | Contar só as linhas que passam na condição, na mesma consulta | Indicadores |
| `EXTRACT(EPOCH FROM fim - inicio) / 86400` | Diferença entre datas em dias (EPOCH dá segundos; um dia tem 86.400) | Tempo até a adoção |
| `count(*) - count(DISTINCT animal_id)` | Total de entradas menos a primeira de cada animal = reentradas | Taxa de reentrada |
| `COALESCE(valor, 0)` | Trocar `NULL` por 0 (a média de nada é `NULL`) | Indicadores |

**Divisão por zero:** com o banco vazio, "adoções ÷ entradas encerradas" seria 0 ÷ 0. A função `dividir` devolve 0 nesse caso, e o teste `TestIndicadores_BancoVazioNaoDividePorZero` garante isso.

### 5.9 Recursos de Go usados na semana 2

#### PATCH com ponteiros
- **Problema:** num `PATCH`, o cliente manda só o que quer mudar. Como diferenciar "não mandou o campo" de "mandou vazio" ou "mandou `false`"?
- **Solução:** campos ponteiro. `*string` vale `nil` quando o campo não veio no JSON, e aponta para `""` quando veio vazio.
  ```go
  type alteracaoAnimalRequest struct {
      Nome    *string `json:"nome"`     // nil = não mexer
      Filhote *bool   `json:"filhote"`  // nil = não mexer; false = mudar para false
  }
  ```
- O mesmo truque aparece no cadastro: `NascimentoEstimado *bool` com `binding:"required"` exige que o campo venha, mesmo que seja `false`.

#### Funções genéricas
- Desde a versão 1.18, Go aceita funções que funcionam com qualquer tipo, marcado entre colchetes:
  ```go
  func aplicar[T any](destino *T, novo *T) {
      if novo != nil { *destino = *novo }
  }
  aplicar(&a.Nome, alt.Nome)        // T = string
  aplicar(&a.Filhote, alt.Filhote)  // T = bool
  ```
- Evitou escrever onze `if alt.X != nil { a.X = *alt.X }`, um para cada campo.

#### Tipo próprio que sabe se converter
- `domain.Data` guarda uma data sem hora. Ele implementa quatro métodos que o Go procura sozinho:
  - `MarshalJSON` / `UnmarshalJSON`: como virar e sair do JSON (`"2024-03-01"` em vez de `"2024-03-01T00:00:00Z"`).
  - `Scan` / `Value`: como ler e gravar no banco (data vazia vira `NULL`).
- É o **polimorfismo por interface** do Go: quem implementa os métodos de uma interface passa a "ser" daquele tipo, sem precisar declarar nada.

### 5.10 Front-end com React

O front é uma **SPA** (*Single Page Application*): o navegador baixa uma página só (`index.html`) e um arquivo JavaScript. A partir daí, trocar de tela não recarrega nada; o JavaScript redesenha a parte que mudou e busca dados na API com `fetch`.

#### Componente
- **O que é:** uma função que recebe dados e devolve o pedaço de tela correspondente, escrito em **JSX** (HTML dentro do JavaScript).
  ```jsx
  function Selo({ status }) {
    return <span className={`selo selo-${status}`}>{STATUS_ANIMAL[status]}</span>
  }
  // uso: <Selo status="disponivel" />  →  <span class="selo selo-disponivel">Disponível</span>
  ```
- **Por que importa:** a tela é montada como um Lego de peças pequenas e reaproveitáveis. `Selo`, `Mensagem` e `FotoAnimal` ([web/src/componentes/Comuns.jsx](web/src/componentes/Comuns.jsx)) aparecem em várias páginas.
- Arquivos com JSX terminam em `.jsx` (veja o erro E14).

#### Estado (`useState`)
- **O que é:** um valor que o componente lembra entre um desenho e outro. Quando muda, o React desenha o componente de novo.
  ```jsx
  const [email, setEmail] = useState('')
  <input value={email} onChange={(e) => setEmail(e.target.value)} />
  ```
- **Por que importa:** é a regra central do React: **a tela é função do estado**. Ninguém mexe no HTML à mão; muda-se o estado e a tela acompanha.

#### Efeito (`useEffect`) e buscar dados
- **O que é:** código que roda *depois* de desenhar, para coisas "de fora" como chamar a API.
- No projeto, o padrão se repete tanto que virou um *hook* próprio, `useCarregar`: chama a API, guarda o resultado e o erro, e oferece `recarregar()` para depois de uma ação (ex.: aprovar um pedido e atualizar a lista).
  ```jsx
  const { dados: pedidos, recarregar } = useCarregar(() => api('/pedidos?status=em_analise'), [])
  ```
- **Hook** é o nome das funções do React que começam com `use`. Um hook próprio é só uma função que usa outros hooks.

#### Contexto: a sessão disponível em qualquer tela
- **Problema:** o menu, as rotas protegidas e várias páginas precisam saber quem está logado. Passar isso de componente em componente seria cansativo.
- **Solução:** um **contexto** ([web/src/sessao.jsx](web/src/sessao.jsx)). O `SessaoProvider` envolve o app inteiro; qualquer componente chama `useSessao()` e recebe `usuario`, `papel`, `entrar`, `sair` e os `recursos` ligados.

#### Rotas no navegador (React Router)
- Cada endereço (`/`, `/login`, `/abrigo/pedidos`...) corresponde a um componente de página ([web/src/App.jsx](web/src/App.jsx)).
- **Rota protegida:** o componente `Protegida` olha a sessão antes de mostrar a página.
  ```jsx
  if (!usuario) return <Navigate to="/login" />                  // visitante → login
  if (!papeis.includes(usuario.papel)) return <Navigate to="/" state={{ aviso: 'Você não tem acesso a essa página.' }} />
  return children
  ```
- **Atenção:** isso **só esconde**. O código do front está no navegador do usuário, e qualquer pessoa pode alterá-lo ou chamar a API direto. Quem garante a permissão é a API, com 401 e 403 em cada rota (D37). O teste `autorizacao.cy.js` prova as duas coisas.

#### Um único ponto de contato com a API
- [web/src/api.js](web/src/api.js) é o **único** arquivo que chama `fetch`. Ele:
  1. põe `Authorization: Bearer <token>` em toda requisição;
  2. transforma `{"erro": "..."}` da API numa exceção com a mensagem, que a tela mostra como está (a mensagem "a condição de saúde é obrigatória" vem do service em Go);
  3. em **401 com sessão aberta** (token vencido ou conta desativada), dispara o evento `sessao-expirada`. O `SessaoProvider` ouve, encerra a sessão e mostra o aviso; a rota protegida manda para o login guardando o caminho, e depois de entrar a pessoa volta para onde estava;
  4. sem conexão, troca o "Failed to fetch" do navegador por uma mensagem que a pessoa entende.
- **Por que importa:** se a forma de autenticar mudar, muda-se um arquivo. É o mesmo raciocínio do Repository no backend.
- **Validação:** o front não repete as regras de negócio. Ele envia, e a API responde com o erro certo. Assim não existem duas versões da mesma regra para manter (e a da API seria a única que vale, de qualquer jeito).

#### Painel lateral (gaveta) com os detalhes do animal
- **O que é:** ao clicar num cartão do catálogo, um painel desliza da direita com todos os dados do animal e o botão "Quero adotar" no fim. O catálogo continua por trás, escurecido. Em inglês, esse componente é chamado de *drawer* (gaveta).
- **Como funciona:** qual animal está aberto fica no endereço (`/?animal=3`, lido com `useSearchParams`). Se há um animal no endereço, o componente [PainelAnimal](web/src/componentes/PainelAnimal.jsx) é desenhado; senão, não. Com isso o link pode ser compartilhado e o "voltar" do navegador fecha o painel.
- **Não precisa de outra chamada à API:** a lista do catálogo já trouxe todos os campos de cada animal. O painel só mostra o que já está na memória.
- **Cuidados de acessibilidade**, que qualquer janela por cima da página precisa:
  - o cartão inteiro é um `<button>`, então funciona com Tab + Enter, não só com o mouse;
  - o painel é um `<dialog>` do próprio navegador, aberto com `showModal()`. Ele avisa o leitor de tela que abriu uma janela, prende o Tab dentro dela e, ao fechar, devolve o foco ao cartão que foi clicado;
  - a tecla **Esc** fecha; clicar fora (no fundo escuro) fecha;
  - o mesmo componente ([Dialogo.jsx](web/src/componentes/Dialogo.jsx)) serve para todos os formulários da equipe. Neles, clicar fora não fecha, para não perder o que foi digitado;
  - quem pediu ao sistema operacional "menos animação" não vê o deslizar (`prefers-reduced-motion`).
- **Erros:** se a API recusar o pedido (ex.: o animal acabou de ser adotado), a mensagem aparece dentro do próprio painel, onde a pessoa está olhando. No sucesso, o painel fecha, o aviso aparece no rodapé da janela e o cartão ganha a etiqueta "Pedido enviado".

#### Fallback da SPA
- Se você abre `http://localhost:3000/abrigo/pedidos` direto, o nginx procuraria um arquivo `abrigo/pedidos` e daria 404. Esse arquivo não existe: a rota é do React.
- Solução no `nginx.conf`: `try_files $uri /index.html;`. Se o arquivo existe (um `.js`, um `.css`), entrega; senão, entrega o `index.html` e o React Router escolhe a tela.

#### Front e API na mesma origem
- O navegador fala só com `localhost:3000`. Tudo que começa com `/api/` o nginx repassa para o contêiner da API (`proxy_pass http://api:8080`).
- **Vantagem:** para o navegador, front e API são o mesmo site. Não há chamada entre origens, então o CORS nem entra em jogo (D30).
- **Em desenvolvimento** (`npm run dev`), o Vite faz o mesmo papel: o `vite.config.js` repassa `/api` para `localhost:8080`.

#### Build e imagem do front
- `npm run build` transforma os `.jsx` em arquivos `.js` e `.css` comuns e compactados, na pasta `dist/`.
- O [web/Dockerfile](web/Dockerfile) é multi-stage, como o da API: o estágio `node:24-alpine` roda `npm ci` e `npm run build`; o estágio final `nginx:1.28-alpine` recebe só a pasta `dist/` e o `nginx.conf`. O Node, o `node_modules` e o código-fonte ficam para trás.
- `npm ci` (e não `npm install`) instala **exatamente** as versões do `package-lock.json`. O mesmo build hoje e daqui a um mês.

---

## 6. Decisões de projeto

Cada decisão tem o **contexto**, a **escolha**, as **alternativas** consideradas e o **motivo**. Esse formato se chama ADR (*Architecture Decision Record*).

### D01: Go + Gin para a API
- **Contexto:** precisava escolher a linguagem da API.
- **Escolha:** Go com Gin.
- **Alternativas:** Python (FastAPI), Node (Express), Java (Spring).
- **Motivo:** o tutorial do professor usa Go + Gin + JWT. Reaproveitar o material reduz risco e mostra ligação com a disciplina. Go também gera um executável único, ótimo para Docker.

### D02: PostgreSQL como banco
- **Contexto:** os dados precisam sobreviver a reinícios, e há relações entre entidades (animal → entradas → desfecho).
- **Escolha:** PostgreSQL em contêiner com volume.
- **Alternativas:** SQLite (simples, mas fraco com acessos concorrentes), MongoDB (sem chaves estrangeiras nativas).
- **Motivo:** chaves estrangeiras, transações e enums ajudam a garantir as regras de negócio no próprio banco.

### D03: Animal e entrada como tabelas separadas
- **Contexto:** o documento de requisitos mostra que 7,4% das entradas de cães são reentradas.
- **Escolha:** relação 1:N entre animal e entrada.
- **Motivo:** permite contar reentradas e ligar cada devolução à reentrada que ela gerou.

### D04: Três papéis de usuário
- **Contexto:** o tutorial tinha dois papéis (`user` e `admin`).
- **Escolha:** `adotante`, `funcionario` e `admin`.
- **Motivo:** o abrigo tem três tipos de pessoa com permissões bem diferentes. Dois papéis não bastariam.

### D05: Validação dividida entre formato e regra
- **Escolha:** formato (campo obrigatório, tipo) no handler, com 400. Regra de negócio no service, com 422 ou 409.
- **Motivo:** separa "a requisição está malformada" de "a requisição está bem formada, mas viola uma regra". O cliente sabe o que corrigir.

### D06: Cada padrão precisa de um problema real
- **Contexto:** o critério de padrões vale 10% e é tentador usar todos.
- **Escolha:** cinco padrões: Strategy, State, Observer, Façade e Repository com injeção de dependência. (A primeira versão do plano tinha oito; veja D09.)
- **Motivo:** o próprio material avisa que padrão sem problema só aumenta a complexidade. Cinco padrões bem explicados valem mais que oito forçados.

### D07: React + Vite no front e Cypress nos testes E2E
- **Motivo:** Cypress com seletores `data-cy` é exatamente o que os slides de testes mostram. React é o front mais comum para usar com Cypress. Em JavaScript, sem TypeScript, para manter simples.

### D08: Imagem final `scratch`, como nos slides
- **Contexto:** os slides usam `FROM scratch` (imagem vazia). A primeira versão do plano trocava por `distroless`, que já traz fuso horário e certificados.
- **Escolha:** `scratch`.
- **Motivo:** fica idêntico ao material da aula, o que facilita mostrar a ligação com a disciplina. O único dado que faltaria, o fuso horário, é embutido no executável com `import _ "time/tzdata"`. Certificados HTTPS não são necessários porque a API não chama serviços externos.

### D09: Versão enxuta do plano, com segurança mantida
- **Contexto:** o sistema é de uma disciplina de graduação e só será demonstrado em sala. A primeira versão do plano tinha rigor de produção.
- **Escolha:** cortar o que dá trabalho sem render nota e manter a segurança básica bem feita.
- **O que mudou:**

  | Antes | Depois | Por quê |
  |---|---|---|
  | ~30 endpoints | ~25 | Saíram `PUT`, `DELETE` de animal e cancelamento de pedido, que ninguém pediu |
  | Upload de fotos | Campo com a URL da foto | Atende "fotos do animal" sem lidar com arquivos |
  | `golang-migrate` | `init.sql` rodado pelo Postgres | Uma ferramenta a menos |
  | 8 padrões | 5 padrões | Ver D06 |
  | testcontainers, testes de componente no front, cobertura de 70% | `httptest` com o Postgres do Compose, 3 cenários Cypress, cobertura de 60% | Cobre os três níveis da pirâmide com menos peças |
  | 6 jobs de CI e publicação de imagens | 3 jobs (backend, frontend, E2E) | Mesmo efeito para a nota |
  | Swagger gerado no código | `docs/api.md` com `curl`, como nos slides | Menos configuração |
  | Importação da base de Austin | Removida; um `seed.sql` alimenta a demo | Era opcional na especificação |
  | 12 telas em TypeScript | 7 telas em JavaScript | Menos código, mesmas funções |
  | 6 indicadores com filtros | 4 indicadores | Ficam os pedidos pela especificação |
  | 7 semanas | 4 semanas | Consequência dos cortes |

- **O que não mudou:** a segurança. Continuam bcrypt, JWT bem validado, três papéis, regra de dono, mensagem de erro genérica, limite de login, CORS restrito, segredos em variáveis de ambiente e todos os testes de segurança. Também ficaram todas as regras de negócio da especificação.

### D10: IDs inteiros em vez de UUID
- **Escolha:** chaves primárias `SERIAL` (1, 2, 3...).
- **Motivo:** mais fáceis de ler e digitar na demo (`/animais/3` em vez de um código de 36 caracteres). Em produção, UUID esconde quantos registros existem, mas aqui isso não importa. A regra de dono garante que trocar o número na URL não dá acesso ao que é de outro.

### D11: O admin inicial é criado pela API, não pelo `seed.sql`
- **Contexto:** o plano dizia que a senha do admin vem da variável `ADMIN_PASSWORD`. Só que um arquivo `.sql` não lê variáveis de ambiente, e a senha precisa virar hash bcrypt, que o SQL puro não sabe gerar.
- **Escolha:** ao subir, a API chama `GarantirAdmin`. Se não existir nenhum admin, ela cria um com `ADMIN_EMAIL` e `ADMIN_PASSWORD`, já com o hash.
- **Motivo:** a senha nunca fica escrita em arquivo versionado, e o hash é gerado pelo mesmo código do cadastro normal.

### D12: Banco separado para os testes de integração
- **Escolha:** o arquivo `db/banco-teste.sql` cria o banco `adocao_teste` dentro do mesmo contêiner Postgres. Os testes só aceitam bancos cujo nome termina em `_teste`.
- **Motivo:** os testes apagam e recriam as tabelas. Rodando no banco da demo, apagariam os dados da apresentação.

### D13: Custo do bcrypt configurável para os testes
- **Escolha:** `auth.CustoBcrypt` é uma variável (12 por padrão). O `TestMain` de cada pacote de teste baixa para `bcrypt.MinCost` (4).
- **Motivo:** com custo 12, cada senha leva cerca de 0,25 s, e a suíte faz dezenas de hashes. Com custo 4 os testes continuam verificando o mesmo comportamento, só que em milissegundos (o "F" de FIRST).
- **Custo da escolha:** é uma variável global que pode ser alterada. Aceitamos porque só os testes mexem nela.

### D14: Banco publicado na porta 5440 do computador
- **Contexto:** veja o erro E04.
- **Escolha:** `127.0.0.1:5440:5432` no Compose. Dentro da rede do Docker, a API continua falando com `db:5432`.
- **Motivo:** 5432 e 5433 costumam estar ocupadas por outros Postgres. A publicação só existe para rodar os testes de integração a partir do seu computador.

### D15: Toolchain do Go fixado em 1.27.4
- **Contexto:** veja o erro E06.
- **Escolha:** linha `toolchain go1.27.4` no `go.mod`.
- **Motivo:** garante que você, o CI e o Docker compilem com a mesma versão, sem as vulnerabilidades da 1.27.1. Se o Go instalado for mais antigo, ele baixa a 1.27.4 sozinho.

### D16: O limite de login conta só as falhas
- **Contexto:** veja o erro E05.
- **Escolha:** o middleware roda o handler e só soma uma tentativa se a resposta for 401.
- **Motivo:** o objetivo é barrar quem testa muitas senhas, não quem entra e sai várias vezes. A primeira versão contava os logins certos e bloquearia a própria demonstração.

### D17: Novo status `fora_do_abrigo`
- **Contexto:** depois de uma transferência, de um óbito ou de uma devolução ao tutor, o animal não está mais no abrigo. Nenhum dos quatro status do plano original (disponível, em tratamento, reservado, adotado) servia para isso.
- **Escolha:** um quinto status, `fora_do_abrigo`. A causa da saída fica no desfecho da entrada (`transferencia`, `obito`, `devolucao_ao_tutor`).
- **Motivo:** sem ele, um animal transferido continuaria "disponível" e apareceria no catálogo. O status responde "onde o animal está agora?"; o desfecho responde "por que saiu?". São perguntas diferentes, por isso ficam em lugares diferentes.

### D18: Compare-and-set e transações para mudar o status
- **Contexto:** toda operação que muda o status lê o animal, decide e grava. Entre ler e gravar, outra pessoa pode ter mudado o animal.
- **Escolha:** o `UPDATE` sempre diz de qual status sai (`WHERE id = $1 AND status = $2`). Se nenhuma linha muda, a API responde 409. Operações com mais de um comando (desfecho + status, entrada + status) rodam numa transação.
- **Motivo:** é o básico bem feito para dados que mais de uma pessoa altera. Custa uma condição a mais no SQL, não precisa de trava nem de biblioteca. Detalhes na seção 5.8.

### D19: Catálogo com autenticação opcional
- **Contexto:** a especificação diz que o catálogo é público, mas a equipe precisa ver todos os animais, inclusive os em tratamento.
- **Escolha:** `GET /animais` e `GET /animais/:id` usam o middleware `AutenticarOpcional`. Sem token, a pessoa é visitante. Com token válido, o papel é usado. Com token **inválido**, a resposta é 401.
- **Motivo:** uma única rota serve os dois públicos. Recusar o token quebrado, em vez de tratar a pessoa como visitante, evita um erro silencioso: o funcionário com token vencido veria só os disponíveis e acharia que os outros animais sumiram.
- **Detalhe de segurança:** fora da equipe, buscar um animal que não está disponível dá **404**, e não 403. Assim, um visitante não descobre que existe um animal com aquele id.

### D20: A troca manual de status é limitada (RN13 e RN14)
- **Contexto:** a máquina de estados aceita várias transições, mas cada uma pertence a um fluxo: reservar é do pedido, adotar é da aprovação, sair é do desfecho, voltar é da reentrada.
- **Escolha:**
  - **RN13:** quem chega saudável fica `disponivel`; nas demais condições de saúde, fica `em_tratamento` (`StatusInicial`).
  - **RN14:** `PATCH /animais/:id/status` só alterna entre `disponivel` e `em_tratamento`, e só a partir de um desses dois.
- **Motivo:** se a troca manual pudesse ir para qualquer status, daria para "adotar" um animal sem pedido ou trazer de volta um animal que morreu (erro E11). Cada status especial só muda pelo fluxo que registra o porquê.

### D21: `ALTER TYPE` em vez de apagar o banco
- **Contexto:** o enum `status_animal` ganhou um valor (D17), mas o `init.sql` não roda de novo num volume que já tem dados.
- **Escolha:** aplicar a mudança à mão no banco que está rodando (`ALTER TYPE ... ADD VALUE IF NOT EXISTS`) e também no `init.sql`.
- **Motivo:** `docker compose down -v` apagaria os usuários e animais de teste. O `IF NOT EXISTS` deixa o comando seguro para rodar mais de uma vez. Na seção 5.8 está por que, num projeto maior, isso seria trabalho para uma ferramenta de migração.

### D22: Quatro regras de triagem, todas obrigatórias (RN16)
- **Contexto:** o plano citava exemplos de regra ("apartamento × cão adulto, outros pets, devolução anterior"), mas não fixava a lista.
- **Escolha:** triagem aprovada pela equipe (RN06), telefone e cidade preenchidos, cão adulto não vai para apartamento, menos de 2 devoluções anteriores. Todas bloqueiam; o avaliador roda todas e junta os motivos.
- **Motivo:** quatro regras bastam para mostrar o Strategy com casos variados (uma olha o cadastro, uma olha o animal, uma olha o histórico). Ter regras "de alerta" que não bloqueiam seria mais realista, mas complicaria sem ganhar nota. A regra "outros pets" ficou de fora: o campo existe e pode virar regra nova sem mexer no avaliador.

### D23: Cadastro alterado volta para triagem pendente (RN15)
- **Contexto:** se o adotante aprovado muda a moradia de "casa" para "apartamento", a aprovação anterior pode não valer mais.
- **Escolha:** todo `PUT /adotantes/eu` grava `status_triagem = pendente`. O campo nem existe no formato do pedido.
- **Motivo:** a equipe sempre avalia os dados atuais. E fecha a porta da atribuição em massa (seção 5.2).

### D24: Triagem pendente pode pedir; só a aprovação exige triagem aprovada
- **Contexto:** a RN06 diz "só adotante com triagem aprovada pode ter pedido **aprovado**".
- **Escolha:** o adotante pendente faz o pedido; ele fica em análise até a equipe avaliar a triagem e decidir. Reprovado não pode pedir (422).
- **Motivo:** é o fluxo natural da demonstração: a pessoa se cadastra, pede, e a equipe avalia tudo de uma vez. Exigir triagem aprovada antes de pedir obrigaria o adotante a esperar sem nada para fazer.

### D25: A devolução pede a condição de saúde do animal
- **Contexto:** a devolução gera uma entrada nova, e toda entrada exige condição de saúde (RN01).
- **Escolha:** `POST /adocoes/:id/devolucao` exige `condicao_saude`. O status do animal segue a RN13: volta `disponivel` se saudável, `em_tratamento` nos outros casos.
- **Motivo:** sem isso, a devolução criaria justamente o tipo de entrada sem condição de saúde que a especificação aponta como problema da base de Austin.

### D26: Taxa de reentrada = reentradas ÷ entradas
- **Contexto:** o plano dizia "entradas de animais com mais de uma entrada ÷ total". Lido ao pé da letra, um animal com 2 entradas contaria 2 no numerador, incluindo a primeira, que não é reentrada.
- **Escolha:** reentradas são as entradas que não foram a primeira do animal (`count(*) - count(DISTINCT animal_id)`). O cálculo é por espécie.
- **Motivo:** responde direto à pergunta "de cada 100 chegadas, quantas são de animais que já tinham passado por aqui?". O plano foi ajustado.

### D27: Eventos publicados depois da transação, síncronos e só no log
- **Escolha:** o `AdocaoService` chama `publicar` só depois que o repositório devolveu sucesso. Os assinantes rodam na mesma hora e escrevem no log.
- **Motivo:** avisar alguém de uma adoção que deu rollback seria um erro. Fila de mensagens, envio assíncrono e e-mail de verdade seriam a versão de produção; para mostrar o Observer, não acrescentam nada.

### D28: Indicadores só no Postgres; nos testes do router, um falso com números fixos
- **Contexto:** os outros repositórios têm uma versão em memória. Para os indicadores, ela teria que reimplementar as contas do SQL em Go.
- **Escolha:** `IndicadoresRepository` tem só a implementação Postgres, testada na integração com valores conferidos à mão. O teste do router usa `indicadoresFixos`, que devolve sempre os mesmos números.
- **Motivo:** o que importa testar é o SQL (integração) e a permissão e a feature flag (router). Uma versão em memória seria código a mais testando a si mesma.

### D29: Feature flag desligada = rota inexistente
- **Escolha:** com `FEATURE_INDICADORES` diferente de `true`, a rota não é registrada e responde 404. O `/health` informa o estado da flag.
- **Motivo:** é a forma mais simples e mais segura: uma funcionalidade desligada não tem nenhum código executando. O front descobre pelo `/health` se deve mostrar o painel.

### D30: nginx serve o front e repassa `/api` (mesma origem)
- **Escolha:** o contêiner `web` é um nginx que entrega os arquivos do React e repassa `/api/*` para a API.
- **Motivo:** o navegador fala com um endereço só. Não há CORS para acertar, e o endereço da API não fica espalhado pelo código do front (ele chama `/api/...`, e funciona igual em qualquer máquina).

### D31: nginx reescreve o `X-Forwarded-For` e tem IP fixo
- **Contexto:** com o nginx na frente, a API passou a ver todas as requisições vindo do mesmo IP (o do nginx). O limite de login viraria um limite *global*: 5 erros de qualquer pessoa bloqueariam todo mundo.
- **Escolha:** o nginx manda o IP real em `X-Forwarded-For`, **sobrescrevendo** o que o cliente mandou; a API só confia no cabeçalho vindo do IP fixo do nginx (`172.28.0.10`, `TRUSTED_PROXIES`).
- **Motivo:** o limite volta a ser por pessoa, e não dá para burlar com um cabeçalho inventado. Testado com 6 tentativas e IPs falsos diferentes: a sexta recebeu 429 (seção 5.2).

### D32: Token no `sessionStorage`
- **Escolha:** a sessão (token e dados do usuário) fica no `sessionStorage`.
- **Motivo:** a demonstração pode ser feita no computador de outra pessoa. Fechou a aba, saiu. Cookie `HttpOnly` seria mais protegido, mas exigiria proteção contra CSRF e mudanças na API; a CSP e o prazo de 1 hora do token cobrem o risco que sobra (tabela na seção 5.2).

### D33: Sem biblioteca de gráficos
- **Contexto:** o plano previa Recharts para o painel.
- **Escolha:** os indicadores são cartões com o número, e a reentrada por espécie é uma barra feita com uma `div` cuja largura é a porcentagem (`style={{ width: '25%' }}`).
- **Motivo:** quatro números e uma comparação simples. Uma biblioteca de gráficos seria a maior dependência do front para desenhar poucas barras (YAGNI).

### D34: Sem fotos de verdade nos animais
- **Escolha:** quando o animal não tem `foto_url`, o card mostra um desenho da espécie (🐶, 🐱). O campo `foto_url` continua existindo e funcionando.
- **Motivo:** fotos tiradas da internet teriam direitos autorais e dependeriam de conexão no dia da apresentação. A CSP aceita imagens `https:`, então uma URL de foto cadastrada pela equipe aparece normalmente.

### D35: `seed.sql` com datas relativas e sem admin
- **Escolha:** o [db/seed.sql](db/seed.sql) cria 1 funcionário, 4 adotantes (incluindo a conta do professor, `professor@demo.local`), 15 animais, 16 entradas, 6 pedidos, 4 adoções e 1 devolução. As datas são `now() - interval '40 days'`, não datas fixas. Os IDs são fixos e, no fim, `setval` acerta os contadores. O admin **não** está no seed.
- **Motivo:** com datas relativas, a demo parece recente em qualquer dia. Com IDs fixos, o seed referencia "o animal 3" sem consultas. Sem o `setval`, o próximo `INSERT` tentaria o id 1 e daria conflito. O admin continua vindo do `.env` (D11).
- **Os números batem:** depois do seed, os indicadores mostram taxa de adoção 80%, devolução 25% e, para cães, 9 entradas com 1 reentrada. Conferidos com `curl` contra o que o seed tem.
- **As senhas do seed** (`func-demo-123`, `adotante-demo-123`) são de teste e públicas, como as do `.env.example`. Os hashes bcrypt estão no arquivo; as senhas aparecem só em comentário, para a demo.

### D36: Cypress rodando em contêiner
- **Escolha:** um serviço `e2e` no `docker-compose.yml`, com a imagem oficial `cypress/included:16.4.0`, que só sobe com `--profile e2e`.
- **Motivo:** o Cypress precisa de um navegador e de bibliotecas do sistema. Em contêiner, roda igual no Windows, no Linux do CI e no computador de um colega, sem instalar nada. O `profile` impede que ele suba junto com um `docker compose up` normal.
- **Custo:** a imagem é grande. A primeira execução demora para baixar (erro E15).

### D37: O front só esconde; quem garante é a API
- **Escolha:** o front esconde menus e redireciona páginas por papel, mas nenhuma decisão de permissão depende dele.
- **Motivo:** o código do front roda no computador do usuário, que pode alterá-lo. Toda rota da API confere token e papel de novo. O teste `autorizacao.cy.js` mostra as duas camadas: a tela redireciona, e a API responde 401 e 403 para quem pula a tela.

### D38: Detalhes do animal num painel lateral, não numa página
- **Escolha:** clicar num animal do catálogo abre um painel lateral com os detalhes e o botão "Quero adotar" no fim, sem sair do catálogo. O botão saiu do cartão.
- **Motivo:** pedido de quem vai usar o sistema. A pessoa vê os detalhes e volta para a lista sem perder a posição nem o filtro. Uma página própria (`/animais/:id`) teria a vantagem de um link que dá para compartilhar, o que não é necessário aqui.
- **Consequência nos testes:** o cenário `adocao.cy.js` passou a clicar no cartão, conferir que o painel mostra o nome e a espécie, e então clicar em "Quero adotar" dentro do painel.

### D39: Nome "Adote Pet", páginas "Sobre nós" e "Contato" com dados fictícios
- **Escolha:** o sistema passou a se chamar **Adote Pet**. Entraram as páginas públicas `/sobre` (um parágrafo de apresentação) e `/contato` (telefone, e-mail, endereço em Natal/RN e horário).
- **Dados fictícios de propósito:** o e-mail usa o domínio `.local` (o mesmo das contas de demonstração), que não existe na internet; os telefones têm final `0000`; a rua é a mesma `Rua do Abrigo, 100` do `.env.example`. A página avisa que os dados são fictícios. Assim ninguém confunde o trabalho com uma organização real.
- **O que não mudou:** os e-mails das contas de demonstração (`admin@abrigo.local` etc.). Mudá-los exigiria mexer no `seed.sql`, no `.env.example`, no CI e nos testes, sem ganho para a avaliação.

### D40: Conta de adotante para o professor no seed
- **Escolha:** `professor@demo.local` / `12345678`, adotante com triagem **aprovada**, cadastro completo (CPF de teste válido) e nenhum pedido. Está no [db/seed.sql](db/seed.sql) e no README.
- **Motivo:** quem avalia entra e já consegue pedir um animal, sem esperar a equipe aprovar a triagem. O hash da senha foi gerado pela própria API (cadastrando a conta no sistema e lendo o hash do banco), e não escrito à mão (erro E07).
- **Cuidado:** se o cadastro for alterado na "Minha área", a triagem volta para pendente (RN15). É a regra do sistema funcionando, não um defeito.

### D41: Visual novo sem fontes da internet
- **Escolha:** a folha de estilo foi reescrita com **tokens** no `:root` (cores, raios, sombras) e as telas só usam as variáveis. Paleta verde-escura com fundo creme, cantos arredondados, sombras suaves, selos de status com um ponto colorido, menu fixo translúcido, cabeçalho de boas-vindas no catálogo e rodapé.
- **Fonte:** a do sistema (Segoe UI Variable no Windows, San Francisco no Mac). Uma fonte do Google Fonts seria barrada pela própria CSP (`default-src 'self'`) e dependeria de internet na apresentação.
- **Nada de lógica mudou:** as classes CSS são as mesmas, então telas e testes Cypress continuam iguais.

### D42: O pedido não reserva o animal
- **Antes:** o primeiro pedido passava o animal para `reservado`, ele saía do catálogo, e um índice único impedia um segundo pedido em análise.
- **Escolha:** o animal segue `disponivel` no catálogo até a equipe aprovar um pedido. Vários adotantes podem pedir o mesmo animal. Ao aprovar um, os outros pedidos em análise daquele animal são recusados na mesma transação, com o motivo "o animal foi adotado por outra pessoa".
- **Motivo:** pedido do usuário. Um pedido feito por alguém com triagem pendente não tira o animal de quem já está aprovado, e a equipe escolhe entre os interessados.
- **Como ficou garantido "um animal, uma adoção":** a aprovação faz o compare-and-set do animal (`disponivel → adotado`) dentro da transação. Se dois pedidos do mesmo animal forem aprovados ao mesmo tempo, só um passa, e o outro recebe 409 com rollback.
- **Índice:** virou `(adotante_id, animal_id) WHERE status = 'em_analise'`: a mesma pessoa não pede o mesmo animal duas vezes.
- **`reservado`:** continua na máquina de estados porque é um dos status pedidos na especificação, mas nenhum fluxo o usa hoje.
- **Tela da equipe:** a página Pedidos passou a abrir em "Todos" (antes abria em "Em análise") e avisa quando há outros pedidos em análise para o mesmo animal.

### D43: Motivo da recusa opcional
- **Antes:** recusar um pedido sem motivo dava 400 ("informe o motivo da recusa").
- **Escolha:** o motivo é opcional. A API aceita `{"motivo": "..."}`, `{}` ou corpo vazio; JSON quebrado continua 400. Quando vem motivo, ele é guardado e o adotante o vê na "Minha área". Na tela, o campo passou a dizer "Motivo da recusa (opcional)".
- **Motivo:** pedido do usuário, para a equipe recusar com um clique.
- **No código:** saiu a validação do `AdocaoService.Recusar`; o handler aceita o corpo vazio (`io.EOF` do `ShouldBindJSON`). O teste `TestRecusar_ExigeMotivo` virou `TestRecusar_MotivoOpcional`, e o teste do handler confere os três formatos de corpo.

### D44: Cada ferramenta em um lugar só
- **Contexto:** uma revisão de usabilidade percorreu o portal com cada perfil. A mesma adoção aparecia como "pedido aprovado" em Pedidos e de novo em "Adotantes e adoções". Em "Minha área" também havia duas listas. O menu da equipe misturava o site público com as ferramentas, e o rodapé repetia o menu.
- **Escolha:**
  - **Pedidos** acompanha tudo, do pedido à devolução. A função `juntarAdocoes` ([rotulos.jsx](web/src/rotulos.jsx)) liga cada pedido à adoção que nasceu dele. **Adotantes** ficou só com pessoas e triagem.
  - **Menu por perfil:** a equipe vê só as ferramentas, e o site público fica no rodapé. Visitante e adotante veem o site público.
  - **Triagem junto da decisão:** o resultado aparece no próprio pedido, sem botão "Ver triagem". Se ela não passa, "Aprovar" fica desligado com o motivo ao lado, e há um link para o cadastro da pessoa.
  - **Confirmação** para aprovar, recusar, registrar saída e devolução. Esses registros não podem ser apagados.
- **Faltava na tela:** "Editar dados" do animal. A API já tinha o `PATCH /animais/:id`.

### D45: Visual mais sóbrio
- **Escolha:** fundo quase branco, linhas finas no lugar de sombras e **uma cor só** (verde) reservada para a ação principal. Vermelho só em erro e em confirmação sem volta. O status é um ponto colorido com texto, para a cor nunca informar sozinha.
- **Retratos:** animais sem foto ganharam um desenho em SVG com a espécie e a cor do pelo do cadastro, no lugar do emoji. Continua sem depender da internet (D34 e D41 valem).
- **Celular:** menu recolhido e tabelas que viram blocos, sem rolar de lado.

*(Novas decisões serão registradas aqui.)*

---

## 7. Erros e problemas encontrados

Aqui ficam os erros, o que os causou e como foram resolvidos. Erros ensinam muito: leia com atenção.

### E01: Limitações do tutorial usado como base
O tutorial `web-service-gin` é didático e não foi feito para produção. Problemas identificados e a correção planejada:

| Problema no tutorial | Por que é um problema | Correção no projeto |
|---|---|---|
| Senhas em texto puro (`Password: "123"`) | Se o código ou banco vazar, todas as senhas vazam | Hash com bcrypt |
| Usuários e dados numa lista em memória | Tudo some quando o programa reinicia | PostgreSQL com volume |
| `router.Run("localhost:8080")` | Dentro de um contêiner, `localhost` só aceita conexões de dentro do próprio contêiner; o navegador não consegue acessar | Escutar em `0.0.0.0:8080` |
| `POST /albums` não valida campos obrigatórios | Dá para criar um álbum vazio. O próprio slide avisa: "campo obrigatório ausente também precisa de validação" | Tags `binding:"required"` e validação no service |
| `BindJSON` com erro só faz `return` | O cliente recebe uma resposta pouco clara | Resposta 400 com mensagem explicando o erro |
| Login compara senha com `==` | Além de ser texto puro, a comparação direta não é a forma segura | `bcrypt.CompareHashAndPassword` |

**Lição:** código de tutorial serve para aprender uma ideia. Antes de reaproveitar, pergunte o que ele deixou de fora de propósito.

### E02: Arquivo de requisitos mudou de lugar
- **O que aconteceu:** na primeira listagem, `requisitos-sistema-adocao.md` estava na raiz do projeto. Depois ele estava dentro de `docs-especificacao/`.
- **Impacto:** nenhum; o plano usa o caminho novo.

### E03: Plano inicial maior do que o necessário
- **O que aconteceu:** a primeira versão do plano foi escrita como se o sistema fosse para produção: upload de arquivos, ferramenta de migração, oito padrões, seis jobs de CI, publicação de imagens, importação de dados externos.
- **Por que é um erro:** o objetivo é um sistema funcional, simples e que atenda aos critérios do professor. Cada peça extra é mais código para escrever, testar, explicar e que pode quebrar na demo.
- **Correção:** revisão do plano (decisão D09). Para cada item, a pergunta foi: "isso vale nota ou é pedido pela especificação?". Se não, saiu. A segurança foi a exceção: ficou completa.
- **Lição:** o tamanho certo de uma solução depende do contexto. Um bom plano de engenharia começa pela pergunta "para quem e para quê?".

### E04: Porta do banco já ocupada
- **Mensagem:**
  ```
  Error response from daemon: ports are not available: exposing port TCP 127.0.0.1:5432
  ... bind: An attempt was made to access a socket in a way forbidden by its access permissions.
  ```
  e, na segunda tentativa:
  ```
  Bind for 0.0.0.0:5433 failed: port is already allocated
  ```
- **Causa:** duas portas, cada uma com um dono. A 5432 estava em uso por um PostgreSQL instalado direto no Windows. A 5433 estava em uso por um contêiner de outro projeto que sobe junto com o Docker Desktop.
- **Como descobrir quem usa uma porta (PowerShell):**
  ```powershell
  Get-NetTCPConnection -LocalPort 5432 -State Listen | Select-Object OwningProcess
  docker ps --format "table {{.Names}}\t{{.Ports}}"
  ```
- **Correção:** publicar o banco na porta 5440 (decisão D14). Nada nos outros programas foi alterado.
- **Lição:** no mapeamento `-p 5440:5432`, só o lado esquerdo (porta do computador) disputa espaço com os outros programas. O lado direito é a porta dentro do contêiner, que é isolada.

### E05: O limite de login bloqueava quem acertava a senha
- **Como apareceu:** na verificação manual com `curl`, fizemos 2 logins certos e depois 6 errados. O 429 veio na 4ª tentativa errada, e não na 6ª.
- **Causa:** a primeira versão contava **toda** requisição ao `/auth/login`. Os 2 logins certos mais 3 errados já davam 5.
- **Por que os testes não pegaram:** os testes de unidade só faziam tentativas erradas. Ninguém tinha pensado no caso "vários logins certos seguidos".
- **Correção:** o middleware agora deixa o handler rodar e só conta a tentativa se a resposta for 401 (D16). Também entrou um teste novo, `TestLogin_LoginsCertosNaoContamParaOLimite`, que reproduz o problema e garante que ele não volta. Esse teste é chamado de **teste de regressão**.
- **Lição:** testes automáticos verificam os casos em que você pensou. Usar o sistema de verdade, mesmo que por alguns minutos, revela casos em que ninguém pensou.

### E06: Vulnerabilidades encontradas pelo govulncheck
- **Mensagem:** `Your code is affected by 9 vulnerabilities from 1 module and the Go standard library.`
- **Causa:** 8 delas estavam na biblioteca padrão do Go 1.27.1, a versão instalada (`net/http`, `crypto/tls`, `crypto/x509`), corrigidas até a 1.27.4. A 9ª estava no `quic-go` v0.59.0, uma dependência indireta do Gin, corrigida na v0.59.1. Nenhuma estava no nosso código.
- **Correção:**
  ```powershell
  go get toolchain@go1.27.4 github.com/quic-go/quic-go@v0.59.1
  ```
  Depois disso: `No vulnerabilities found.`
- **Lição:** o seu código pode estar certo e o sistema ainda assim ter falhas, por causa das dependências. Por isso o `govulncheck` roda no CI a cada push: dependências envelhecem e vulnerabilidades novas são publicadas o tempo todo.

### E07: Hash bcrypt escrito à mão
- **O que aconteceu:** a primeira versão do login usava um "hash falso" digitado no código para gastar tempo quando o e-mail não existe (veja "Ataque de tempo" na seção 5.2).
- **Por que estava errado:** um texto inventado não é um hash bcrypt válido. A comparação falharia na hora, sem gastar os 0,25 s, e a proteção não funcionaria.
- **Correção:** o hash é gerado de verdade com `GerarHash`, uma única vez, no primeiro uso (`sync.OnceValue`).
- **Lição:** foi pego na revisão do próprio código, antes de rodar. Reler o que acabou de escrever é uma etapa barata que evita bugs silenciosos, aqueles que não dão erro nenhum.

### E08: PowerShell quebrando argumentos com `=` e `.`
- **Mensagem:** `too many arguments` ao rodar `go tool cover -func=coverage.out` no PowerShell.
- **Causa:** o PowerShell interpreta alguns argumentos que começam com `-` e têm `.` de um jeito próprio e os divide em dois.
- **Correção:** colocar o argumento entre aspas: `go tool cover "-func=coverage.out"`. No Bash (CI, Linux, Git Bash) não precisa.
- **Efeito colateral descoberto depois:** na primeira rodada, `-coverprofile=coverage.out` também foi partido, e o Go gravou o relatório num arquivo chamado só `api/coverage`. Ele quase entrou no primeiro commit. Foi removido e acrescentado ao `.gitignore`.
- **Lição:** antes de todo commit, leia a lista de arquivos do `git status`. Arquivo com nome estranho é sinal de que algo deu errado antes.

### E09: Avisos de quebra de linha (CRLF) no primeiro commit
- **Mensagem:** `warning: in the working copy of 'db/init.sql', LF will be replaced by CRLF the next time Git touches it` (para quase todos os arquivos).
- **Causa:** Windows e Linux marcam o fim de linha de jeitos diferentes. Windows usa dois caracteres (CRLF, `\r\n`); Linux usa um (LF, `\n`). O Git deste computador estava configurado para converter para CRLF ao trazer os arquivos.
- **Por que importa:** os arquivos rodam em Linux (contêineres e CI). Um script shell ou um YAML com `\r` sobrando pode falhar com erros difíceis de entender.
- **Correção:** um arquivo `.gitattributes` com `* text=auto eol=lf`, que manda o Git guardar e entregar os arquivos de texto sempre com LF. PDFs e imagens ficam marcados como binários para nunca serem convertidos. Depois, `git ls-files --eol` confirmou que nenhum arquivo do commit tinha CRLF.

### E10: A regra do endereço do abrigo dava para burlar (RN02)
- **Como apareceu:** o teste `TestCadastrar_RegrasDaEntrada` tem casos com o endereço do abrigo (`"Rua do Abrigo, 100"`) escrito de outro jeito: `"  RUA do   abrigo "` + `"100"` (espaços sobrando) e `"Rua do Abrigo 100"` sem número separado (sem vírgula). Esses casos não eram recusados.
- **Causa:** a primeira versão só passava tudo para minúsculas e comparava. Um espaço a mais ou uma vírgula a menos já fazia a comparação falhar, e o cadastro com o endereço do abrigo passava.
- **Correção:** a função `normalizarTexto` passa para minúsculas e troca qualquer sequência de caracteres que não sejam letra ou número por um único espaço:
  ```go
  var naoAlfanumerico = regexp.MustCompile(`[^\p{L}\p{N}]+`)
  // "Rua  do Abrigo,100" → "rua do abrigo 100"
  ```
  `\p{L}` é "qualquer letra, inclusive acentuada"; `\p{N}` é "qualquer número".
- **Lição:** uma regra que compara texto digitado por pessoas precisa de casos de teste com o texto escrito "errado". Testar só o exemplo bonito prova pouco.

### E11: Dava para "ressuscitar" um animal pela troca manual de status
- **Como apareceu:** o teste `TestMudarStatusManual` tinha o caso "animal fora do abrigo não volta pela troca manual". Ele falhou: a API respondia 200 e o animal voltava para `disponivel`.
- **Causa:** a troca manual só conferia o status de **destino** (`disponivel` ou `em_tratamento`) e depois perguntava à máquina de estados. Como a máquina aceita `fora_do_abrigo → disponivel` (é o que a reentrada faz), a troca passava. Um animal que tinha morrido voltava ao catálogo sem nenhuma entrada nova registrada.
- **Correção:** a troca manual agora confere também o status de **origem**: só sai de `disponivel` ou de `em_tratamento`. De qualquer outro, a resposta é 409 explicando qual fluxo usar (D20).
- **Lição:** a máquina de estados responde "essa transição existe?"; ela não responde "essa operação pode fazer essa transição?". Cada operação ainda precisa das suas próprias regras. O bug só foi pego porque o teste perguntava o que **não** devia acontecer.

### E12: Teste chamando uma função que não existe
- **Mensagem:** `undefined: service.CriarFuncionarioParaTeste` ao compilar o teste de integração `TestFluxoDoAnimal`.
- **Causa:** o teste foi escrito supondo uma função auxiliar que nunca foi criada.
- **Correção:** usar a função de verdade, `authSvc.CriarFuncionario(ctx, email, senha)`, que já existia desde a semana 1.
- **Lição:** em Go, esse tipo de erro não chega a rodar: o compilador para antes. É uma vantagem das linguagens com tipos checados na compilação. E não vale criar uma função só para o teste quando a de produção já faz o serviço.

### E13: Testes de integração pulados sem aviso
- **Como apareceu:** depois de acrescentar um teste de integração, `go test ./internal/integracao/ -run Recusar -v` respondeu `--- SKIP` e `ok`. Parecia que tinha passado.
- **Causa:** a variável `TEST_DATABASE_URL` tinha sido definida num comando anterior do PowerShell, e cada terminal novo começa sem ela. Sem a variável, os testes de integração se pulam de propósito (seção 9.3).
- **Correção:** definir a variável no mesmo terminal, antes do `go test`.
- **Lição:** `ok` não quer dizer "testado". Leia se apareceu `SKIP`. No CI isso não acontece, porque o workflow define a variável sempre.

### E14: Arquivo `.js` com JSX dentro
- **Como apareceu:** o build do front reclamou do arquivo `rotulos.js`, apontando para um `<span>`.
- **Causa:** o arquivo tinha só tabelas de rótulos, por isso ganhou extensão `.js`. Depois entrou nele uma função que devolve JSX, e o Vite só aceita JSX em arquivos `.jsx`.
- **Correção:** renomear para `rotulos.jsx` e ajustar os `import`.
- **Lição:** a extensão diz à ferramenta como ler o arquivo. JSX não é JavaScript puro; precisa ser traduzido antes.

### E15: A imagem do Cypress demora muito a baixar
- **Como apareceu:** a primeira execução de `docker compose --profile e2e run --rm e2e` terminou com erro antes de rodar qualquer teste, e a segunda passou de 10 minutos ainda baixando a imagem.
- **Causa:** a imagem `cypress/included` é grande, e a conexão estava em cerca de 35 KB/s (medido com `curl`).
- **O que fazer:** baixar a imagem antes, com calma (`docker pull cypress/included:16.4.0`). Ela fica guardada, e as próximas execuções começam na hora. No CI isso não é problema: os servidores do GitHub baixam em segundos.
- **Lição:** "funciona na minha máquina" também depende da rede. No dia da apresentação, tudo precisa estar baixado antes.

### E16: Material do professor publicado no GitHub
- **Como apareceu:** o repositório foi publicado no GitHub como público. A pasta `docs-especificacao/` (slides, requisitos e tutorial do professor) estava no commit da semana 1, então foi junto, visível para qualquer pessoa.
- **Por que apagar num commit novo não basta:** o Git guarda o histórico inteiro. Um commit que apaga a pasta tira ela da versão atual, mas qualquer pessoa abre o commit antigo e baixa os arquivos.
- **Correção:**
  1. Reescrever o histórico, tirando a pasta de **todos** os commits:
     ```bash
     git filter-branch --index-filter 'git rm -r --cached --ignore-unmatch docs-especificacao' -- main
     ```
     O `--cached` tira do Git, não do disco. Mesmo assim, ao trocar para a versão nova, o Git apagou a pasta do disco (ela era rastreada antes e deixou de ser). Ela foi restaurada do commit antigo com `git restore --source=<commit antigo> --worktree -- docs-especificacao`, e cada arquivo foi conferido pelo hash. Antes de tudo, foi feita uma cópia do histórico com `git bundle`.
  2. Pôr `docs-especificacao/` no `.gitignore`, para não voltar.
  3. Apagar o repositório no GitHub e criar de novo, com o histórico limpo. Só sobrescrever com `git push --force` não basta: o GitHub ainda deixa abrir os commits antigos por um tempo, para quem tiver o link.
- **Efeito colateral:** todos os commits ganharam códigos (hashes) novos, porque o hash depende do conteúdo. O diário foi atualizado.
- **Lição:** antes do primeiro `git push`, conferir o que vai junto (`git ls-files`). O que é público na internet não volta a ser privado; o melhor é nunca publicar.

### E17: `Cypress.env()` não existe mais no Cypress 16
- **Como apareceu:** na primeira execução do CI no GitHub, 2 dos 5 testes E2E falharam (o Cypress sai com o código igual ao número de testes que falharam: 2). O log dizia: *"`Cypress.env()` was removed in Cypress version 16.0.0. Please update to use `Cypress.expose()` for non-sensitive values, or `cy.env()` for sensitive values."*
- **Causa:** os cenários de adoção e de devolução liam a conta do admin com `Cypress.env('adminSenha')`, uma função antiga. O Cypress 16 a removeu porque ela mandava **toda** a configuração para dentro do navegador, onde o código da página ou uma extensão poderiam ler senhas. Os 3 testes de autorização não usam a conta do admin e passaram.
- **Correção:** dois comandos novos em [web/cypress/support/e2e.js](web/cypress/support/e2e.js), `cy.entrarComoAdmin()` e `cy.tokenDoAdmin()`, que leem a conta com `cy.env(['adminEmail', 'adminSenha'])`. O `cy.env()` é assíncrono (devolve o valor num `.then`) e só entrega as chaves pedidas. O login pela API também passou a usar `log: false`, para a senha não aparecer no registro de comandos nem no vídeo.
- **Por que não foi pego antes:** o Cypress ainda não tinha rodado em lugar nenhum (o download local estava lento, E15). É o motivo de existir CI: o primeiro ambiente limpo achou o problema.
- **Lição:** ao usar a versão mais nova de uma ferramenta, ler a lista de mudanças que quebram compatibilidade (*breaking changes*). E aproveitar o CI: ele roda o que a sua máquina não conseguiu.

### E18: Depois que alguém saía, a próxima pessoa caía numa página que não era dela
- **Como apareceu:** no CI, o último passo do teste de adoção falhou: o adotante entrava e não via a adoção na "Minha área". O log da API mostrou que, depois do login, a tela tinha ido para o **catálogo**, sem nem pedir os dados da "Minha área".
- **Causa:** o admin clicava em "Sair" na página de animais. A página protegida percebia a sessão vazia **antes** de o menu levar para o catálogo, e mandava para o login guardando "depois, voltar para `/abrigo/animais`". Essa anotação fica no histórico do navegador e sobrevive até a recarregar a página. Quando o adotante entrava, o login obedecia a anotação, o adotante não tinha acesso à página de animais e caía no catálogo com o aviso "Você não tem acesso".
- **Não era só do teste:** numa demonstração, se o funcionário saísse e um adotante entrasse na mesma aba, aconteceria a mesma coisa.
- **Primeira tentativa (não bastou):** inverter a ordem no "Sair" (ir para o catálogo e depois encerrar a sessão). O React Router aplica a navegação um instante depois, e a página protegida continuava reagindo primeiro.
- **Correção:** o login só obedece "voltar para a página X" se quem entrou **pode** abrir X (`destinoAposLogin` e `podeAbrir` em [web/src/sessao.jsx](web/src/sessao.jsx)). Senão, vai para a página inicial do papel. Conferido no navegador: com a anotação velha apontando para animais, o adotante foi para a "Minha área" e viu a adoção.
- **Como foi achado:** pelo log de requisições da API que o CI guarda quando falha (o passo "Logs em caso de falha"). A sequência das chamadas contou a história que a mensagem do Cypress ("não achei o elemento") não contava.
- **Lição:** teste E2E pega bugs que nenhum teste de unidade pega, porque eles aparecem só na **sequência** de ações de pessoas diferentes.

### E19: "Sair" largava a pessoa na tela de login
- **Como apareceu:** na revisão de usabilidade. O código mandava para o catálogo, mas quem saía de uma página protegida acabava em `/login`, sem nenhuma confirmação. É a mesma corrida do E18: a página protegida percebia a sessão vazia antes de a navegação acontecer.
- **Correção:** sair virou uma **rota pública** (`/sair`, em [App.jsx](web/src/App.jsx)). Quando ela aparece, a página protegida já saiu da tela e não tem mais como reagir. Só então a sessão é encerrada, e o catálogo mostra "Você saiu da sua conta."
- **Lição:** quando duas reações disputam a mesma mudança, é melhor tirar uma delas de cena do que tentar acertar a ordem.

### E20: Errar a senha mostrava "Sua sessão expirou"
- **Como apareceu:** abrindo `/login` já logado e digitando uma senha errada. A pessoa era desconectada e lia uma mensagem falsa.
- **Causa:** o login mandava junto o token antigo. A API respondia 401 por causa da senha, e o `api.js` entendia "token vencido".
- **Correção:** o login não manda token, e quem já entrou é levado à própria página em vez de ver o formulário.

### E21: Depois das 21h, a data de hoje virava amanhã
- **Causa:** o formulário de procedimento usava `new Date().toISOString()`, que é a hora de Londres (UTC). Em Natal (UTC-3), depois das 21h, já é o dia seguinte.
- **Correção:** a função `hoje()` em [rotulos.jsx](web/src/rotulos.jsx) usa o fuso da pessoa.

### E22: Página em branco por causa do `window.scrollTo`
- **Como apareceu:** durante o redesenho, com o erro "destroy is not a function".
- **Causa:** `useEffect(() => window.scrollTo(0, 0))` devolve o resultado do `scrollTo`. No Chrome atual ele é uma Promise, e o React espera ali uma função de limpeza.
- **Correção:** chaves no efeito: `useEffect(() => { window.scrollTo(0, 0) })`.

*(Novos erros serão registrados aqui.)*

---

## 8. Como o sistema funciona por dentro

Esta seção explica o código real. Ela cresce a cada etapa.

### 8.1 Mapa dos arquivos (semana 1)

```
api/
├── cmd/api/main.go                 ← liga tudo e sobe o servidor
└── internal/
    ├── config/config.go            ← lê as variáveis de ambiente
    ├── domain/                     ← o "vocabulário": Usuario, Papel, erros
    │   ├── usuario.go
    │   └── erros.go
    ├── auth/                       ← ferramentas de segurança
    │   ├── senha.go                (bcrypt)
    │   └── jwt.go                  (gerar e validar tokens)
    ├── repository/                 ← acesso aos dados
    │   ├── usuario.go              (a INTERFACE: o contrato)
    │   ├── usuario_postgres.go     (implementação real, SQL)
    │   └── usuario_memoria.go      (implementação falsa, para testes)
    ├── service/auth.go             ← regras: cadastro, login, criar admin
    ├── middleware/                 ← verificações antes dos handlers
    │   ├── auth.go                 (Autenticar e RequerPapel)
    │   ├── limite.go               (limite de logins errados)
    │   └── cors.go
    ├── handler/                    ← HTTP: lê JSON, chama service, responde
    │   ├── router.go               (todas as rotas e suas cadeias)
    │   ├── auth.go
    │   └── erros.go                (erro de domínio → código HTTP)
    └── integracao/                 ← testes com Postgres de verdade
db/
├── banco-teste.sql                 ← cria o banco adocao_teste
└── init.sql                        ← cria todas as tabelas
```

**Como ler a estrutura:** as setas de dependência apontam sempre "para dentro". `handler` usa `service`, que usa a **interface** de `repository`, e todos usam `domain`. O `domain` não importa ninguém. É por isso que dá para testar o `service` sem banco e sem HTTP.

### 8.2 O que acontece quando a API sobe

Arquivo: [api/cmd/api/main.go](api/cmd/api/main.go).

1. `config.Carregar()` lê as variáveis de ambiente. Se `JWT_SECRET` tiver menos de 32 bytes, ou faltar a senha do admin, a API **se recusa a subir**. É melhor falhar cedo do que rodar inseguro.
2. `conectar()` abre o banco e tenta por até 30 segundos, porque o Postgres pode demorar a aceitar conexões.
3. Monta as peças, de baixo para cima:
   ```go
   usuarios := repository.NovoUsuarioPostgres(db)          // concreto: Postgres
   tokens   := auth.NovoTokens(cfg.JWTSecret, time.Hour)
   authSvc  := service.NovoAuthService(usuarios, tokens)   // recebe a interface
   ```
   Este é o único lugar que sabe que o repositório é Postgres. O service só conhece a interface. É a **inversão de dependência** (o "D" do SOLID) na prática, e o `main.go` é chamado de **raiz de composição**.
4. `GarantirAdmin` cria o admin se ainda não existir (D11).
5. `NovoRouter` registra as rotas e a API passa a escutar em `0.0.0.0:8080`.

### 8.3 Caminho de uma requisição protegida

Exemplo: o admin cria um funcionário com `POST /api/usuarios`.

```
Requisição HTTP
   │
   ▼
gin.Logger, gin.Recovery, CORS      ← valem para todas as rotas
   │
   ▼
Autenticar                          ← middleware/auth.go
   ├─ tem "Authorization: Bearer ..."?                    não → 401
   ├─ tokens.Validar: assinatura, HS256, não expirou?     não → 401
   ├─ BuscarAtivo: a conta ainda existe e está ativa?     não → 401
   └─ guarda usuario_id e papel no contexto da requisição
   │
   ▼
RequerPapel(admin)                  ← middleware/auth.go
   └─ o papel do contexto é admin?                        não → 403
   │
   ▼
AuthHandler.CriarFuncionario        ← handler/auth.go
   ├─ ShouldBindJSON: JSON válido, campos obrigatórios?   não → 400
   └─ chama authSvc.CriarFuncionario
   │
   ▼
AuthService.criar                   ← service/auth.go
   ├─ normaliza o e-mail (minúsculas, sem espaços)
   ├─ e-mail tem @? senha entre 8 e 72 caracteres?        não → ErrValidacao → 400
   ├─ GerarHash (bcrypt)
   └─ usuarios.Criar → INSERT ... RETURNING id
                       e-mail repetido? → ErrEmailEmUso → 409
   │
   ▼
201 Created + JSON do usuário (sem o hash: tag json:"-")
```

A rota inteira é montada numa linha em [router.go](api/internal/handler/router.go):
```go
api.POST("/usuarios", autenticado, soAdmin, authH.CriarFuncionario)
```
Lida da esquerda para a direita, é a cadeia: autentica, exige admin, executa. Este é o padrão **Chain of Responsibility**: cada elo decide se passa adiante (`c.Next()`) ou para tudo (`c.Abort...`).

### 8.4 O login, passo a passo

Arquivo: [api/internal/service/auth.go](api/internal/service/auth.go), função `Login`.

```go
u, err := s.usuarios.BuscarPorEmail(ctx, normalizarEmail(email))
if errors.Is(err, domain.ErrNaoEncontrado) {
    auth.ConferirSenha(hashFalso(), senha) // gasta o mesmo tempo
    return "", domain.ErrCredenciaisInvalidas
}
...
if !auth.ConferirSenha(u.SenhaHash, senha) || !u.Ativo {
    return "", domain.ErrCredenciaisInvalidas
}
return s.tokens.Gerar(u)
```

O que observar:
- Os três tipos de falha (e-mail não existe, senha errada, conta inativa) devolvem **o mesmo erro**, que vira a mesma resposta 401.
- Quando o e-mail não existe, o bcrypt roda mesmo assim, contra um hash falso. Isso evita o ataque de tempo (seção 5.2).
- O token gerado tem `sub` (id do usuário), `papel`, `iat` (emitido em) e `exp` (expira em 1 hora).

Antes do handler de login, o middleware `LimiteTentativas` confere se o IP já errou 5 vezes no último minuto. Se sim, responde 429 sem nem chamar o handler. Depois que o handler responde, se a resposta foi 401, ele soma uma falha.

### 8.5 Como um erro vira código HTTP

O service não sabe nada de HTTP. Ele devolve erros com significado (`ErrEmailEmUso`, `ErrValidacao`). Uma única função em [handler/erros.go](api/internal/handler/erros.go) traduz:

| Erro do domínio | HTTP |
|---|---|
| `ErrValidacao` | 400 |
| `ErrCredenciaisInvalidas` | 401 |
| `ErrNaoEncontrado` | 404 |
| `ErrEmailEmUso` | 409 |
| qualquer outro | 500 (o detalhe vai para o log, nunca para o cliente) |

Assim todas as rotas respondem do mesmo jeito, e a regra fica num lugar só.

### 8.6 O esquema do banco

Arquivo: [db/init.sql](db/init.sql). Já tem **todas** as tabelas do sistema, mesmo as que só serão usadas nas semanas 2 e 3. Assim não é preciso apagar o volume no meio do projeto.

Algumas regras de negócio já são garantidas pelo próprio banco:

| Regra | Como o banco garante |
|---|---|
| Castração com três estados (RN04) | `CREATE TYPE estado_castracao AS ENUM ('sim','nao','desconhecido')` |
| Condição de saúde obrigatória (RN01) | `condicao_saude ... NOT NULL` |
| CEP com 8 dígitos (RN03) | `CHECK (cep ~ '^[0-9]{8}$')` |
| Um pedido em análise por adotante e animal (RN07) | índice único parcial em `(adotante_id, animal_id) WHERE status = 'em_analise'` |
| Uma entrada tem no máximo um desfecho | `entrada_id ... UNIQUE` em `desfecho` |
| E-mail único | `email TEXT NOT NULL UNIQUE` |

Validar no banco e também no service não é repetição inútil. O service dá uma mensagem clara ao usuário; o banco é a última barreira, caso algum código esqueça de validar.

### 8.7 Arquivos novos da semana 2

```
api/internal/
├── domain/
│   ├── status.go          máquina de estados do status (seção 5.4)
│   ├── animal.go          Animal, Entrada, Desfecho, Procedimento e os enums
│   └── data.go            tipo Data: data sem hora, em JSON e no banco (5.9)
├── repository/
│   ├── animal.go          interface AnimalRepository e FiltroAnimais
│   ├── animal_postgres.go implementação com SQL, transações e compare-and-set (5.8)
│   └── animal_memoria.go  implementação falsa para os testes
├── service/animal.go      AnimalService: todas as regras (RN01, RN02, RN10, RN12–RN14)
├── handler/animal.go      rotas, formatos de pedido (DTOs) e respostas
└── integracao/animal_test.go  testes com o Postgres real
```

### 8.8 Quem vê o quê no catálogo

| Quem pede | `GET /animais` | `GET /animais/:id` de um animal em tratamento |
|---|---|---|
| Visitante (sem token) | Só `disponivel`, mesmo com `?status=em_tratamento` | 404 |
| Adotante | Só `disponivel` | 404 |
| Funcionário ou admin | Todos; o filtro `?status=` funciona | 200 |
| Token inválido ou vencido | 401 | 401 |

No código, o service recebe um booleano `ehEquipe`. Se for falso, ele **sobrescreve** o filtro de status com `disponivel`; não basta confiar no que o cliente pediu:

```go
func (s *AnimalService) Listar(ctx context.Context, f repository.FiltroAnimais, ehEquipe bool) ([]domain.Animal, error) {
    if !ehEquipe {
        f.Status = domain.StatusDisponivel   // o filtro do cliente não fura o catálogo
    }
    ...
}
```

### 8.9 Registrar um desfecho, passo a passo

`POST /api/entradas/7/desfecho` com `{"tipo": "obito"}`:

1. **Middlewares:** token válido? É equipe? (Senão, 401 ou 403.)
2. **Handler:** lê o id da URL (`abc` → 400) e o JSON (quebrado → 400).
3. **Service, `RegistrarDesfecho`:**
   - `tipo` é válido? `adocao` → 422, porque adoção só acontece pela aprovação de um pedido.
   - A entrada existe? (404.) Já tem desfecho? (409.)
   - A data não é anterior à entrada nem está no futuro? (400.)
   - O animal pode ir para `fora_do_abrigo`? Um animal reservado, por exemplo, não pode (409).
4. **Repository, numa transação:**
   ```sql
   BEGIN;
   INSERT INTO desfecho (entrada_id, tipo, data) VALUES (7, 'obito', now());
   UPDATE animal SET status = 'fora_do_abrigo' WHERE id = 3 AND status = 'disponivel';
   -- 0 linhas alteradas? ROLLBACK e 409. Senão:
   COMMIT;
   ```
   Se duas pessoas registram desfecho ao mesmo tempo, a restrição `UNIQUE` em `desfecho.entrada_id` barra a segunda, e o repository traduz o erro `23505` do Postgres em 409.
5. **Resposta:** 201 com o desfecho criado.

### 8.10 Arquivos novos da semana 3

```
api/internal/
├── domain/adocao.go        Adotante, PedidoAdocao, Adocao, Devolucao, Indicadores, enums, validação de CPF
├── triagem/triagem.go      Strategy: interface Regra, as 4 regras e o Avaliador
├── events/events.go        Observer: Publicador, LogAuditoria, NotificadorAdotante
├── repository/
│   ├── adocao.go           interfaces AdocaoRepository e IndicadoresRepository
│   ├── adocao_postgres.go  SQL, transações e os indicadores
│   └── adocao_memoria.go   versão falsa para os testes (mexe no AnimalMemoria)
├── service/
│   ├── adotante.go         cadastro do adotante e avaliação da triagem
│   ├── adocao.go           Façade: Solicitar, Aprovar, Recusar, Devolver e as listagens
│   └── indicadores.go      porta de entrada dos indicadores
└── handler/adocao.go       rotas de adotantes, pedidos, adoções, devoluções e indicadores
```

O `main.go` ganhou a montagem dos padrões: cria o `Publicador`, inscreve os dois assinantes, escolhe `triagem.Padrao()` e entrega tudo ao `AdocaoService`.

### 8.11 O fluxo de adoção, passo a passo

```
Adotante                    API                                        Banco
   │ PUT /adotantes/eu        │ cadastro com CPF válido                   │
   │─────────────────────────▶│ status_triagem = pendente (sempre) ──────▶│ INSERT ... ON CONFLICT
   │◀──────── 200 ────────────│                                           │
   │                          │                                           │
Funcionário: PATCH /adotantes/1/triagem {"status":"aprovado"} ───────────▶│ UPDATE adotante
   │                          │                                           │
   │ POST /pedidos            │ Autenticar → RequerPapel(adotante)        │
   │ {"animal_id": 2}         │ Solicitar: tem cadastro? não reprovado?   │
   │─────────────────────────▶│   animal disponível? (RN05)               │
   │                          │── INSERT pedido (índice RN07) ───────────▶│
   │                          │   o animal segue disponivel (D42)         │
   │◀──────── 201 ────────────│                                           │
   │                          │                                           │
Funcionário: GET /pedidos/1/triagem → {"aprovado":true,"motivos":[]}      │
Funcionário: POST /pedidos/1/aprovar                                      │
   │                          │ Aprovar: pedido em análise?               │
   │                          │   triagem (Strategy) aprova? senão 422    │
   │                          │   disponivel → adotado permitido? (State) │
   │                          │   qual a entrada aberta?                  │
   │                          │── BEGIN; pedido → aprovado (CAS) ────────▶│
   │                          │── INSERT adocao; INSERT desfecho 'adocao'▶│
   │                          │── animal → adotado (CAS) ────────────────▶│
   │                          │── outros pedidos do animal → recusado;   ▶│
   │                          │     COMMIT                                │
   │                          │ publicar AdocaoAprovada (Observer) → log  │
   │                          │                                           │
Funcionário: POST /adocoes/1/devolucao {"motivo":..., "condicao_saude":...}│
   │                          │── BEGIN; INSERT devolucao ───────────────▶│
   │                          │── INSERT entrada (origem devolucao,      ▶│
   │                          │     devolucao_id = 1)                     │
   │                          │── animal adotado → disponivel; COMMIT ───▶│
```

Repare que **cada passo que mexe em mais de uma tabela é uma transação**, e cada mudança de status (do animal e do pedido) é compare-and-set. Se dois funcionários clicarem "aprovar" ao mesmo tempo, um recebe 200 e o outro 409. Isso vale também para pedidos diferentes do mesmo animal: só o primeiro consegue passar o animal de `disponivel` para `adotado`, e o segundo desfaz tudo (rollback) e recebe 409.

### 8.12 Arquivos novos da semana 4

```
web/
├── index.html                  a única página HTML; o React desenha dentro dela
├── vite.config.js              build e, em desenvolvimento, o repasse de /api para :8080
├── nginx.conf                  serve o dist/, repassa /api, cabeçalhos de segurança, fallback da SPA
├── Dockerfile                  node (build) → nginx (só os arquivos prontos)
├── cypress.config.cjs          configuração do Cypress (vídeo, conta do admin)
├── src/
│   ├── main.jsx                ponto de partida: BrowserRouter + SessaoProvider + App
│   ├── App.jsx                 tabela de rotas e o componente Protegida
│   ├── api.js                  o único lugar que chama a API (token, erros, 401)
│   ├── sessao.jsx              contexto da sessão: entrar, sair, papel, recursos do /health
│   ├── rotulos.jsx             "rua_recolhimento" → "Recolhido na rua", datas, idade, porcentagem
│   ├── estilo.css              o visual inteiro (sem biblioteca de componentes)
│   ├── componentes/
│   │   ├── Menu.jsx            links conforme o papel; pedidos em análise; quem está logado; sair
│   │   ├── Aviso.jsx           avisos fixos no rodapé da janela: useAvisar()
│   │   ├── Dialogo.jsx         janela (<dialog>) e DialogoForm, usado em todas as ações da equipe
│   │   ├── FormAnimal.jsx      novo animal e editar dados (o mesmo formulário)
│   │   ├── CampoSenha.jsx      senha com "Mostrar"
│   │   ├── Retrato.jsx         desenho do animal sem foto, na cor do pelo
│   │   ├── Icone.jsx           os ícones em SVG
│   │   ├── PainelAnimal.jsx    painel lateral com os detalhes do animal e "Quero adotar"
│   │   └── Comuns.jsx          useCarregar, Carregado, Cabecalho, Filtro, Busca, Selo, FotoAnimal, Mensagem
│   └── paginas/
│       ├── Catalogo.jsx        /                    cards, filtro por espécie; clique abre o PainelAnimal
│       ├── Sobre.jsx           /sobre               apresentação do abrigo
│       ├── Contato.jsx         /contato             telefone, e-mail, endereço (fictícios)
│       ├── Login.jsx           /login
│       ├── Registrar.jsx       /registrar
│       ├── MinhaArea.jsx       /minha-area          pedidos e adoções numa lista só; cadastro e triagem
│       ├── AbrigoAnimais.jsx   /abrigo/animais      lista com filtro e busca; novo animal
│       ├── AbrigoAnimal.jsx    /abrigo/animais/:id  ficha: editar, status, passagens, saída, procedimentos
│       ├── AbrigoPedidos.jsx   /abrigo/pedidos      triagem, aprovar, recusar, adoções e devoluções
│       ├── AbrigoAdotantes.jsx /abrigo/adotantes    triagem dos adotantes
│       └── Admin.jsx           /admin               indicadores e novo funcionário
└── cypress/
    ├── e2e/                    os quatro cenários
    └── support/e2e.js          entrar, sair, tokenDe, apiCom, unico, gerarCPF
db/seed.sql                     dados de demonstração (D35)
docs/padroes.md                 os padrões: problema, solução, código, consequências
apresentacao/index.html         slides da apresentação (abre direto no navegador)
apresentacao/roteiro.md         sugestão de fala para cada slide, roteiro da demo e perguntas prováveis
```

O `docker-compose.yml` ganhou os serviços `web` (com IP fixo) e `e2e` (perfil `e2e`), e uma rede com faixa de IPs definida (`172.28.0.0/24`), necessária para o IP fixo.

### 8.13 Um clique em "Quero adotar", do botão ao banco

```
Navegador (Catalogo.jsx)        nginx (web)            API (Go)                  Postgres
   │ clique no cartão → painel     │                      │                         │
   │ clique em btn-adotar          │                      │                         │
   │ api('/pedidos', POST,         │                      │                         │
   │   {animal_id: 3})             │                      │                         │
   │── POST /api/pedidos ─────────▶│                      │                         │
   │   Authorization: Bearer ...   │── proxy_pass ───────▶│ Autenticar, RequerPapel │
   │                               │   X-Forwarded-For    │ AdocaoService.Solicitar │
   │                               │   = IP real          │── INSERT pedido ───────▶│
   │                               │                      │   (o animal não muda)   │
   │◀──────────── 201 {pedido} ────│◀─────────────────────│                         │
   │ fecha o painel; aviso         │                      │                         │
   │ "Pedido enviado"              │                      │                         │
   │ o card continua: o animal segue disponível (D42)     │                         │
```

Se a API responder erro (ex.: 422 porque o cadastro não foi preenchido), o `api.js` lança a exceção com a mensagem da API, e a página mostra no componente `Mensagem`. O front não tem nenhuma regra de adoção escrita: só mostra o que a API decidiu.

---

## 9. Como rodar e testar

### 9.1 Subir o sistema

Precisa do Docker Desktop aberto.

```powershell
Copy-Item .env.example .env        # só na primeira vez
docker compose up -d --build       # constrói as imagens e sobe tudo em segundo plano
docker compose ps                  # mostra os contêineres e o estado de cada um
docker compose logs api            # o que a API escreveu no log
```

| O quê | Onde |
|---|---|
| **O sistema (front)** | **http://localhost:3000** |
| API pelo front | http://localhost:3000/api/health |
| API direto | http://localhost:8080/api/health |
| Banco (para os testes) | `localhost:5440`, usuário `adocao`, senha `adocao-senha-local` |

Contas de demonstração (valores de teste, públicos):

| Papel | E-mail | Senha |
|---|---|---|
| Admin | `admin@abrigo.local` | `admin-demo-123` |
| Funcionário | `funcionario@abrigo.local` | `func-demo-123` |
| Adotante, triagem aprovada | `maria@demo.local` ou `carla@demo.local` | `adotante-demo-123` |
| Adotante, triagem pendente, mora em apartamento | `joao@demo.local` | `adotante-demo-123` |
| Adotante, triagem aprovada, sem histórico (conta do professor) | `professor@demo.local` | `12345678` |

**Rodar em outra máquina** (ex.: o computador de um colega): instalar o Docker Desktop, `git clone` do repositório e os mesmos comandos acima. Não precisa de Go nem de Node.

### 9.2 Parar, recomeçar, apagar

| Comando | O que acontece com os dados |
|---|---|
| `docker compose stop` | Para os contêineres. Dados ficam |
| `docker compose down` | Remove os contêineres. Dados ficam no volume `dados-pg` |
| `docker compose down -v` | Remove contêineres **e o volume**. Dados somem; na próxima subida o `init.sql` roda de novo |
| `docker compose up -d --build api` | Reconstrói e reinicia só a API (depois de mudar o código Go) |

### 9.3 Rodar os testes

```powershell
cd api
go test ./...                                   # unidade; os de integração são pulados
```

Com integração (precisa do banco do Compose de pé):

```powershell
$env:TEST_DATABASE_URL = "postgres://adocao:adocao-senha-local@localhost:5440/adocao_teste?sslmode=disable"
go test ./... "-coverpkg=./internal/..." "-coverprofile=coverage.out"
go tool cover "-func=coverage.out"              # cobertura por função e total
go tool cover "-html=coverage.out"              # abre no navegador: verde testado, vermelho não
```

Outras verificações que o CI também faz:

```powershell
gofmt -l .                                      # lista arquivos fora do padrão (vazio = ok)
go vet ./...                                    # erros comuns que compilam mas estão errados
go run golang.org/x/vuln/cmd/govulncheck@latest ./...   # vulnerabilidades conhecidas
```

**Resultado na semana 1:** todos os testes passando, cobertura total de 92%.
**Resultado na semana 2:** todos os testes passando, cobertura total de 91,1%. Caiu um pouco porque entrou muito código novo; continua bem acima do mínimo de 60% do CI.
**Resultado na semana 3:** todos os testes passando, cobertura total de 90,0%.

Front-end:

```powershell
cd web
npm ci                     # instala exatamente o package-lock.json
npm run build              # gera web/dist; falha se algum .jsx tiver erro
npm audit --omit=dev       # vulnerabilidades conhecidas nas dependências do front
npm run dev                # modo de desenvolvimento em http://localhost:5173 (a API precisa estar no Docker)
```

Testes ponta a ponta (com o sistema de pé):

```powershell
docker pull cypress/included:16.4.0           # só na primeira vez; a imagem é grande (E15)
docker compose --profile e2e run --rm e2e     # roda os 4 cenários; vídeos em web/cypress/videos
```

Os E2E criam animais e contas novas a cada execução. Para voltar aos dados de demonstração antes de apresentar: `docker compose down -v` e `docker compose up -d`.

> **Atenção (erro E13):** a variável `TEST_DATABASE_URL` vale só no terminal em que foi definida. Num terminal novo, defina de novo. Se aparecer `--- SKIP` nos testes de integração, é isso.

### 9.4 Testar a API na mão

Os exemplos com `curl` estão em [docs/api.md](docs/api.md). No Git Bash funcionam direto.

### 9.5 O pipeline de CI

Arquivo: [.github/workflows/ci.yml](.github/workflows/ci.yml). Roda a cada push e pull request na `main`.

| Job | O que faz |
|---|---|
| `backend` | Sobe um Postgres como serviço do GitHub Actions; roda `gofmt`, `go vet`, `govulncheck`, todos os testes (unidade e integração) e falha se a cobertura ficar abaixo de 60%. Guarda o relatório HTML de cobertura como artefato |
| `frontend` | Instala com `npm ci`, roda `npm audit` (falha com vulnerabilidade alta) e `npm run build` |
| `e2e` | Só roda se `backend` e `frontend` passarem. Sobe o `docker compose` completo, espera o `/api/health` pelo nginx, faz o teste de fumaça (login do admin, 401 sem token) e roda os três cenários Cypress. Guarda vídeos e prints como artefato, mesmo quando falha |

O começo do job `e2e` é um **teste de fumaça** (*smoke test*): confere rápido que o sistema montado liga e responde, antes de gastar tempo com o Cypress.

> O repositório ainda não está no GitHub. O CI só roda depois do primeiro push.

### 9.6 Problemas comuns

| Sintoma | Causa provável | O que fazer |
|---|---|---|
| `failed to connect to the docker API` | Docker Desktop fechado | Abrir o Docker Desktop e esperar ficar verde |
| `port is already allocated` ou `bind: ... forbidden` | Outro programa usa a porta | Ver o erro E04 |
| API sai logo depois de subir | Variável faltando ou `JWT_SECRET` curto | `docker compose logs api` mostra o motivo |
| Mudei o `init.sql` e nada mudou | O script só roda com o volume vazio | `docker compose down -v` e subir de novo (apaga os dados), ou aplicar só a mudança com `psql` (seção 5.8, D21) |
| `invalid input value for enum status_animal: "fora_do_abrigo"` | Banco criado antes da semana 2 | `docker compose exec -T db psql -U adocao -d adocao -c "ALTER TYPE status_animal ADD VALUE IF NOT EXISTS 'fora_do_abrigo'"` (repita com `-d adocao_teste`) |
| Testes de integração aparecem como `SKIP` | Falta `TEST_DATABASE_URL` | Definir a variável (9.3) |
| `recusando apagar o banco` | `TEST_DATABASE_URL` aponta para um banco sem `_teste` no nome | Usar `adocao_teste` |
| Login devolve 429 | 5 logins errados em 1 minuto | Esperar 1 minuto, ou reiniciar a API |
| `/api/indicadores` devolve 404 | Feature flag desligada | `FEATURE_INDICADORES=true` no `.env` e `docker compose up -d api` |
| Aprovar devolve 422 "a triagem não aprovou" | Alguma regra da triagem recusou | `GET /api/pedidos/:id/triagem` mostra os motivos |
| `localhost:3000` não abre | O contêiner `web` não subiu | `docker compose ps` e `docker compose logs web` |
| A tela não mudou depois de mexer no front | Imagem antiga do `web` | `docker compose up -d --build web` |
| Os dados de demonstração não aparecem | O banco foi criado antes do `seed.sql` | `docker compose down -v` e subir de novo |
| Fui mandado para o login sozinho | O token venceu (1 hora) | Entrar de novo |
| O Cypress fica parado em "Downloading" | Primeira vez baixando a imagem | Esperar, ou `docker pull` antes (E15) |

### 9.7 Roteiro da demonstração com os dados do seed

Antes: `docker compose down -v` e `docker compose up -d` para começar limpo. Abrir http://localhost:3000.

| # | Quem | O que fazer | O que mostrar |
|---|---|---|---|
| 1 | Visitante | Abrir o catálogo, filtrar por "Gato"; passar por "Sobre nós" e "Contato" | Só animais disponíveis; idade com "aprox."; as páginas públicas |
| 2 | Visitante | Abrir `/abrigo/animais` na barra de endereço | Vai para o login: página protegida |
| 3 | Novo adotante | "Criar conta", preencher o cadastro | Triagem "Pendente"; o cadastro não se autoaprova |
| 4 | Novo adotante | Clicar num animal do catálogo; no painel lateral, "Quero adotar" | Os detalhes sem sair da página; mensagem "Pedido enviado"; o card continua no catálogo |
| 5 | Novo adotante | Abrir `/admin` na barra de endereço | "Você não tem acesso a essa página." |
| 6 | Funcionário | Animais → Novo animal, salvar sem condição de saúde | A API recusa (RN01) e o motivo aparece no próprio formulário |
| 7 | Funcionário | Pedidos (abre em "Todos"), no pedido do João para o Simba | A triagem já aparece, com o motivo (cadastro pendente), o botão "Aprovar" desligado e o aviso de que há outro pedido para o Simba |
| 7b | Funcionário | Aprovar o pedido da Maria para o Simba e confirmar | "Adoção aprovada"; o pedido do João vira Recusado com o motivo "o animal foi adotado por outra pessoa" |
| 8 | Funcionário | Adotantes → aprovar a triagem do novo adotante; Pedidos → aprovar o pedido dele | "Adoção aprovada"; o animal aparece como Adotado |
| 9 | Funcionário | Pedidos → num pedido "Adotado", "Registrar devolução" com motivo | O animal volta a Disponível; a ficha mostra a nova entrada "Devolução de adoção" |
| 10 | Admin | Painel | Indicadores mudaram com a adoção e a devolução de agora |
| 11 | Terminal | `curl -i http://localhost:3000/api/adotantes` | 401 sem token; a API protege mesmo sem a tela |
| 12 | GitHub | Último pipeline, vídeo do Cypress, relatório de cobertura | CI e testes |
| 13 | Código | [docs/padroes.md](docs/padroes.md), o "antes e depois" da triagem | Padrões |

---

## 10. Diário do projeto

Registro cronológico do que foi feito. Use para entender a evolução do sistema.

### 29/11/2026: Leitura do material e planejamento
- Lidos todos os arquivos de `docs-especificacao/`: os três PDFs de slides, o tutorial em Go e o documento de requisitos.
- Criado o [plano.md](plano.md) com escopo, modelo de dados, regras de negócio, arquitetura, padrões, API, autenticação, contêineres, testes, CI, front, cronograma e roteiro de demonstração.
- Identificadas as limitações do tutorial (erro E01).
- Registradas as decisões D01 a D08.
- Criado este guia de estudo.

### 29/11/2026: Revisão do plano para uma versão enxuta
- O plano foi revisto porque o sistema é de uma disciplina e só será demonstrado em sala.
- Cortes e simplificações registrados na decisão D09 e no erro E03. Segurança mantida completa.
- Importação da base de Austin removida do escopo.
- Imagem Docker final passou a ser `scratch`, como nos slides (D08 revisada).
- IDs inteiros em vez de UUID (D10).
- Cronograma passou de 7 para 4 semanas.
- Este guia ganhou: tabela "o básico de segurança", SQL injection, criação das tabelas pelo Postgres, os três níveis de teste do projeto.
- **Próximo passo:** semana 1 (estrutura do repositório, Docker Compose com Postgres, API com `/health`, CI, usuários, JWT e permissões).

### 29/11/2026: Semana 1, fundação e autenticação
**O que foi feito, em ordem:**
1. Repositório Git criado (`git init`), com `.gitignore` (o `.env` fica de fora) e `.env.example` com valores de teste.
2. `db/init.sql` com o esquema completo (todas as tabelas e enums) e `db/banco-teste.sql`.
3. API em camadas: `domain`, `config`, `auth` (bcrypt e JWT), `repository` (interface, Postgres e memória), `service`, `middleware` e `handler`.
4. Rotas: `/health`, `/auth/registrar`, `/auth/login`, `/auth/eu` e `/usuarios`.
5. Testes de unidade, do router (com repositório em memória) e de integração (com Postgres real).
6. `Dockerfile` multi-stage com `scratch`, `.dockerignore` e `docker-compose.yml`.
7. Pipeline de CI no GitHub Actions.
8. Verificação manual com `curl`, como nos slides.
9. `README.md` e `docs/api.md`.

**Problemas que apareceram:** porta do banco ocupada (E04), limite de login bloqueando logins certos (E05), vulnerabilidades no Go 1.27.1 e no quic-go (E06), hash falso inválido (E07), PowerShell quebrando argumentos (E08).

**Decisões novas:** D11 a D16.

**Números:** cobertura total de 92%; imagem da API construída a partir de `scratch`; `govulncheck` sem vulnerabilidades.

**Primeiro commit:** `ca65e71 Semana 1: fundação, autenticação, Docker e CI`. Antes dele, foram removidos um arquivo de cobertura perdido (E08) e criado o `.gitattributes` (E09). O material do professor (`docs-especificacao/`) entrou nesse commit e depois foi tirado de todo o histórico (E16).

**Próximo passo:** semana 2 (animais, entradas, desfechos, procedimentos, máquina de estados com TDD).

### 29/11/2026: Semana 2, animais e o ciclo de vida no abrigo
**O que foi feito, em ordem:**
1. Máquina de estados do status com TDD: primeiro o teste (vermelho, nem compilava), depois o código (verde). Seção 5.7.
2. Novo status `fora_do_abrigo` no domínio e no `init.sql` (D17), aplicado no banco que já existia com `ALTER TYPE` (D21).
3. Domínio: `Animal`, `Entrada`, `Desfecho`, `Procedimento`, os enums e o tipo `Data`.
4. Repository de animais no Postgres (transações e compare-and-set, D18) e em memória.
5. `AnimalService` com as regras RN01, RN02, RN10, RN12, RN13 e RN14.
6. Rotas de animais, entradas, desfechos e procedimentos; catálogo com autenticação opcional (D19).
7. Testes de unidade do service, do router (matriz de permissões) e de integração (transação, concorrência, `CHECK` do banco e o fluxo completo de um animal).
8. Verificação manual com `curl` no Docker: cadastro, catálogo, castração, óbito, tentativa de troca de status depois do óbito (409), histórico e adotante tentando cadastrar (403).
9. `docs/api.md` reescrito com as rotas novas; `plano.md` com o novo status e as regras RN13 e RN14.

**Problemas que apareceram:** a regra do endereço do abrigo dava para burlar (E10), dava para trazer de volta um animal que saiu (E11), teste chamando função inexistente (E12). Os dois primeiros foram achados pelos próprios testes, antes de qualquer uso manual.

**Decisões novas:** D17 a D21.

**Números:** cobertura total de 91,1%.

**Próximo passo:** semana 3 (adotantes, triagem com Strategy, pedidos, adoção e devolução com Façade e Observer, indicadores).

**Commit:** `a308cae Semana 2: animais, entradas, desfechos e procedimentos`.

### 29/11/2026: Semana 3, adoção, triagem e indicadores
**O que foi feito, em ordem:**
1. Domínio da adoção: `Adotante`, `PedidoAdocao`, `Adocao`, `Devolucao`, `Indicadores`, os enums e a validação de CPF com dígitos verificadores.
2. Triagem com Strategy, por TDD: teste vermelho (nem compilava), código verde, e uma refatoração de verdade na mensagem de uma regra.
3. Eventos com Observer: `Publicador`, `LogAuditoria`, `NotificadorAdotante`.
4. Repositórios da adoção (Postgres e memória) e dos indicadores (só Postgres, D28). O `emTransacao` virou uma função compartilhada pelos dois repositórios.
5. `AdotanteService` e `AdocaoService` (Façade), com os 18 testes escritos antes do código.
6. Rotas de adotantes, pedidos, adoções, devoluções e indicadores; feature flag na rota dos indicadores.
7. Testes do router (matriz de permissões, regra de dono, flag desligada, códigos HTTP) e de integração (índice único, rollback da aprovação, recusa, upsert do adotante, fluxo completo com indicadores conferidos à mão).
8. Verificação com `curl` no Docker: pedido sem cadastro (422), cadastro enviando `status_triagem: aprovado` (ficou `pendente`), triagem mostrando o motivo, aprovação com triagem pendente (422), adotante tentando aprovar (403), aprovação, devolução, animal de volta ao catálogo, indicadores para funcionário (403) e para admin (200).
9. `docs/api.md` com as rotas novas e exemplos; `plano.md` com RN15, RN16, a RN09 ajustada e a definição da taxa de reentrada.
10. Corrigido um exemplo de SQL da seção 8.9, que citava uma coluna `observacao` que não existe.

**Problemas que apareceram:** testes de integração pulados por falta da variável de ambiente (E13). O relatório de cobertura mostrou `RecusarPedido` do Postgres sem teste, e o teste foi escrito (seção 5.7).

**Decisões novas:** D22 a D29.

**Números:** cobertura total de 90,0%.

**Próximo passo:** semana 4 (front em React, Cypress, `seed.sql` com dados de demonstração, `docs/padroes.md`, ensaio da demonstração).

**Commit:** `a21b871 Semana 3`.

### 29/11/2026: Semana 4, front-end, dados de demonstração e testes E2E
**O que foi feito, em ordem:**
1. Front em React + Vite ([web/](web/)): `api.js` como ponto único de contato com a API, contexto da sessão, rotas protegidas por papel e as nove páginas. Todos os elementos usados nos testes têm `data-cy`.
2. Dependências com versão exata e `npm audit` sem nenhuma vulnerabilidade.
3. `nginx.conf` com o repasse de `/api`, o fallback da SPA e os cabeçalhos de segurança; `Dockerfile` multi-stage do front.
4. `docker-compose.yml` com os serviços `web` (IP fixo, D31) e `e2e` (Cypress, D36).
5. `db/seed.sql` com os dados de demonstração (D35).
6. Três cenários Cypress e os comandos de apoio.
7. CI com os jobs `frontend` e `e2e`.
8. [docs/padroes.md](docs/padroes.md) com cada padrão em problema, solução, código e consequências, mais os padrões que não usamos e o SOLID.
9. Verificação pelo nginx com `curl`: `/health` com os recursos, os cabeçalhos de segurança, login das contas do seed, indicadores batendo com o seed, catálogo com os 8 disponíveis, e o limite de login resistindo a `X-Forwarded-For` falso.
10. Conferidos, por script, os 42 seletores `data-cy` usados nos testes contra o código das páginas, e as mensagens de erro da API que os testes esperam (com o mesmo JSON que o formulário envia).
11. `README.md` reescrito (como rodar, contas, testes, estrutura) e `plano.md` com os desvios desta semana.

**Problemas que apareceram:** arquivo `.js` com JSX (E14); a imagem do Cypress demorando muito a baixar numa conexão lenta (E15); material do professor publicado no GitHub (E16); 2 testes E2E falhando no primeiro CI por causa de uma função removida no Cypress 16 (E17); depois de alguém sair, a próxima pessoa caía numa página que não era dela (E18). O CI também passou a usar as versões 7 das ações do GitHub (`checkout`, `setup-go`, `setup-node`, `upload-artifact`), que rodam em Node 24; as versões antigas usavam Node 20, descontinuado.

**Decisões novas:** D30 a D41.

**Ajustes pedidos depois da primeira versão:**
- O sistema passou a se chamar **Adote Pet** (menu, título da aba e documentos).
- Novas páginas públicas "Sobre nós" e "Contato", com dados fictícios (D39).
- Clicar num animal do catálogo abre um painel lateral com todos os detalhes e o botão "Quero adotar" no fim (D38, seção 5.10). O teste Cypress do fluxo de adoção foi ajustado para usar o painel.
- Conferido no navegador: o painel abre para visitante (com o convite para criar conta) e para adotante (com o botão), fecha com Esc, o pedido funciona, e o erro da API aparece dentro do painel.

**Depois da publicação no GitHub:**
- O primeiro CI completo achou 2 problemas reais, corrigidos (E17 e E18). Com eles, o pipeline ficou **todo verde, com os 5 testes Cypress passando**.
- Conta do professor no seed (D40) e visual novo do site (D41).
- Apresentação em slides em [apresentacao/index.html](apresentacao/index.html): um único arquivo HTML, sem nada baixado da internet (a mesma ideia da CSP, e funciona sem rede no dia). Abre com dois cliques. Navega com as setas, espaço ou os botões no canto; `F` liga a tela cheia. Os slides têm sempre 1600x900 e são escalados para caber em qualquer tela, como um projetor.
- Sequência dos slides: problema → perfis → jornada da adoção → arquitetura → contêineres → camadas → API → segurança → estados do animal → padrões → testes → CI → front-end → contas de demonstração → aprendizados.
- Os números dos slides vieram do próprio projeto, medidos na hora: 117 funções de teste e 162 subtestes em Go, cobertura de 90,0%, 27 rotas, cerca de 3,6 mil linhas de Go na aplicação e 2,5 mil de testes, 5 cenários Cypress. Os estados e as regras de triagem citados foram conferidos com `domain/status.go` e `triagem/triagem.go`. Se o código mudar, refazer a contagem com o comando da seção 9.3.

- Roteiro de fala em [apresentacao/roteiro.md](apresentacao/roteiro.md): uma sugestão de fala para cada slide, com tempo estimado (cerca de 15 minutos, mais a demonstração), a demo ao vivo encaixada no slide 15 e respostas para perguntas prováveis.
- Ao escrever o roteiro, cada afirmação foi conferida no código e apareceram três erros nos slides, já corrigidos:
  - **Cobertura.** O mínimo exigido pelo CI é 60% (`COBERTURA_MINIMA`); 90% é o valor alcançado.
  - **Aprovação.** Ela **não** "encerra os outros pedidos do animal", porque esses pedidos nem podem existir: pela RN07, um animal tem no máximo um pedido em análise, já que fica reservado no primeiro pedido e o índice único parcial barra um segundo. A aprovação é uma transação só: pedido aprovado, adoção criada, desfecho da entrada e animal adotado. *(Isso mudou depois, com a decisão D42: o pedido deixou de reservar o animal, e a aprovação passou a recusar os outros pedidos dele.)*
  - **Comando do Cypress.** O slide de contêineres dizia `docker compose --profile e2e run --rm cypress`, mas o serviço no `docker-compose.yml` se chama `e2e`; corrigido para `run --rm e2e`.
  - **Lição:** texto de apresentação também precisa ser conferido com o código, como um teste.

### 30/11/2026: O pedido deixa de reservar o animal

- Mudança pedida: o animal fica no catálogo até a aprovação, e todas as solicitações aparecem para a equipe (decisão D42).
- Código: `status.go` (`disponivel → adotado`), `init.sql` (índice novo), repositórios Postgres e em memória (o pedido não mexe no animal; a aprovação recusa os concorrentes; a recusa não mexe no animal), `AdocaoService`, `AbrigoPedidos.jsx` (abre em "Todos" e avisa sobre pedidos concorrentes).
- Seed: o Simba volta a `disponivel` e ganha um segundo pedido em análise, da Maria, para a demo mostrar a disputa.
- Testes: unidade e integração novos para pedidos concorrentes; o cenário Cypress de adoção agora confere que o card continua no catálogo depois do pedido e some depois da aprovação. Cobertura total: 90,4%. Os números dos slides foram refeitos: 120 funções de teste e 164 subtestes.
- Slides, roteiro, `docs/api.md`, `docs/padroes.md`, `plano.md` (HU05, RN07, RN08) e README atualizados.
- Quem já tinha o banco de pé precisa de `docker compose down -v` e `docker compose up -d`, porque o índice novo está no `init.sql`, que só roda na primeira subida.

### 30/11/2026: Motivo da recusa opcional

- A equipe pode recusar um pedido sem escrever motivo (decisão D43). API, tela, testes, `docs/api.md` e `plano.md` atualizados. Cobertura total: 90,3%.
- Slide 15 (Demonstração): o "roteiro sugerido" saiu, e no lugar entrou o link do vídeo de demonstração no Google Drive, que abre em outra aba.
- Slide 15: a tabela de perfis saiu (o conteúdo fica só no slide 3). O slide ficou com um texto breve sobre a demonstração (o gestor cadastra um animal, o adotante pede a adoção e o gestor aprova) e o link do vídeo. O roteiro de fala segue o mesmo fluxo.
- Revisão da apresentação: a lista de códigos de erro do slide 8 ganhou o `422`, que a API usa para regra de negócio violada; as linhas de teste foram recontadas (2,6 mil, sem linhas vazias, o mesmo critério das 3,6 mil da aplicação); o roteiro do slide 15 passou a falar do vídeo e da tabela de perfis.
- Slide 15: a tabela com e-mails e senhas das contas de demonstração saiu (elas continuam no README). No lugar, uma tabela simples com os três perfis (administrador, funcionário e adotante) e o que cada um pode fazer.

### 03/12/2026: Revisão de usabilidade e visual novo

- O portal foi usado com cada perfil, e cada problema achado foi corrigido (decisões D44 e D45, erros E19 a E22).
- Avisos: ficam fixos no rodapé da janela e aparecem mesmo para quem rolou a página. Toda lista trata "carregando", "vazio" e falha com "Tentar de novo".
- Visitante que escolhe um animal e cria a conta volta para o mesmo animal depois de preencher o cadastro.
- API: uma mensagem nova, "escolha o motivo da devolução", no lugar da lista de códigos.
- Testes: cenário novo [sessao.cy.js](web/cypress/e2e/sessao.cy.js) (senha errada, sair, sessão vencida, criar conta a partir de um animal); os de adoção e devolução seguem o fluxo novo.
- Apresentação: o slide de testes passou de 5 para 10 cenários de ponta a ponta.

**Próximo passo:** ensaiar a apresentação junto com a demonstração (seção 9.7). Antes, `docker compose down -v` e `docker compose up -d` para voltar aos dados do seed.

---

## 11. Glossário

| Termo | Significado |
|---|---|
| **1:N** | Relação "um para muitos": um animal tem muitas entradas |
| **ADR** | *Architecture Decision Record*: registro de uma decisão com contexto e motivo |
| **API** | Interface que um programa oferece para outros programas usarem |
| **Bcrypt** | Função de hash lenta, feita para senhas |
| **Branch** | Ramo de desenvolvimento no Git |
| **CEP** | Código postal; guardado separado do endereço para poder validar |
| **Atribuição em massa** | Ataque em que o cliente manda um campo que não deveria poder mudar (ex.: `status_triagem`) |
| **CI / CD** | Integração Contínua / Deployment Contínuo |
| **Dígito verificador** | Dígito calculado a partir dos outros, que denuncia erro de digitação (os 2 últimos do CPF) |
| **Evento** | Aviso de que algo aconteceu (ex.: "adoção aprovada"), entregue aos assinantes |
| **Façade** | Padrão estrutural: uma porta simples para um conjunto complicado (`AdocaoService`) |
| **Índice parcial** | Índice que vale só para as linhas que passam numa condição (`WHERE status = 'em_analise'`) |
| **Observer** | Padrão comportamental: quem publica não conhece quem ouve; os assinantes se inscrevem |
| **Strategy** | Padrão comportamental: variações de um comportamento viram objetos trocáveis (as regras de triagem) |
| **Upsert** | Inserir ou, se já existir, atualizar (`INSERT ... ON CONFLICT DO UPDATE`) |
| **Autenticação opcional** | Rota que aceita visitante sem token, mas usa o papel quando há um token válido (e recusa um token inválido) |
| **Claim** | Uma informação dentro do JWT (`sub`, `exp`, `role`) |
| **Commit / Rollback** | Confirmar / desfazer tudo o que uma transação fez |
| **Compare-and-set** | Gravar só se o valor ainda é o que foi lido (`WHERE status = 'disponivel'`); evita sobrescrever a mudança de outra pessoa |
| **Condição de corrida** | Bug que depende da ordem em que duas operações simultâneas acontecem |
| **DTO** | *Data Transfer Object*: struct só para o formato do pedido ou da resposta (ex.: `novoAnimalRequest`) |
| **Generics** | Funções que funcionam com qualquer tipo (`func aplicar[T any]`) |
| **LEFT JOIN** | Junta duas tabelas mantendo as linhas da primeira mesmo sem par na segunda (entrada sem desfecho) |
| **Máquina de estados** | Conjunto de estados e das transições permitidas entre eles |
| **PATCH** | Método HTTP para alterar só parte de um registro |
| **Vermelho, verde, refatorar** | As três etapas do TDD: teste falhando, código mínimo que passa, melhoria sem mudar o comportamento |
| **Contêiner** | Processo isolado que roda uma imagem |
| **CORS** | Regra do navegador sobre quais sites podem chamar a API |
| **CRLF / LF** | Marcas de fim de linha: Windows usa CRLF (`\r\n`), Linux usa LF (`\n`) |
| **.gitattributes** | Arquivo que diz ao Git como tratar cada tipo de arquivo (fim de linha, binário) |
| **Cobertura** | % do código executado pelos testes |
| **Desfecho** | Como uma entrada terminou: adoção, transferência, óbito, devolução ao tutor |
| **E2E** | *End-to-end*: teste do sistema inteiro pela interface |
| **Enum** | Tipo com lista fixa de valores (ex.: sim, não, desconhecido) |
| **Feature flag** | Interruptor que liga ou desliga uma funcionalidade |
| **Força bruta** | Ataque que testa muitas senhas seguidas até acertar |
| **govulncheck** | Ferramenta oficial do Go que procura vulnerabilidades conhecidas nas dependências que o código usa |
| **Healthcheck** | Verificação periódica de que um serviço está respondendo (`pg_isready` no banco, `/api/health` na API) |
| **httptest** | Pacote do Go que simula requisições HTTP nos testes, sem abrir porta |
| **Raiz de composição** | O único lugar que cria as classes concretas e as injeta (aqui, o `main.go`) |
| **Smoke test** | Teste rápido que só confere se o sistema montado liga e responde |
| **Table-driven test** | Teste que roda a mesma verificação para uma tabela de casos |
| **Teste de regressão** | Teste escrito para um bug encontrado, garantindo que ele não volta |
| **TestMain** | Função que roda uma vez antes dos testes de um pacote, para preparar o ambiente |
| **Timing attack** | Ataque que descobre informação medindo quanto tempo a resposta demora |
| **Toolchain** | A versão do compilador Go usada para construir o projeto |
| **X-Forwarded-For** | Cabeçalho em que proxies informam o IP original do cliente |
| **Flaky** | Teste que passa ou falha sem o código mudar |
| **GoF** | *Gang of Four*: os quatro autores do livro de padrões de projeto (1994) |
| **Handler** | Função que trata uma rota HTTP |
| **Hash** | Transformação sem volta de um dado |
| **Imagem Docker** | Pacote pronto para virar contêiner |
| **Injeção de dependência** | Passar as dependências de fora para dentro (pelo construtor), em vez de criá-las dentro |
| **JWT** | Token assinado que identifica o usuário |
| **Lint** | Ferramenta que aponta problemas de estilo e erros comuns sem rodar o código |
| **Middleware** | Função que roda antes do handler |
| **Migração** | Arquivo que muda a estrutura do banco de forma versionada (não usado aqui; usamos `init.sql`) |
| **Mock** | Objeto falso usado em testes |
| **Pipeline** | Sequência de etapas automáticas do CI |
| **Reentrada** | Animal que volta ao abrigo depois de já ter passado por ele |
| **Repository** | Camada que esconde os detalhes do banco |
| **Seed** | Dados iniciais carregados no banco |
| **Service** | Camada com as regras de negócio |
| **SOLID** | Cinco princípios de projeto orientado a objetos |
| **SQL injection** | Ataque em que texto digitado vira comando SQL; evitado com consultas parametrizadas |
| **scratch** | Imagem Docker vazia, usada como base mínima |
| **SPA** | *Single Page Application*: front que carrega uma vez e troca de tela sem recarregar |
| **TDD** | Escrever o teste antes do código |
| **Transação** | Grupo de operações no banco que acontecem todas ou nenhuma |
| **Triagem** | Avaliação do adotante (ou da saúde do animal na entrada) |
| **Trunk** | O ramo principal (`main`) |
| **Volume** | Armazenamento do Docker que sobrevive ao contêiner |
| **YAGNI** | *You Aren't Gonna Need It*: não construa o que ainda não é necessário |
| **Build** | Transformar o código-fonte no que vai rodar (`npm run build` gera os `.js` e `.css` finais) |
| **Clickjacking** | Pôr um site invisível por cima de outro para enganar o clique; evitado com `frame-ancestors 'none'` |
| **Componente** | Função do React que devolve um pedaço da tela |
| **Contexto (React)** | Jeito de deixar um valor (a sessão) disponível para qualquer componente sem passá-lo de mão em mão |
| **CSP** | *Content Security Policy*: cabeçalho que diz ao navegador de onde a página pode carregar scripts, estilos e imagens |
| **`data-cy`** | Atributo usado só pelos testes Cypress para achar elementos, independente do visual |
| **Estado (React)** | Valor que o componente lembra; quando muda, a tela é redesenhada |
| **Drawer (gaveta)** | Painel que desliza da lateral por cima da página, sem trocar de página |
| **`role="dialog"`** | Atributo que avisa o leitor de tela que uma janela abriu por cima da página |
| **Fallback da SPA** | Entregar o `index.html` para qualquer endereço desconhecido, para o React decidir a tela |
| **Hook** | Função do React que começa com `use` (`useState`, `useEffect`, `useCarregar`) |
| **JSX** | HTML escrito dentro do JavaScript; precisa ser traduzido no build |
| **nginx** | Servidor web que entrega arquivos e repassa requisições para outro serviço |
| **`npm ci`** | Instala exatamente as versões do `package-lock.json`, sem atualizar nada |
| **Origem** | Protocolo + endereço + porta (`http://localhost:3000`); mesma origem = "o mesmo site" para o navegador |
| **Perfil (Compose)** | Grupo de serviços que só sobe quando pedido (`--profile e2e`) |
| **Proxy reverso** | Servidor que recebe a requisição no lugar de outro e a repassa (o nginx na frente da API) |
| **`sessionStorage`** | Armazenamento do navegador que dura até a aba fechar |
| **XSS** | *Cross-Site Scripting*: injetar um script que roda na página de outra pessoa |

---

## 12. Perguntas para revisar

Tente responder sem olhar. As respostas estão nas seções indicadas.

**Escopo e dados**
1. Por que animal e entrada são tabelas separadas? *(2.4, D03)*
2. Por que a castração tem três estados e não dois? *(2.2)*
3. Quais problemas da base de Austin viraram regras do sistema? *(2.2)*

**API e segurança**
4. Qual a diferença entre 401 e 403? E entre 400 e 422? *(5.1)*
5. Qual a diferença entre autenticação e autorização? *(5.2)*
6. Por que guardar o hash da senha e não a senha? Por que bcrypt? *(5.2)*
7. O conteúdo de um JWT é secreto? *(5.2)*
8. Por que o middleware de papel não basta e é preciso a "regra de dono"? *(5.2)*
8a. Para que serve o limite de tentativas de login? E a mensagem única "credenciais inválidas"? *(5.2)*
8b. O que é SQL injection e como o projeto evita? *(5.2)*

**Princípios e padrões**
9. Explique cada letra do SOLID com um exemplo do sistema. *(5.3)*
10. Que problema o Strategy resolve na triagem? *(5.4)*
11. Por que Decorator, Command e Memento não foram usados? *(5.4, D06)*
12. O que significa "padrão é meio, não meta"? *(5.3)*

**Docker**
13. Qual a diferença entre imagem e contêiner? *(5.5)*
14. Por que `EXPOSE` não substitui `-p`? *(5.5)*
15. O que muda entre parar e remover um contêiner? *(5.5)*
16. Por que copiar `go.mod` antes do resto do código no Dockerfile? *(5.5)*
17. Por que `localhost:8080` não funciona dentro de um contêiner? *(E01)*
17a. Por que dá para usar `FROM scratch` com Go? O que falta nessa imagem? *(5.5, D08)*
17b. Por que mudar o `init.sql` exige `docker compose down -v`? *(5.5)*

**Engenharia em geral**
17c. Por que o plano foi enxugado e por que a segurança ficou de fora dos cortes? *(D09, E03)*

**Código da semana 1**
17d. Por que o `main.go` é o único arquivo que menciona `UsuarioPostgres`? Que princípio isso aplica? *(8.2)*
17e. Descreva tudo o que acontece entre a chegada de `POST /api/usuarios` e a resposta 201. *(8.3)*
17f. Por que o login roda o bcrypt mesmo quando o e-mail não existe? *(5.2, 8.4)*
17g. Por que a API não acredita no cabeçalho `X-Forwarded-For` de qualquer um? *(5.2)*
17h. Como testar que um token expira em 1 hora sem esperar 1 hora? *(5.7)*
17i. Por que o teste de integração se recusa a rodar num banco sem `_teste` no nome? *(D12)*
17j. O bug do limite de login (E05) não foi pego pelos testes automáticos. Por quê? Como ele foi encontrado? *(E05)*
17k. O `govulncheck` achou vulnerabilidades sem que o nosso código tivesse erro. Como isso é possível? *(E06)*
17l. Quais regras de negócio o próprio banco já garante, e por que validar também no service? *(8.6)*

**Código da semana 2**
17m. Desenhe a máquina de estados do status. Por que um animal reservado não pode ir para tratamento? *(5.4)*
17ba. Por que o pedido deixou de reservar o animal? O que garante que um animal não seja adotado duas vezes, se vários pedidos podem ficar em análise? *(D42)*
17n. Por que existe o status `fora_do_abrigo` se o desfecho já diz que o animal saiu? *(D17)*
17o. Dois funcionários mudam o status do mesmo animal ao mesmo tempo. O que acontece, e qual linha de SQL garante isso? *(5.8, D18)*
17p. Por que registrar um desfecho precisa de uma transação? O que daria errado sem ela? *(5.8, 8.9)*
17q. Por que um token inválido no catálogo dá 401, e não "visitante"? Por que um animal em tratamento dá 404 para visitante, e não 403? *(D19)*
17r. A máquina de estados aceita `fora_do_abrigo → disponivel`. Por que, então, a troca manual de status recusa? *(E11, D20)*
17s. O que foi o "vermelho" no TDD da máquina de estados? A etapa de refatorar é obrigatória? *(5.7)*
17t. Num `PATCH`, como o Go diferencia "campo não enviado" de "campo enviado como `false`"? *(5.9)*
17u. Como acrescentar um valor a um enum num banco que já tem dados, sem apagar nada? *(5.8, D21)*

**Código da semana 3**
17v. Mostre como seria a triagem sem o Strategy. O que muda para acrescentar uma regra, antes e depois? *(5.4)*
17w. Por que o avaliador roda todas as regras em vez de parar na primeira que recusa? *(5.4, D22)*
17x. Quem o `AdocaoService` avisa quando uma adoção é aprovada? Como ele sabe? *(5.4, Observer)*
17y. Por que o evento só é publicado depois da transação? *(D27)*
17z. O que a Façade esconde do handler na aprovação? Qual o risco de uma Façade grande demais? *(5.4)*
17aa. Um adotante manda `"status_triagem": "aprovado"` no cadastro. Quais são as duas barreiras que impedem a autoaprovação? *(5.2)*
17ab. Como o `GET /pedidos` garante que um adotante não vê os pedidos de outro, se a rota aceita qualquer usuário logado? *(5.2)*
17ac. Se alguém mudar o status do animal direto no banco, o que ainda impede dois pedidos em análise para ele? *(5.8)*
17ad. Como a taxa de reentrada é calculada, e por que a definição do plano foi ajustada? *(5.8, D26)*
17ae. O que acontece com a rota `/indicadores` quando a feature flag está desligada? *(5.6, D29)*
17af. Na triagem, como foi a etapa "refatorar" do TDD, e por que os testes deram segurança para fazê-la? *(5.7)*
17ag. Um `go test` respondeu `ok`, mas os testes de integração não rodaram. Como perceber isso? *(E13)*

**Código da semana 4**
17ah. O que é uma SPA, e por que o nginx precisa do `try_files $uri /index.html`? *(5.10)*
17ai. O que significa "a tela é função do estado" no React? *(5.10)*
17aj. O front esconde a página `/admin` de um adotante. Por que isso não é segurança? O que é, então? *(5.10, D37)*
17ak. Por que existe um único `api.js` em vez de cada página chamar `fetch`? O que ele faz num 401? *(5.10)*
17al. Por que front e API na mesma origem dispensam o CORS? *(5.10, D30)*
17am. Com o nginx na frente, o que aconteceria com o limite de login sem o `X-Forwarded-For`? E se a API confiasse no cabeçalho de qualquer um? *(5.2, D31)*
17an. Para que serve a CSP, se o React já escapa o texto? *(5.2)*
17ao. Por que o token fica no `sessionStorage`? Qual seria a opção mais protegida, e por que não foi usada? *(5.2, D32)*
17ap. Por que o seed usa datas como `now() - interval '40 days'` e termina com `setval`? *(D35)*
17aq. Por que os testes Cypress usam `data-cy` em vez de classes CSS? *(5.7)*
17ar. Cite três cuidados que deixam os testes E2E não-flaky. *(5.7)*
17as. Por que o teste de devolução prepara a adoção pela API em vez de pela tela? *(5.7)*
17at. Por que o Cypress roda em contêiner, e por que a `baseUrl` é `http://web`? *(5.7, D36)*
17au. Como o catálogo abre e fecha o painel lateral sem trocar de página? Por que ele não precisa chamar a API de novo? *(5.10, D38)*
17av. Que cuidados de acessibilidade uma janela por cima da página precisa ter? *(5.10)*
17aw. Por que os dados de contato usam o domínio `.local`? *(D39)*
17az. Por que o adotante caía no catálogo depois que o admin saía? Por que inverter a ordem no "Sair" não resolveu? *(E18)*
17ay. Dois testes E2E falharam só no CI. O que era `Cypress.env()`, por que foi removido e o que entrou no lugar? *(E17)*
17ax. Um arquivo foi publicado no GitHub por engano. Por que um commit apagando o arquivo não resolve? O que resolve? *(E16)*

**CI e testes**
17bb. Por que o handler de recusa trata `io.EOF` de um jeito e JSON quebrado de outro? *(D43)*
18. O que é integração contínua e que problema ela resolve? *(5.6)*
19. Para que servem as feature flags? *(5.6)*
20. Por que não escrever só testes E2E? *(5.7)*
21. O que torna um teste flaky e como evitar? *(5.7)*
22. Por que olhar cobertura de branches além da de comandos? *(5.7)*
23. Descreva o ciclo do TDD. *(5.7)*
24. Como os mocks dependem do princípio de inversão de dependência? *(5.7)*
