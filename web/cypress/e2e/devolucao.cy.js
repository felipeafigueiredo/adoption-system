import { gerarCPF, unico } from '../support/e2e.js'

// Cenário 2: devolução. A adoção é preparada pela API (mais rápido e sem depender
// de outras telas); a devolução em si é feita pela tela.
describe('Devolução', () => {
  it('registra a devolução com motivo e o animal volta ao catálogo com nova entrada', () => {
    const id = unico()
    const nomeAnimal = `Rex ${id}`
    const email = `devolve${id}@teste.local`
    const senha = 'senha-e2e-123'

    cy.tokenDe(Cypress.env('adminEmail'), Cypress.env('adminSenha')).then((admin) => {
      cy.apiCom(admin, 'POST', '/animais', {
        nome: nomeAnimal, especie: 'cao', filhote: true, nascimento_estimado: true,
        entrada: { origem: 'rua_recolhimento', condicao_saude: 'saudavel' },
      }).then(({ animal }) => {
        cy.request('POST', '/api/auth/registrar', { email, senha })
        cy.tokenDe(email, senha).then((adotante) => {
          cy.apiCom(adotante, 'PUT', '/adotantes/eu', {
            nome: 'Quem Devolve', cpf: gerarCPF(), telefone: '84990000000', cidade: 'Natal', tipo_moradia: 'casa',
          }).then((cadastro) => {
            cy.apiCom(admin, 'PATCH', `/adotantes/${cadastro.id}/triagem`, { status: 'aprovado' })
            cy.apiCom(adotante, 'POST', '/pedidos', { animal_id: animal.id }).then((pedido) => {
              cy.apiCom(admin, 'POST', `/pedidos/${pedido.id}/aprovar`)
            })
          })
        })
        cy.wrap(animal.id).as('animalId')
      })
    })

    // Pela tela: registrar a devolução
    cy.entrar(Cypress.env('adminEmail'), Cypress.env('adminSenha'))
    cy.get('[data-cy=menu-adotantes]').click()
    cy.contains('[data-cy=adocao]', nomeAnimal).within(() => {
      cy.get('[data-cy=btn-devolucao]').click()
      cy.get('[data-cy=devolucao-enviar]').click() // sem motivo: a API recusa
    })
    cy.get('[data-cy=mensagem]').should('contain', 'motivo')
    cy.contains('[data-cy=adocao]', nomeAnimal).within(() => {
      cy.get('[data-cy=devolucao-motivo]').select('mudanca')
      cy.get('[data-cy=devolucao-detalhe]').type('mudou de cidade')
      cy.get('[data-cy=devolucao-enviar]').click()
    })
    cy.get('[data-cy=mensagem]').should('contain', 'Devolução registrada')
    cy.contains('[data-cy=adocao]', nomeAnimal).should('contain', 'Devolvido')

    // A ficha mostra 2 entradas, a nova com origem "Devolução"
    cy.get('@animalId').then((animalId) => cy.visit(`/abrigo/animais/${animalId}`))
    cy.get('[data-cy=ficha-status]').should('contain', 'Disponível')
    cy.get('[data-cy=entrada]').should('have.length', 2).first().should('contain', 'Devolução de adoção')

    // E o animal voltou ao catálogo público
    cy.sair()
    cy.visit('/')
    cy.contains('[data-cy=card-animal]', nomeAnimal).should('be.visible')
  })
})
