import { useState } from 'react'
import { Link, Navigate, useLocation } from 'react-router-dom'
import { destinoAposLogin, useSessao } from '../sessao.jsx'
import { Cabecalho, Mensagem } from '../componentes/Comuns.jsx'
import CampoSenha from '../componentes/CampoSenha.jsx'

export default function Login() {
  const { usuario, entrar } = useSessao()
  const { state } = useLocation()
  const [email, setEmail] = useState('')
  const [senha, setSenha] = useState('')
  const [erro, setErro] = useState(null)
  const [enviando, setEnviando] = useState(false)

  // Quem já entrou não vê o formulário. É também o que leva à página certa depois do login.
  if (usuario) return <Navigate to={destinoAposLogin(usuario.papel, state?.voltarPara)} replace />

  async function enviar(e) {
    e.preventDefault()
    setEnviando(true)
    setErro(null)
    try {
      await entrar(email, senha)
    } catch (falha) {
      setErro(falha.status === 401 ? 'E-mail ou senha incorretos.' : falha.message)
      setEnviando(false)
    }
  }

  return (
    <section className="estreito">
      <Cabecalho titulo="Entrar" />
      <form onSubmit={enviar} className="formulario">
        <label>
          E-mail
          <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required autoFocus autoComplete="username" data-cy="login-email" />
        </label>
        <CampoSenha valor={senha} aoMudar={setSenha} autoComplete="current-password" data-cy="login-senha" />
        <Mensagem texto={erro} />
        <button type="submit" disabled={enviando} data-cy="login-entrar">{enviando ? 'Entrando…' : 'Entrar'}</button>
      </form>
      <p className="dica">Ainda não tem conta? <Link to="/registrar" state={state}>Crie uma</Link>.</p>
    </section>
  )
}
