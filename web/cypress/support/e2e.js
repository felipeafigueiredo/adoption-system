// Comandos usados pelos testes E2E.
// Regra contra testes flaky: nada de cy.wait(ms). O Cypress espera sozinho
// o elemento aparecer; cada teste cria os próprios dados com nomes únicos.

// Sufixo único por execução, para não colidir com dados de outras rodadas.
export const unico = () => `${Date.now()}${Math.floor(Math.random() * 1000)}`

// CPF válido gerado na hora (dígitos verificadores calculados).
export function gerarCPF() {
  const d = Array.from({ length: 9 }, () => Math.floor(Math.random() * 10))
  const dv = (n) => {
    let s = 0
    for (let i = 0; i < n; i++) s += d[i] * (n + 1 - i)
    const r = (s * 10) % 11
    return r === 10 ? 0 : r
  }
  d.push(dv(9))
  d.push(dv(10))
  return d.join('')
}

// Login pela tela.
Cypress.Commands.add('entrar', (email, senha) => {
  cy.visit('/login')
  cy.get('[data-cy=login-email]').type(email)
  cy.get('[data-cy=login-senha]').type(senha, { log: false })
  cy.get('[data-cy=login-entrar]').click()
  cy.get('[data-cy=usuario-logado]').should('contain', email)
})

Cypress.Commands.add('sair', () => {
  cy.get('[data-cy=sair]').click()
  cy.get('[data-cy=menu-login]').should('be.visible')
})

// Atalho pela API (para preparar dados sem passar pela tela).
// log: false para a senha não aparecer no registro de comandos nem no vídeo.
Cypress.Commands.add('tokenDe', (email, senha) =>
  cy.request({ method: 'POST', url: '/api/auth/login', body: { email, senha }, log: false }).its('body.token'),
)

// Conta do admin, lida da configuração (env do cypress.config.cjs).
// Desde o Cypress 16, valores sensíveis como senhas são lidos com cy.env(),
// que é assíncrono e não expõe a configuração inteira ao navegador (erro E17).
const contaAdmin = () => cy.env(['adminEmail', 'adminSenha'])

Cypress.Commands.add('entrarComoAdmin', () =>
  contaAdmin().then(({ adminEmail, adminSenha }) => cy.entrar(adminEmail, adminSenha)),
)

Cypress.Commands.add('tokenDoAdmin', () =>
  contaAdmin().then(({ adminEmail, adminSenha }) => cy.tokenDe(adminEmail, adminSenha)),
)

Cypress.Commands.add('apiCom', (token, metodo, url, body) =>
  cy.request({ method: metodo, url: `/api${url}`, body, headers: { Authorization: `Bearer ${token}` } }).its('body'),
)
