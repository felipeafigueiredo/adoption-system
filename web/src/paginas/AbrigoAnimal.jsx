import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { api } from '../api.js'
import { FotoAnimal, Mensagem, Selo, nomeAnimal, useCarregar } from '../componentes/Comuns.jsx'
import {
  CASTRACAO, DESFECHOS, ESPECIES, ORIGENS, ORIGENS_TODAS, PROCEDIMENTOS, SAUDE, SEXOS, dataBR, idade, opcoes,
} from '../rotulos.jsx'

// Ficha do animal: dados, status, histórico de entradas (com desfecho) e procedimentos.
export default function AbrigoAnimal() {
  const { id } = useParams()
  const [msg, setMsg] = useState(null)
  const animal = useCarregar(() => api(`/animais/${id}`), [id])
  const entradas = useCarregar(() => api(`/animais/${id}/entradas`), [id])
  const procs = useCarregar(() => api(`/animais/${id}/procedimentos`), [id])

  function tudo() {
    animal.recarregar()
    entradas.recarregar()
    procs.recarregar()
  }

  // executar roda uma ação na API e mostra o resultado (ou a mensagem de erro da API).
  async function executar(acao, textoOk) {
    try {
      await acao()
      setMsg({ tipo: 'ok', texto: textoOk })
      tudo()
    } catch (e) {
      setMsg({ tipo: 'erro', texto: e.message })
    }
  }

  if (animal.erro) return <Mensagem msg={{ tipo: 'erro', texto: animal.erro.message }} />
  const a = animal.dados
  if (!a) return <p>Carregando…</p>
  const aberta = entradas.dados?.find((e) => !e.desfecho)

  return (
    <section>
      <p><Link to="/abrigo/animais">← Voltar para a lista</Link></p>
      <div className="ficha">
        <FotoAnimal animal={a} />
        <div>
          <h1 data-cy="ficha-nome">{nomeAnimal(a)}</h1>
          <p>{ESPECIES[a.especie]} · {SEXOS[a.sexo]} · {idade(a)} · Castrado: {CASTRACAO[a.castracao]}</p>
          <p>Status: <span data-cy="ficha-status"><Selo status={a.status} /></span></p>
          {a.status === 'disponivel' && (
            <button className="secundario" data-cy="btn-tratamento"
              onClick={() => executar(() => api(`/animais/${id}/status`, { metodo: 'PATCH', corpo: { status: 'em_tratamento' } }), 'Animal colocado em tratamento.')}>
              Colocar em tratamento
            </button>
          )}
          {a.status === 'em_tratamento' && (
            <button className="secundario" data-cy="btn-disponivel"
              onClick={() => executar(() => api(`/animais/${id}/status`, { metodo: 'PATCH', corpo: { status: 'disponivel' } }), 'Animal disponível para adoção.')}>
              Liberar para adoção
            </button>
          )}
        </div>
      </div>
      <Mensagem msg={msg} />

      <div className="colunas">
        <div>
          <h2>Entradas no abrigo</h2>
          <ul className="lista">
            {entradas.dados?.map((e) => (
              <li key={e.id} data-cy="entrada">
                <strong>{dataBR(e.data_hora)}</strong> · {ORIGENS_TODAS[e.origem]} · {SAUDE[e.condicao_saude]} ·{' '}
                {e.permanencia_dias} dia(s)
                <div className="dica">
                  {e.desfecho ? `Saída: ${DESFECHOS[e.desfecho.tipo]} em ${dataBR(e.desfecho.data)}` : 'Entrada aberta (animal no abrigo)'}
                </div>
              </li>
            ))}
          </ul>
          {aberta && ['disponivel', 'em_tratamento'].includes(a.status) && (
            <FormDesfecho aoEnviar={(tipo) => executar(() => api(`/entradas/${aberta.id}/desfecho`, { metodo: 'POST', corpo: { tipo } }), 'Saída registrada.')} />
          )}
          {a.status === 'fora_do_abrigo' && (
            <FormReentrada aoEnviar={(corpo) => executar(() => api(`/animais/${id}/entradas`, { metodo: 'POST', corpo }), 'Reentrada registrada.')} />
          )}
        </div>
        <div>
          <h2>Saúde</h2>
          <ul className="lista">
            {procs.dados?.length === 0 && <li>Nenhum procedimento registrado.</li>}
            {procs.dados?.map((p) => (
              <li key={p.id}>{dataBR(p.data)} · {PROCEDIMENTOS[p.tipo]} {p.descricao && `· ${p.descricao}`}</li>
            ))}
          </ul>
          <FormProcedimento aoEnviar={(corpo) => executar(() => api(`/animais/${id}/procedimentos`, { metodo: 'POST', corpo }), 'Procedimento registrado.')} />
        </div>
      </div>
    </section>
  )
}

function FormDesfecho({ aoEnviar }) {
  const [tipo, setTipo] = useState('transferencia')
  const { adocao, ...semAdocao } = DESFECHOS // adoção só pela aprovação de um pedido
  return (
    <form className="formulario caixa" onSubmit={(e) => { e.preventDefault(); aoEnviar(tipo) }}>
      <h3>Registrar saída</h3>
      <label>Tipo<select value={tipo} onChange={(e) => setTipo(e.target.value)}>{opcoes(semAdocao)}</select></label>
      <button type="submit" className="perigo">Registrar saída</button>
    </form>
  )
}

function FormReentrada({ aoEnviar }) {
  const [origem, setOrigem] = useState('rua_recolhimento')
  const [saude, setSaude] = useState('')
  return (
    <form className="formulario caixa" onSubmit={(e) => { e.preventDefault(); aoEnviar({ origem, condicao_saude: saude }) }}>
      <h3>O animal voltou ao abrigo</h3>
      <label>Origem<select value={origem} onChange={(e) => setOrigem(e.target.value)}>{opcoes(ORIGENS)}</select></label>
      <label>Condição de saúde<select value={saude} onChange={(e) => setSaude(e.target.value)}><option value="">Selecione…</option>{opcoes(SAUDE)}</select></label>
      <button type="submit">Registrar reentrada</button>
    </form>
  )
}

function FormProcedimento({ aoEnviar }) {
  const hoje = new Date().toISOString().slice(0, 10)
  const [p, setP] = useState({ tipo: 'vacina', descricao: '', data: hoje })
  return (
    <form className="formulario caixa" onSubmit={(e) => { e.preventDefault(); aoEnviar(p) }}>
      <h3>Novo procedimento</h3>
      <label>Tipo<select value={p.tipo} onChange={(e) => setP({ ...p, tipo: e.target.value })}>{opcoes(PROCEDIMENTOS)}</select></label>
      <label>Descrição<input value={p.descricao} onChange={(e) => setP({ ...p, descricao: e.target.value })} placeholder="Ex.: V10, antirrábica" /></label>
      <label>Data<input type="date" value={p.data} max={hoje} onChange={(e) => setP({ ...p, data: e.target.value })} /></label>
      <button type="submit">Registrar</button>
    </form>
  )
}
