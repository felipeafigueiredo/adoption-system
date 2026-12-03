import { gerarCPF, unico } from '../support/e2e.js'

// Cenário 1 (plano, seção 8.3): o fluxo de adoção inteiro, pela tela.
describe('Fluxo de adoção', () => {
  it('funcionário cadastra, adotante pede, funcionário aprova e o animal fica adotado', () => {
    const id = unico()
    const nomeAnimal = `Bidu ${id}`
    const email = `adotante${id}@teste.local`
    const senha = 'senha-e2e-123'

    // 1. A equipe registra a chegada do animal. Primeiro sem a condição de saúde: a API recusa (RN01).
    cy.entrarComoAdmin()
    cy.get('[data-cy=menu-animais]').click()
    cy.get('[data-cy=btn-novo-animal]').click()
    cy.get('[data-cy=animal-nome]').type(nomeAnimal)
    cy.get('[data-cy=animal-especie]').select('gato')
    cy.get('[data-cy=dialogo-confirmar]').click()
    cy.get('[data-cy=form-animal] [data-cy=mensagem]').should('contain', 'condição de saúde')
    cy.get('[data-cy=entrada-saude]').select('saudavel')
    cy.get('[data-cy=dialogo-confirmar]').click()
    cy.contains('[data-cy=linha-animal]', nomeAnimal).should('contain', 'Disponível')
    cy.sair()

    // 2. A pessoa cria a conta e preenche o cadastro
    cy.visit('/registrar')
    cy.get('[data-cy=registrar-email]').type(email)
    cy.get('[data-cy=registrar-senha]').type(senha)
    cy.get('[data-cy=registrar-enviar]').click()
    cy.location('pathname').should('eq', '/minha-area')
    cy.get('[data-cy=adotante-nome]').type('Pessoa de Teste')
    cy.get('[data-cy=adotante-cpf]').type(gerarCPF())
    cy.get('[data-cy=adotante-telefone]').type('84990000000')
    cy.get('[data-cy=adotante-cidade]').type('Natal')
    cy.get('[data-cy=adotante-salvar]').click()
    cy.get('[data-cy=status-triagem]').should('contain', 'Pendente')

    // 3. Abre o animal no catálogo (painel lateral com os detalhes) e pede a adoção
    cy.visit('/')
    cy.contains('[data-cy=card-animal]', nomeAnimal).click()
    cy.get('[data-cy=painel-animal]').should('contain', nomeAnimal).and('contain', 'Gato')
    cy.get('[data-cy=painel-animal] [data-cy=btn-adotar]').click()
    cy.get('[data-cy=mensagem]').should('contain', 'Pedido enviado')
    cy.contains('[data-cy=card-animal]', nomeAnimal).should('exist') // o pedido não reserva: segue no catálogo
    cy.sair()

    // 4. A equipe vê que a triagem não deixa aprovar, aprova o cadastro e depois o pedido
    cy.entrarComoAdmin()
    cy.get('[data-cy=menu-pedidos]').click()
    cy.contains('[data-cy=pedido]', nomeAnimal).within(() => {
      cy.get('[data-cy=resultado-triagem]').should('contain', 'pendente')
      cy.get('[data-cy=btn-aprovar]').should('be.disabled')
    })
    cy.get('[data-cy=menu-adotantes]').click()
    cy.contains('[data-cy=linha-adotante]', email).find('[data-cy=btn-aprovar-triagem]').click()
    cy.contains('[data-cy=linha-adotante]', email).should('contain', 'Aprovado')
    cy.get('[data-cy=menu-pedidos]').click()
    cy.contains('[data-cy=pedido]', nomeAnimal).find('[data-cy=btn-aprovar]').click()
    cy.get('[data-cy=dialogo-confirmar]').click()
    cy.get('[data-cy=mensagem]').should('contain', 'Adoção aprovada')

    // 5. O animal aparece como adotado na lista do abrigo e sai do catálogo
    cy.get('[data-cy=menu-animais]').click()
    cy.contains('[data-cy=linha-animal]', nomeAnimal).should('contain', 'Adotado')
    cy.sair()
    cy.visit('/')
    cy.get('[data-cy=card-animal]').should('have.length.greaterThan', 0)
    cy.contains('[data-cy=card-animal]', nomeAnimal).should('not.exist')

    // 6. E a pessoa vê a adoção na área dela
    cy.entrar(email, senha)
    cy.get('[data-cy=minha-adocao]').should('contain', nomeAnimal)
  })
})
