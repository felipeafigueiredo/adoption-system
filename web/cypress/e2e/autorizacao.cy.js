import { unico } from '../support/e2e.js'

// Cenário 3: autorização na tela e na API.
describe('Autorização', () => {
  it('visitante que abre uma página protegida vai para o login', () => {
    cy.visit('/minha-area')
    cy.location('pathname').should('eq', '/login')
    cy.visit('/abrigo/animais')
    cy.location('pathname').should('eq', '/login')
  })

  it('adotante que abre uma página da equipe é redirecionado ao catálogo', () => {
    const email = `curioso${unico()}@teste.local`
    cy.request('POST', '/api/auth/registrar', { email, senha: 'senha-e2e-123' })
    cy.entrar(email, 'senha-e2e-123')

    cy.get('[data-cy=menu-animais]').should('not.exist') // nem aparece no menu
    cy.visit('/abrigo/pedidos')
    cy.location('pathname').should('eq', '/')
    cy.get('[data-cy=mensagem]').should('contain', 'não tem acesso')
    cy.visit('/admin')
    cy.location('pathname').should('eq', '/')
  })

  it('a API também barra, mesmo que alguém pule a tela', () => {
    const email = `direto${unico()}@teste.local`
    cy.request('POST', '/api/auth/registrar', { email, senha: 'senha-e2e-123' })
    cy.request({ url: '/api/adotantes', failOnStatusCode: false }).its('status').should('eq', 401)
    cy.tokenDe(email, 'senha-e2e-123').then((token) => {
      cy.request({ url: '/api/adotantes', headers: { Authorization: `Bearer ${token}` }, failOnStatusCode: false })
        .its('status').should('eq', 403)
    })
  })
})
