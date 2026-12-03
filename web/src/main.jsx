import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import { AvisoProvider } from './componentes/Aviso.jsx'
import { SessaoProvider } from './sessao.jsx'
import App from './App.jsx'
import './estilo.css'

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <BrowserRouter>
      <AvisoProvider>
        <SessaoProvider>
          <App />
        </SessaoProvider>
      </AvisoProvider>
    </BrowserRouter>
  </StrictMode>,
)
