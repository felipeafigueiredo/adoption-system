import { useState } from 'react'
import { Link, Navigate, useLocation } from 'react-router-dom'
import { api } from '../api.js'
import { paginaInicial, useSessao } from '../sessao.jsx'
import { Cabecalho, Mensagem } from '../componentes/Comuns.jsx'
import CampoSenha from '../componentes/CampoSenha.jsx'

// Cria uma conta de ADOTANTE. Contas de funcionário só o admin cria (no Painel).
export default function Registrar() {
  const { usuario, entrar } = useSessao()
  const { state } = useLocation()
  const [email, setEmail] = useState('')
  const [senha, setSenha] = useState('')
  const [erro, setErro] = useState(null)
  const [enviando, setEnviando] = useState(false)

  // Conta criada: segue para o cadastro, levando junto o animal que a pessoa queria (state).
  if (usuario) return <Navigate to={paginaInicial(usuario.papel)} replace state={state} />

  async function enviar(e) {
    e.preventDefault()
    setEnviando(true)
    setErro(null)
    try {
      await api('/auth/registrar', { metodo: 'POST', corpo: { email, senha } })
      await entrar(email, senha)
    } catch (falha) {
      setErro(falha.message)
      setEnviando(false)
    }
  }

  return (
    <section className="estreito">
      <Cabecalho titulo="Criar conta" texto="Para pedir a adoção de um animal." />
      <form onSubmit={enviar} className="formulario">
        <label>
          E-mail
          <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required autoFocus autoComplete="username" data-cy="registrar-email" />
        </label>
        <CampoSenha valor={senha} aoMudar={setSenha} dica="De 8 a 72 caracteres." minLength={8} maxLength={72} autoComplete="new-password" data-cy="registrar-senha" />
        <Mensagem texto={erro} />
        <button type="submit" disabled={enviando} data-cy="registrar-enviar">{enviando ? 'Criando…' : 'Criar conta'}</button>
      </form>
      <p className="dica">Já tem conta? <Link to="/login" state={state}>Entre</Link>.</p>
    </section>
  )
}
