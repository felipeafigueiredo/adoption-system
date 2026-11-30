# Roteiro da apresentação: Adote Pet

Sugestão de fala para cada um dos 17 slides de [index.html](index.html). Não é para decorar: leia algumas vezes, guarde a ideia de cada slide e fale com as suas palavras. Os trechos entre colchetes são indicações de cena, não fazem parte da fala.

**Tempo total estimado:** cerca de 15 minutos de slides, mais 5 a 8 minutos de demonstração ao vivo no slide 15.

**Antes de começar:**
- Rodar `docker compose down -v` e depois `docker compose up -d`, para começar com os dados de demonstração limpos.
- Deixar abertos: a apresentação em tela cheia (tecla `F`), o sistema em http://localhost:3000 numa aba e o GitHub Actions em outra.
- Navegação: setas ou espaço avançam; seta para a esquerda volta.

---

## 1. Capa: Adote Pet
*(~30 s)*

"Boa tarde. Vou apresentar o **Adote Pet**, um sistema web para abrigos de cães e gatos. Ele acompanha o animal desde que chega ao abrigo até a adoção, passando pela triagem de quem quer adotar e cobrindo também o caso de o animal ser devolvido.

A API foi feita em Go, o banco é PostgreSQL e o front-end é React. Tudo roda em contêineres Docker e é testado automaticamente no GitHub Actions."

---

## 2. Ponto de partida
*(~1 min)*

"Adotar é um compromisso, e o processo de adoção precisa estar à altura disso. Na prática, muitos abrigos enfrentam três problemas.

O primeiro é o **controle disperso**: fichas em papel e planilhas soltas, e fica difícil saber onde cada animal está e por onde já passou.

O segundo é a **triagem sem critério**: sem regras claras, a decisão sobre quem pode adotar fica subjetiva e difícil de justificar.

O terceiro são as **devoluções invisíveis**: quando o animal volta, o histórico se perde e a próxima adoção começa do zero.

A proposta do Adote Pet é resolver os três num sistema só: registrar a vida do animal no abrigo, aplicar a triagem sempre do mesmo jeito e guiar cada adoção do pedido até o desfecho."

---

## 3. Quem usa
*(~1 min)*

"O sistema tem três perfis, e cada um vê apenas a sua área.

O **adotante** cria a conta, preenche o cadastro, navega pelo catálogo e faz o pedido com um clique. Depois, acompanha os pedidos e as adoções.

O **funcionário** é a equipe do abrigo. Cadastra animais, entradas e procedimentos de saúde, avalia a triagem, aprova ou recusa pedidos e registra devoluções.

O **administrador** faz tudo o que a equipe faz. Além disso, cadastra novos funcionários e acompanha um painel de indicadores, como o tempo médio até a adoção.

Um detalhe importante: ninguém se cadastra como funcionário. Quem cria a conta pelo site é sempre adotante, e só o administrador cria funcionários."

---

## 4. A jornada de uma adoção
*(~1 min 15 s)*

"Este é o caminho completo de uma adoção. Cada etapa deixa registro, e o sistema só deixa avançar quando as regras da etapa anterior foram cumpridas.

1. O animal **entra** no abrigo e ganha uma ficha com fotos e procedimentos de saúde.
2. Quando está disponível, aparece no **catálogo** público.
3. Um adotante faz o **pedido**. O animal continua no catálogo, e outras pessoas também podem pedi-lo.
4. A **triagem** avalia o pedido: cadastro, moradia e histórico de devoluções.
5. A equipe **aprova** um dos pedidos. Os outros pedidos daquele animal são recusados na mesma operação.
6. A **adoção** é registrada.

E se a adoção não der certo, a devolução não apaga nada: o animal volta com uma nova entrada e o histórico completo."

---

## 5. Três contêineres, uma rede, um comando
*(~1 min)*

"Agora, como o sistema foi construído. São três contêineres numa rede interna do Docker Compose.

O navegador acessa só o contêiner **web**. É um nginx que serve o React já compilado, coloca os cabeçalhos de segurança e repassa o que começa com `/api` para a API.

A **API** em Go roda numa imagem `scratch`, ou seja, sem sistema operacional, sem shell, e com um usuário sem privilégios. Se alguém explorasse uma falha, não teria nem um terminal para usar.

O **banco** PostgreSQL guarda os dados num volume persistente.

Um detalhe de segurança: a API só confia no IP fixo do nginx para saber o endereço real de quem acessa. Volto a isso no slide de segurança."

---

## 6. Contêineres
*(~1 min)*

"Para subir tudo do zero, são dois comandos: copiar o arquivo de configuração e rodar `docker compose up`.

As imagens são construídas em **duas etapas**. A primeira compila, e a segunda leva só o resultado. Assim, a imagem final fica pequena e sem ferramentas desnecessárias.

A **ordem de subida é garantida**: a API só sobe depois que o banco responde ao healthcheck. Na primeira vez, o banco aplica o schema e os dados de exemplo.

E a **configuração fica fora do código**. Senhas e o segredo do JWT vêm do `.env`, que nunca vai para o repositório. Um `.env.example` documenta cada variável.

Os testes de ponta a ponta também rodam em contêiner, com um terceiro comando."

---

## 7. Cada camada com uma responsabilidade
*(~1 min)*

"Dentro da API, o código é organizado em camadas.

- O **handler** cuida só do HTTP: lê a requisição, valida e devolve JSON com o status certo.
- Os **middlewares** tratam o que vale para várias rotas: autenticação, papel e limite de tentativas.
- O **service** concentra as regras de negócio: pedido, aprovação, devolução e triagem.
- O **domain** define as entidades e os estados válidos.
- O **repository** é o único que fala SQL.

São 27 rotas e cerca de 3.600 linhas de Go, com mais 2.600 linhas de testes.

As dependências são injetadas na montagem do servidor. É isso que permite testar um service com um repositório em memória, sem banco."

---

## 8. Uma API REST pensada por recurso
*(~1 min)*

"Aqui estão algumas das rotas mais importantes.

O **login** troca e-mail e senha por um token que vale uma hora. O **catálogo** é público, mas a equipe também vê os animais indisponíveis.

Algumas rotas mostram regras de negócio:
- **mudar o status** do animal só aceita transições permitidas;
- **salvar o cadastro** do adotante volta a triagem para análise;
- **pedir** um animal não o tira do catálogo: vários adotantes podem pedir o mesmo;
- **aprovar** um pedido só funciona se a triagem permitir, e numa única transação o animal vira adotado e os outros pedidos dele são recusados;
- a **devolução** reabre o animal com uma nova entrada.

A coluna do meio mostra quem pode acessar cada rota, e isso é conferido no servidor.

Os erros vêm sempre no mesmo formato JSON, e cada código HTTP tem um significado: 401 é sem login, 403 é sem permissão, 409 é conflito com o estado atual, 422 é uma regra de negócio que barrou a operação, como a triagem não aprovada, e 429 é excesso de tentativas."

---

## 9. Segurança em cada camada
*(~1 min 30 s)*

"A segurança não ficou só no login. Ela aparece em cada camada.

**Identidade:** as senhas são guardadas com bcrypt, nunca em texto. O token JWT tem expiração obrigatória. E o login dá a mesma resposta para e-mail ou senha errados, para não revelar quais e-mails existem.

**Autorização:** o papel é conferido no servidor, em cada rota. A tela esconde o que você não pode usar, mas quem barra de verdade é a API.

**Abuso:** são no máximo cinco tentativas de login erradas por minuto, por IP. É aqui que entra o proxy confiável que mencionei: se a API aceitasse o IP informado por qualquer um, bastaria inventar um IP a cada tentativa para burlar o limite.

**Navegador:** uma política de conteúdo restritiva e proteção contra a página ser embutida em outro site.

**Infraestrutura e dependências:** a API roda sem root e o banco não fica exposto. A cada envio de código, o CI procura vulnerabilidades conhecidas no Go e no front-end."

---

## 10. O animal tem estados
*(~1 min)*

"Uma parte central das regras de negócio é o ciclo de vida do animal.

Ele pode estar **em tratamento**, **disponível** ou **adotado**. Só existem alguns caminhos entre esses estados. Enquanto há pedidos em análise, o animal segue disponível no catálogo. Só a aprovação o leva para adotado. Se há devolução, ele volta, com uma nova entrada e o motivo registrado.

Qualquer tentativa de pular etapas, como adotar um animal em tratamento, é recusada com uma mensagem clara.

Embaixo estão três regras importantes:
- a triagem é feita por regras, e basta uma reprovada para barrar a aprovação;
- quem altera o cadastro volta para análise, então não dá para ser aprovado e depois mudar os dados;
- um animal, uma adoção: vários adotantes podem pedir o mesmo animal, mas ao aprovar um pedido os outros são recusados na mesma transação. E um índice único no banco impede que a mesma pessoa peça o mesmo animal duas vezes."

---

## 11. Padrões de projeto
*(~1 min 30 s)*

"Os padrões de projeto foram usados onde resolviam um problema real.

- **Strategy:** cada critério da triagem é uma estratégia separada. Uma regra nova entra sem mexer nas outras.
- **State:** uma tabela de transições diz para onde cada estado do animal pode ir. Em vez de `if`s espalhados, a regra fica num lugar só.
- **Observer:** quando uma adoção é aprovada ou devolvida, o sistema publica um evento. O log de auditoria e o aviso ao adotante reagem sem que o serviço de adoção saiba que eles existem.
- **Façade:** o serviço de adoção esconde, atrás de uma interface simples, a coordenação entre pedido, triagem, animal e histórico.
- **Repository com injeção de dependência:** os serviços dependem de interfaces, não do Postgres.
- **Chain of Responsibility:** é a cadeia de middlewares, em que cada elo decide se a requisição segue.

Por trás de tudo estão os princípios SOLID: responsabilidade única, extensão sem modificação e dependência de abstrações."

---

## 12. Testado em três níveis
*(~1 min)*

"O sistema é testado em três níveis.

Os testes de **unidade** cobrem as regras isoladas: triagem, transições de estado, tokens, senhas e o limite de tentativas. Rodam sem banco nem rede.

Os testes de **integração** exercitam as rotas da API contra um PostgreSQL de verdade e conferem permissões, conflitos e transações.

Os testes de **ponta a ponta** usam o Cypress com o sistema inteiro no ar. Eles fazem o cadastro, o pedido, a aprovação e a devolução, e tentam acessos indevidos.

Em números: 120 funções de teste em Go, com 164 cenários, e 90% de cobertura da API. O CI barra qualquer envio abaixo de 60%."

---

## 13. Integração contínua
*(~1 min)*

"Cada envio de código passa por um pipeline no GitHub Actions, em três etapas.

O **backend** confere a formatação, faz análise estática, procura vulnerabilidades, roda todos os testes e mede a cobertura.

O **front-end** instala exatamente as versões do lockfile, audita as dependências e faz o build de produção.

O **sistema completo** sobe os três contêineres e confere o login e o bloqueio sem token. Depois roda o Cypress e guarda vídeos e prints como artefatos.

Se qualquer etapa falha, o envio fica vermelho. Esse pipeline pegou dois problemas reais durante o projeto, que conto no penúltimo slide."

---

## 14. A interface
*(~45 s)*

"O front-end foi feito em React com Vite.

A interface muda conforme quem entra: cada perfil vê só o menu e as páginas que pode usar.

No catálogo, clicar num animal abre um **painel lateral** com todos os detalhes, sem sair da página. No fim do painel fica o botão 'Quero adotar'.

Também houve cuidado com acessibilidade: foco visível, navegação por teclado, Esc fecha o painel e o site respeita quem prefere menos animação. Além disso, há as páginas públicas de Sobre nós e Contato."

---

## 15. Demonstração
*(~30 s de fala + o vídeo)*

"Agora vou mostrar o sistema funcionando. Ele sobe com dados de exemplo: 15 animais em estados variados, pedidos em andamento e um histórico de adoções e devoluções. A tabela resume o que cada perfil pode fazer, e o vídeo mostra os três em ação. As contas de teste estão no README, para quem quiser testar depois."

**[Abrir o vídeo pelo link do slide.]**

**[Se for mostrar ao vivo em vez do vídeo, seguir este roteiro:]**

1. **Como adotante** (`professor@demo.local` / `12345678`): abrir o catálogo, clicar num animal, mostrar o painel e clicar em "Quero adotar". O animal continua no catálogo: o pedido não o reserva.
2. **Como adotante**: digitar `/admin` na barra de endereço. A tela recusa o acesso.
3. **Como funcionário** (`funcionario@abrigo.local` / `func-demo-123`): em Pedidos aparecem todas as solicitações. O Simba tem dois pedidos em análise, do João e da Maria. Abrir "Ver triagem" no do João: a triagem pendente barra a aprovação. Aprovar o da Maria e mostrar que o do João foi recusado com o motivo "o animal foi adotado por outra pessoa". Depois, aprovar o pedido do professor e mostrar o animal como Adotado.
4. **Como funcionário**: em Adotantes, registrar uma devolução com motivo. O animal volta ao catálogo e a ficha mostra a nova entrada.
5. **Como administrador** (`admin@abrigo.local` / `admin-demo-123`): abrir o Painel e mostrar que os indicadores mudaram.
6. **[Se houver tempo]** No GitHub, abrir o último pipeline verde e mostrar o vídeo do Cypress.

**[Voltar para a apresentação.]**

---

## 16. O que a construção ensinou
*(~1 min)*

"Para fechar a parte técnica, quatro aprendizados.

Primeiro, o **teste de ponta a ponta encontra o que o teste unitário não vê**. Quando uma pessoa saía e outra entrava na mesma aba, ela caía numa página que não era dela. O ajuste foi conferir se a pessoa pode abrir a página antes de redirecionar.

Segundo, **ferramentas mudam**. A versão nova do Cypress removeu uma função que usávamos para ler senhas de teste. O pipeline acusou na hora, e a leitura foi refeita do jeito recomendado.

Terceiro, **segurança também é configuração**. O limite de tentativas de login seria inútil se a API acreditasse em qualquer IP informado.

E quarto, **documentar as decisões** com o motivo e as alternativas facilitou revisar e explicar o projeto, inclusive esta apresentação."

---

## 17. Encerramento
*(~20 s)*

"O Adote Pet acompanha cada adoção do começo ao fim, com regras claras, segurança e testes automáticos. O código, os testes e as instruções para rodar estão no GitHub.

Obrigado. Fico à disposição para perguntas."

---

## Perguntas que podem aparecer

- **"Por que Go?"** Gera um executável único, então a imagem Docker fica mínima (`scratch`). Além disso, o Gin e o JWT já eram usados no material da disciplina.
- **"Onde fica o token no navegador?"** No `sessionStorage`: some quando a aba fecha e não vai sozinho em requisições, como faria um cookie. A CSP restritiva reduz o risco de um script injetado lê-lo.
- **"E se o token vazar?"** Ele vale só uma hora. Para revogar antes disso seria preciso uma lista de bloqueio, que ficou fora do escopo.
- **"Por que o adotante pode pedir antes de a triagem ser aprovada?"** É o fluxo natural: a pessoa se cadastra e pede, e a equipe avalia tudo de uma vez. A aprovação é que exige a triagem aprovada.
- **"E se dois adotantes pedirem o mesmo animal?"** Os dois pedidos ficam em análise e a equipe escolhe. Ao aprovar um, os outros são recusados na mesma transação. Se dois funcionários aprovarem pedidos diferentes do mesmo animal ao mesmo tempo, só o primeiro consegue passar o animal de disponível para adotado. O segundo recebe 409 e nada dele é gravado.
- **"E se dois funcionários aprovarem o mesmo pedido ao mesmo tempo?"** A aprovação só altera o pedido se ele ainda estiver "em análise", dentro de uma transação. O segundo recebe 409.
- **"O que é preciso para rodar?"** Só o Docker: copiar o `.env.example` para `.env` e rodar `docker compose up -d`.
