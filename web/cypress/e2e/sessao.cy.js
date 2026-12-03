import { gerarCPF, unico } from '../support/e2e.js'

// Cenário 4: entrar, sair e sessão vencida, com os avisos certos.
describe('Sessão', () => {
  const senha = 'senha-e2e-123'
  let email
  beforeEach(() => {
    email = `sessao${unico()}@teste.local`
    cy.request('POST', '/api/auth/registrar', { email, senha })
  })

  it('senha errada mostra o motivo e mantém o e-mail digitado', () => {
    cy.visit('/login')
    cy.get('[data-cy=login-email]').type(email)
    cy.get('[data-cy=login-senha]').type('senha-errada')
    cy.get('[data-cy=login-entrar]').click()
    cy.get('[data-cy=mensagem]').should('contain', 'E-mail ou senha incorretos')
    cy.get('[data-cy=login-email]').should('have.value', email)
  })

  it('sair de uma página protegida volta ao catálogo com a confirmação (E19)', () => {
    cy.entrar(email, senha)
    cy.location('pathname').should('eq', '/minha-area')
    cy.get('[data-cy=sair]').click()
    cy.get('[data-cy=mensagem]').should('contain', 'Você saiu da sua conta')
    cy.location('pathname').should('eq', '/')
    cy.reload()
    cy.get('[data-cy=card-animal]').should('exist')
    cy.get('[data-cy=mensagem]').should('not.exist') // o aviso não volta ao recarregar
  })

  it('quem já entrou não vê a tela de login (E20)', () => {
    cy.entrar(email, senha)
    cy.location('pathname').should('eq', '/minha-area')
    cy.visit('/login')
    cy.location('pathname').should('eq', '/minha-area')
  })

  it('sessão vencida avisa, e depois do login a pessoa volta para onde estava', () => {
    cy.entrarComoAdmin()
    cy.location('pathname').should('eq', '/admin')
    cy.window().then((w) => {
      const sessao = JSON.parse(w.sessionStorage.getItem('sessao-abrigo'))
      w.sessionStorage.setItem('sessao-abrigo', JSON.stringify({ ...sessao, token: 'vencido' }))
    })
    cy.get('[data-cy=menu-animais]').click()
    cy.get('[data-cy=mensagem]').should('contain', 'Sua sessão expirou')
    cy.location('pathname').should('eq', '/login')
    cy.env(['adminEmail', 'adminSenha']).then(({ adminEmail, adminSenha }) => {
      cy.get('[data-cy=login-email]').type(adminEmail)
      cy.get('[data-cy=login-senha]').type(adminSenha, { log: false })
    })
    cy.get('[data-cy=login-entrar]').click()
    cy.location('pathname').should('eq', '/abrigo/animais')
  })

  it('visitante escolhe um animal, cria a conta, se cadastra e volta ao mesmo animal', () => {
    cy.visit('/')
    cy.get('[data-cy=card-animal]').first().click()
    cy.get('[data-cy=painel-animal] h2').invoke('text').then((nome) => {
      cy.get('[data-cy=painel-animal]').contains('a', 'Crie uma').click()
      cy.get('[data-cy=registrar-email]').type(`novo${unico()}@teste.local`)
      cy.get('[data-cy=registrar-senha]').type(senha)
      cy.get('[data-cy=registrar-enviar]').click()
      cy.get('[data-cy=adotante-nome]').type('Pessoa Nova')
      cy.get('[data-cy=adotante-cpf]').type(gerarCPF())
      cy.get('[data-cy=adotante-telefone]').type('84990000000')
      cy.get('[data-cy=adotante-cidade]').type('Natal')
      cy.get('[data-cy=adotante-salvar]').click()
      cy.get('[data-cy=painel-animal] h2').should('have.text', nome)
      cy.get('[data-cy=btn-adotar]').should('be.enabled')
    })
  })
})
