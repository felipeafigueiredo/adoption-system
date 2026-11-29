import { useState } from 'react'
import { api } from '../api.js'
import { Mensagem, useCarregar } from '../componentes/Comuns.jsx'
import { MORADIAS, MOTIVOS_DEVOLUCAO, SAUDE, TRIAGEM, dataBR, opcoes } from '../rotulos.jsx'

export default function AbrigoAdotantes() {
  const [msg, setMsg] = useState(null)
  const adotantes = useCarregar(() => api('/adotantes'), [])
  const adocoes = useCarregar(() => api('/adocoes'), [])

  async function executar(acao, textoOk) {
    try {
      await acao()
      setMsg({ tipo: 'ok', texto: textoOk })
      adotantes.recarregar()
      adocoes.recarregar()
    } catch (e) {
      setMsg({ tipo: 'erro', texto: e.message })
    }
  }

  const triar = (id, status) =>
    executar(() => api(`/adotantes/${id}/triagem`, { metodo: 'PATCH', corpo: { status } }), `Triagem marcada como "${TRIAGEM[status]}".`)

  return (
    <section>
      <h1>Adotantes e adoções</h1>
      <Mensagem msg={msg} />
      <h2>Adotantes</h2>
      <table className="tabela">
        <thead>
          <tr><th>Nome</th><th>E-mail</th><th>Cidade</th><th>Moradia</th><th>Outros pets</th><th>Triagem</th><th></th></tr>
        </thead>
        <tbody>
          {adotantes.dados?.map((a) => (
            <tr key={a.id} data-cy="linha-adotante">
              <td>{a.nome}</td>
              <td>{a.email}</td>
              <td>{a.cidade || '-'}</td>
              <td>{MORADIAS[a.tipo_moradia]}</td>
              <td>{a.tem_outros_pets ? 'Sim' : 'Não'}</td>
              <td><span className={`selo triagem-${a.status_triagem}`}>{TRIAGEM[a.status_triagem]}</span></td>
              <td className="acoes">
                {a.status_triagem !== 'aprovado' && <button onClick={() => triar(a.id, 'aprovado')} data-cy="btn-aprovar-triagem">Aprovar</button>}
                {a.status_triagem !== 'reprovado' && <button className="perigo" onClick={() => triar(a.id, 'reprovado')}>Reprovar</button>}
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      <h2>Adoções</h2>
      <ul className="lista">
        {adocoes.dados?.map((a) => (
          <li key={a.id} className="caixa" data-cy="adocao">
            <strong>{a.animal_nome}</strong> adotado por <strong>{a.adotante_nome}</strong> em {dataBR(a.data)}
            {a.devolucao ? (
              <div className="dica">
                Devolvido em {dataBR(a.devolucao.data)}: {MOTIVOS_DEVOLUCAO[a.devolucao.motivo]}
                {a.devolucao.detalhe && ` (${a.devolucao.detalhe})`}
              </div>
            ) : (
              <FormDevolucao aoEnviar={(corpo) => executar(() => api(`/adocoes/${a.id}/devolucao`, { metodo: 'POST', corpo }), 'Devolução registrada. O animal voltou ao abrigo.')} />
            )}
          </li>
        ))}
      </ul>
    </section>
  )
}

function FormDevolucao({ aoEnviar }) {
  const [aberto, setAberto] = useState(false)
  const [d, setD] = useState({ motivo: '', detalhe: '', condicao_saude: 'saudavel' })
  if (!aberto) {
    return <button className="secundario" onClick={() => setAberto(true)} data-cy="btn-devolucao">Registrar devolução</button>
  }
  return (
    <form className="formulario" onSubmit={(e) => { e.preventDefault(); aoEnviar(d) }} data-cy="form-devolucao">
      <label>
        Motivo
        <select value={d.motivo} onChange={(e) => setD({ ...d, motivo: e.target.value })} data-cy="devolucao-motivo">
          <option value="">Selecione…</option>
          {opcoes(MOTIVOS_DEVOLUCAO)}
        </select>
      </label>
      <label>Detalhe<input value={d.detalhe} onChange={(e) => setD({ ...d, detalhe: e.target.value })} data-cy="devolucao-detalhe" /></label>
      <label>
        Como o animal voltou
        <select value={d.condicao_saude} onChange={(e) => setD({ ...d, condicao_saude: e.target.value })}>{opcoes(SAUDE)}</select>
      </label>
      <button type="submit" className="perigo" data-cy="devolucao-enviar">Confirmar devolução</button>
    </form>
  )
}
