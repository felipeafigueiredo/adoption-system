import { useState } from 'react'
import { api } from '../api.js'
import { useSessao } from '../sessao.jsx'
import { Mensagem, useCarregar } from '../componentes/Comuns.jsx'
import { ESPECIES, porcentagem } from '../rotulos.jsx'

export default function Admin() {
  const { recursos } = useSessao()
  return (
    <section>
      <h1>Painel do administrador</h1>
      {/* Feature flag: com FEATURE_INDICADORES desligada, a API nem tem a rota. */}
      {recursos.indicadores ? <Indicadores /> : <p className="dica">O painel de indicadores está desligado nesta instalação.</p>}
      <NovoFuncionario />
    </section>
  )
}

function Indicadores() {
  const { dados: ind, erro } = useCarregar(() => api('/indicadores'), [])
  if (erro) return <Mensagem msg={{ tipo: 'erro', texto: erro.message }} />
  if (!ind) return <p>Carregando…</p>
  return (
    <>
      <div className="grade indicadores" data-cy="indicadores">
        <Cartao titulo="Taxa de adoção" valor={porcentagem(ind.taxa_adocao)} barra={ind.taxa_adocao}
          detalhe={`${ind.adocoes} de ${ind.entradas_encerradas} saídas foram adoções`} />
        <Cartao titulo="Tempo até a adoção" valor={`${ind.tempo_medio_adocao_dias.toLocaleString('pt-BR', { maximumFractionDigits: 1 })} dias`}
          detalhe="média entre a entrada e a adoção" />
        <Cartao titulo="Taxa de devolução" valor={porcentagem(ind.taxa_devolucao)} barra={ind.taxa_devolucao} ruim
          detalhe={`${ind.devolucoes} devolução(ões) em ${ind.adocoes} adoções`} />
      </div>
      <h2>Taxa de reentrada por espécie</h2>
      <div className="grafico" data-cy="grafico-reentrada">
        {ind.reentrada_por_especie.length === 0 && <p>Sem entradas ainda.</p>}
        {ind.reentrada_por_especie.map((r) => (
          <div key={r.especie} className="barra-grafico">
            <span className="rotulo">{ESPECIES[r.especie]}</span>
            <div className="trilho"><div className="preenchido" style={{ width: `${Math.max(r.taxa * 100, 1)}%` }} /></div>
            <span>{porcentagem(r.taxa)} ({r.reentradas} de {r.entradas})</span>
          </div>
        ))}
      </div>
    </>
  )
}

// Cartão com o número grande e, se houver taxa, uma barra de 0 a 100%.
function Cartao({ titulo, valor, detalhe, barra, ruim }) {
  return (
    <div className="cartao indicador">
      <h3>{titulo}</h3>
      <p className="numero">{valor}</p>
      {barra !== undefined && (
        <div className="trilho"><div className={`preenchido ${ruim ? 'ruim' : ''}`} style={{ width: `${Math.min(barra * 100, 100)}%` }} /></div>
      )}
      <p className="dica">{detalhe}</p>
    </div>
  )
}

function NovoFuncionario() {
  const [email, setEmail] = useState('')
  const [senha, setSenha] = useState('')
  const [msg, setMsg] = useState(null)
  async function enviar(e) {
    e.preventDefault()
    try {
      await api('/usuarios', { metodo: 'POST', corpo: { email, senha } })
      setMsg({ tipo: 'ok', texto: `Conta de funcionário criada para ${email}.` })
      setEmail('')
      setSenha('')
    } catch (erro) {
      setMsg({ tipo: 'erro', texto: erro.message })
    }
  }
  return (
    <form onSubmit={enviar} className="formulario caixa estreito">
      <h2>Criar conta de funcionário</h2>
      <label>E-mail<input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required /></label>
      <label>Senha<input type="password" value={senha} onChange={(e) => setSenha(e.target.value)} required minLength={8} autoComplete="new-password" /></label>
      <Mensagem msg={msg} />
      <button type="submit">Criar</button>
    </form>
  )
}
