import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Em desenvolvimento (npm run dev), o Vite repassa /api para a API na porta 8080.
// No Docker, quem faz esse papel é o nginx (nginx.conf). Nos dois casos o navegador
// fala com uma origem só, então não depende de CORS.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: { '/api': 'http://localhost:8080' },
  },
})
