// Configuração do Cypress (testes E2E).
// Roda dentro do contêiner cypress/included (docker compose --profile e2e run --rm e2e),
// então não precisa instalar o Cypress no computador.
module.exports = {
  e2e: {
    baseUrl: process.env.CYPRESS_baseUrl || 'http://localhost:3000',
    supportFile: 'cypress/support/e2e.js',
    specPattern: 'cypress/e2e/**/*.cy.js',
    video: true, // o vídeo vira artefato no CI e serve de "plano B" da demonstração
    viewportWidth: 1280,
    viewportHeight: 800,
    defaultCommandTimeout: 8000,
    env: {
      adminEmail: 'admin@abrigo.local',
      adminSenha: 'admin-demo-123',
    },
  },
}
