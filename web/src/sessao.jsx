import { createContext, useContext, useEffect, useState } from 'react'
import { api, armazenamento } from './api.js'
import { useAvisar } from './componentes/Aviso.jsx'

// Contexto da sessão: quem está logado e quais recursos opcionais a API ligou.
const SessaoContexto = createContext(null)

export function SessaoProvider({ children }) {
  const avisar = useAvisar()
  const [sessao, setSessao] = useState(() => armazenamento.ler())
  const [recursos, setRecursos] = useState({}) // vazio até o /health responder

  // O /health diz se a feature flag dos indicadores está ligada.
  useEffect(() => {
    api('/health')
      .then((r) => setRecursos({ indicadores: false, ...r.recursos }))
      .catch(() => {})
  }, [])

  // Token vencido: encerra a sessão sem recarregar a página. A rota protegida manda
  // para o login guardando o caminho, e depois de entrar a pessoa volta para onde estava.
  useEffect(() => {
    function expirou() {
      sair()
      avisar('Sua sessão expirou. Entre de novo para continuar.', 'erro')
    }
    window.addEventListener('sessao-expirada', expirou)
    return () => window.removeEventListener('sessao-expirada', expirou)
  }, [avisar])

  // Só grava a sessão quando já sabe quem é a pessoa: nunca fica pela metade.
  async function entrar(email, senha) {
    const { token } = await api('/auth/login', { metodo: 'POST', corpo: { email, senha }, token: null })
    const usuario = await api('/auth/eu', { token })
    const nova = { token, usuario }
    armazenamento.gravar(nova)
    setSessao(nova)
  }

  function sair() {
    armazenamento.limpar()
    setSessao(null)
  }

  const usuario = sessao?.usuario || null
  const papel = usuario?.papel || ''
  const valor = {
    usuario,
    papel,
    ehEquipe: papel === 'funcionario' || papel === 'admin',
    recursos,
    entrar,
    sair,
  }
  return <SessaoContexto.Provider value={valor}>{children}</SessaoContexto.Provider>
}

export function useSessao() {
  return useContext(SessaoContexto)
}

// Quais áreas cada papel pode abrir (as mesmas regras do App.jsx).
export function podeAbrir(papel, caminho) {
  if (caminho.startsWith('/admin')) return papel === 'admin'
  if (caminho.startsWith('/abrigo')) return papel === 'funcionario' || papel === 'admin'
  if (caminho.startsWith('/minha-area')) return papel === 'adotante'
  return true
}

// Para onde ir depois do login: de volta à página que pediu login, se a pessoa
// pode abri-la; senão, a página inicial do papel. Sem essa checagem, quem entrava
// depois de outra pessoa sair caía numa página que não era dela (erro E18).
export function destinoAposLogin(papel, voltarPara) {
  return voltarPara && podeAbrir(papel, voltarPara) ? voltarPara : paginaInicial(papel)
}

// Para onde cada papel vai depois do login.
export function paginaInicial(papel) {
  if (papel === 'admin') return '/admin'
  if (papel === 'funcionario') return '/abrigo/pedidos'
  if (papel === 'adotante') return '/minha-area'
  return '/'
}
