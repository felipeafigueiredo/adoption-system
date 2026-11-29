import { useState } from 'react'
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import { destinoAposLogin, useSessao } from '../sessao.jsx'
import { Mensagem } from '../componentes/Comuns.jsx'

export default function Login() {
  const { entrar } = useSessao()
  const navegar = useNavigate()
  const local = useLocation()
  const [params] = useSearchParams()
  const [email, setEmail] = useState('')
  const [senha, setSenha] = useState('')
  const [msg, setMsg] = useState(params.get('expirou') ? { tipo: 'erro', texto: 'Sua sessão expirou. Entre de novo.' } : null)
  const [enviando, setEnviando] = useState(false)

  async function enviar(e) {
    e.preventDefault()
    setEnviando(true)
    try {
      const usuario = await entrar(email, senha)
      navegar(destinoAposLogin(usuario.papel, local.state?.voltarPara), { replace: true })
    } catch (erro) {
      setMsg({ tipo: 'erro', texto: erro.message })
    } finally {
      setEnviando(false)
    }
  }

  return (
    <section className="estreito">
      <h1>Entrar</h1>
      <form onSubmit={enviar} className="formulario">
        <label>
          E-mail
          <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required autoComplete="username" data-cy="login-email" />
        </label>
        <label>
          Senha
          <input type="password" value={senha} onChange={(e) => setSenha(e.target.value)} required autoComplete="current-password" data-cy="login-senha" />
        </label>
        <Mensagem msg={msg} />
        <button type="submit" disabled={enviando} data-cy="login-entrar">Entrar</button>
      </form>
      <p>
        Ainda não tem conta? <Link to="/registrar">Crie uma</Link>.
      </p>
    </section>
  )
}
