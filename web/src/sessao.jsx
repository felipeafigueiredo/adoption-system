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

// Para onde cada papel vai depois do login.
export function paginaInicial(papel) {
  if (papel === 'admin') return '/admin'
  if (papel === 'funcionario') return '/abrigo/animais'
  if (papel === 'adotante') return '/minha-area'
  return '/'
}
