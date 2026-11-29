import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../api.js'
import { useSessao } from '../sessao.jsx'
import { Mensagem } from '../componentes/Comuns.jsx'

// Cria uma conta de ADOTANTE. Contas de funcionário só o admin cria (no Painel).
export default function Registrar() {
  const { entrar } = useSessao()
  const navegar = useNavigate()
  const [email, setEmail] = useState('')
  const [senha, setSenha] = useState('')
  const [msg, setMsg] = useState(null)

  async function enviar(e) {
    e.preventDefault()
    try {
      await api('/auth/registrar', { metodo: 'POST', corpo: { email, senha } })
      await entrar(email, senha)
      navegar('/minha-area', { replace: true })
    } catch (erro) {
      setMsg({ tipo: 'erro', texto: erro.message })
    }
  }

  return (
    <section className="estreito">
      <h1>Criar conta de adotante</h1>
      <form onSubmit={enviar} className="formulario">
        <label>
          E-mail
          <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required autoComplete="username" data-cy="registrar-email" />
        </label>
        <label>
          Senha (8 a 72 caracteres)
          <input type="password" value={senha} onChange={(e) => setSenha(e.target.value)} required minLength={8} maxLength={72} autoComplete="new-password" data-cy="registrar-senha" />
        </label>
        <Mensagem msg={msg} />
        <button type="submit" data-cy="registrar-enviar">Criar conta</button>
      </form>
    </section>
  )
}
