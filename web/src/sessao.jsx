import { createContext, useContext, useEffect, useState } from 'react'
import { api, armazenamento } from './api.js'

// Contexto da sessão: quem está logado e quais recursos opcionais a API ligou.
const SessaoContexto = createContext(null)

export function SessaoProvider({ children }) {
  const [sessao, setSessao] = useState(() => armazenamento.ler())
  const [recursos, setRecursos] = useState({ indicadores: false })

  // O /health diz se a feature flag dos indicadores está ligada.
  useEffect(() => {
    api('/health')
      .then((r) => setRecursos(r.recursos || {}))
      .catch(() => {})
  }, [])

  async function entrar(email, senha) {
    const { token } = await api('/auth/login', { metodo: 'POST', corpo: { email, senha } })
    armazenamento.gravar({ token })
    const usuario = await api('/auth/eu')
    const nova = { token, usuario }
    armazenamento.gravar(nova)
    setSessao(nova)
    return usuario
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
  if (papel === 'funcionario') return '/abrigo/animais'
  if (papel === 'adotante') return '/minha-area'
  return '/'
}
