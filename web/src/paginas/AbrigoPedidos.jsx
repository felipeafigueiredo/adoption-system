import { useState } from 'react'
import { api } from '../api.js'
import { Mensagem, useCarregar } from '../componentes/Comuns.jsx'
import { STATUS_PEDIDO, dataBR, opcoes } from '../rotulos.jsx'

export default function AbrigoPedidos() {
  const [status, setStatus] = useState('em_analise')
  const [msg, setMsg] = useState(null)
  const { dados: pedidos, recarregar } = useCarregar(() => api(`/pedidos${status ? `?status=${status}` : ''}`), [status])

  async function executar(acao, textoOk) {
    try {
      await acao()
      setMsg({ tipo: 'ok', texto: textoOk })
      recarregar()
    } catch (e) {
      setMsg({ tipo: 'erro', texto: e.message })
    }
  }

  return (
    <section>
      <h1>Pedidos de adoção</h1>
      <div className="barra">
        <label>
          Status{' '}
          <select value={status} onChange={(e) => setStatus(e.target.value)} data-cy="filtro-pedidos">
            <option value="">Todos</option>
            {opcoes(STATUS_PEDIDO)}
          </select>
        </label>
      </div>
      <Mensagem msg={msg} />
      {pedidos?.length === 0 && <p>Nenhum pedido com esse status.</p>}
      <ul className="lista">
        {pedidos?.map((p) => (
          <Pedido key={p.id} pedido={p} executar={executar} />
        ))}
      </ul>
    </section>
  )
}

function Pedido({ pedido: p, executar }) {
  const [triagem, setTriagem] = useState(null)
  const [motivo, setMotivo] = useState('')

  async function verTriagem() {
    try {
      setTriagem(await api(`/pedidos/${p.id}/triagem`))
    } catch (e) {
      setTriagem({ aprovado: false, motivos: [e.message] })
    }
  }

  return (
    <li className="caixa" data-cy="pedido">
      <strong>{p.animal_nome || `Animal #${p.animal_id}`}</strong> para <strong>{p.adotante_nome}</strong> · pedido em{' '}
      {dataBR(p.criado_em)} · <span className={`selo pedido-${p.status}`}>{STATUS_PEDIDO[p.status]}</span>
      {p.motivo_recusa && <div className="dica">Motivo da recusa: {p.motivo_recusa}</div>}

      {p.status === 'em_analise' && (
        <div className="acoes">
          <button className="secundario" onClick={verTriagem} data-cy="btn-triagem">Ver triagem</button>
          <button onClick={() => executar(() => api(`/pedidos/${p.id}/aprovar`, { metodo: 'POST' }), 'Adoção aprovada!')} data-cy="btn-aprovar">
            Aprovar
          </button>
          <input value={motivo} onChange={(e) => setMotivo(e.target.value)} placeholder="Motivo da recusa" data-cy="motivo-recusa" />
          <button className="perigo" onClick={() => executar(() => api(`/pedidos/${p.id}/recusar`, { metodo: 'POST', corpo: { motivo } }), 'Pedido recusado.')} data-cy="btn-recusar">
            Recusar
          </button>
        </div>
      )}
      {triagem && (
        <div className={`triagem ${triagem.aprovado ? 'ok' : 'erro'}`} data-cy="resultado-triagem">
          {triagem.aprovado ? 'Triagem: todas as regras passaram.' : 'Triagem não aprovou:'}
          <ul>{triagem.motivos.map((m) => <li key={m}>{m}</li>)}</ul>
        </div>
      )}
    </li>
  )
}
