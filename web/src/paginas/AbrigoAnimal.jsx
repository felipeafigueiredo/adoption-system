import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { api } from '../api.js'
import { useAvisar } from '../componentes/Aviso.jsx'
import { Cabecalho, Carregado, FotoAnimal, Selo, nomeAnimal, useCarregar } from '../componentes/Comuns.jsx'
import { DialogoForm } from '../componentes/Dialogo.jsx'
import FormAnimal from '../componentes/FormAnimal.jsx'
import {
  CASTRACAO, DESFECHOS, ESPECIES, ORIGENS, ORIGENS_TODAS, PROCEDIMENTOS, SAUDE, SEXOS, STATUS_ANIMAL,
  dataBR, hoje, idade, opcoes, plural, raca,
} from '../rotulos.jsx'

// Ficha do animal: dados, status, histórico de entradas (com desfecho) e procedimentos.
export default function AbrigoAnimal() {
  const { id } = useParams()
  const ficha = useCarregar(async () => {
    const [animal, entradas, procedimentos] = await Promise.all([
      api(`/animais/${id}`), api(`/animais/${id}/entradas`), api(`/animais/${id}/procedimentos`),
    ])
    return { animal, entradas, procedimentos }
  }, [id])

  return (
    <section>
      <Link to="/abrigo/animais" className="voltar">← Animais</Link>
      <Carregado de={ficha}>{(dados) => <Ficha {...dados} recarregar={ficha.recarregar} />}</Carregado>
    </section>
  )
}

function Ficha({ animal: a, entradas, procedimentos, recarregar }) {
  const avisar = useAvisar()
  const [janela, setJanela] = useState(null) // qual diálogo está aberto
  const [enviando, setEnviando] = useState(false)
  const aberta = entradas.find((e) => !e.desfecho)
  const noAbrigo = ['disponivel', 'em_tratamento'].includes(a.status)
  const dialogo = { animal: a, aoFechar: () => setJanela(null), aoConcluir: recarregar }

  async function mudarStatus(status, texto) {
    setEnviando(true)
    try {
      await api(`/animais/${a.id}/status`, { metodo: 'PATCH', corpo: { status } })
      avisar(texto)
      recarregar()
    } catch (e) {
      avisar(e.message, 'erro')
    } finally {
      setEnviando(false)
    }
  }

  return (
    <>
      <div className="ficha">
        <FotoAnimal animal={a} />
        <div>
          <Cabecalho titulo={nomeAnimal(a)}>
            <span data-cy="ficha-status"><Selo status={a.status} rotulos={STATUS_ANIMAL} /></span>
          </Cabecalho>
          <dl className="fatos">
            <div><dt>Espécie</dt><dd>{ESPECIES[a.especie]}</dd></div>
            <div><dt>Sexo</dt><dd>{SEXOS[a.sexo]}</dd></div>
            <div><dt>Idade</dt><dd>{idade(a)}</dd></div>
            <div><dt>Raça</dt><dd>{raca(a)}</dd></div>
            <div><dt>Cor</dt><dd>{[a.cor_principal, a.cor_secundaria].filter(Boolean).join(' e ') || 'Não informada'}</dd></div>
            <div><dt>Castrado</dt><dd>{CASTRACAO[a.castracao]}</dd></div>
          </dl>
          <div className="acoes">
            {a.status === 'disponivel' && (
              <button className="secundario" disabled={enviando} data-cy="btn-tratamento"
                onClick={() => mudarStatus('em_tratamento', `${nomeAnimal(a)} está em tratamento e saiu do catálogo.`)}>
                Colocar em tratamento
              </button>
            )}
            {a.status === 'em_tratamento' && (
              <button disabled={enviando} data-cy="btn-disponivel"
                onClick={() => mudarStatus('disponivel', `${nomeAnimal(a)} já aparece no catálogo.`)}>
                Liberar para adoção
              </button>
            )}
            {a.status === 'fora_do_abrigo' && <button onClick={() => setJanela('reentrada')}>Registrar volta ao abrigo</button>}
            <button className="secundario" onClick={() => setJanela('editar')} data-cy="btn-editar">Editar dados</button>
            {noAbrigo && aberta && <button className="secundario" onClick={() => setJanela('saida')}>Registrar saída</button>}
          </div>
          {a.status === 'adotado' && (
            <p className="dica">Se o animal voltar, registre a devolução em <Link to="/abrigo/pedidos">Pedidos</Link>.</p>
          )}
        </div>
      </div>

      <div className="colunas iguais">
        <div>
          <div className="secao-topo"><h2>Passagens pelo abrigo</h2></div>
          <ul className="lista">
            {entradas.map((e) => (
              <li key={e.id} data-cy="entrada">
                <strong>{ORIGENS_TODAS[e.origem]}</strong>
                <p className="dica">
                  Chegou em {dataBR(e.data_hora)} · {SAUDE[e.condicao_saude]}
                  <br />
                  {e.desfecho
                    ? `${DESFECHOS[e.desfecho.tipo]} em ${dataBR(e.desfecho.data)}, após ${plural(e.permanencia_dias, 'dia', 'dias')}`
                    : `No abrigo há ${plural(e.permanencia_dias, 'dia', 'dias')}`}
                </p>
              </li>
            ))}
          </ul>
        </div>
        <div>
          <div className="secao-topo">
            <h2>Saúde</h2>
            <button className="secundario" onClick={() => setJanela('procedimento')}>Novo procedimento</button>
          </div>
          {procedimentos.length === 0 && <p className="dica">Nenhum procedimento registrado.</p>}
          <ul className="lista">
            {procedimentos.map((p) => (
              <li key={p.id}>
                <strong>{PROCEDIMENTOS[p.tipo]}</strong>
                <p className="dica">{[dataBR(p.data), p.descricao].filter(Boolean).join(' · ')}</p>
              </li>
            ))}
          </ul>
        </div>
      </div>

      {janela === 'editar' && <FormAnimal {...dialogo} />}
      {janela === 'saida' && <Saida {...dialogo} entrada={aberta} />}
      {janela === 'reentrada' && <Reentrada {...dialogo} />}
      {janela === 'procedimento' && <Procedimento {...dialogo} />}
    </>
  )
}

function Saida({ animal, entrada, ...resto }) {
  const [tipo, setTipo] = useState('transferencia')
  const { adocao, ...semAdocao } = DESFECHOS // adoção só pela aprovação de um pedido
  return (
    <DialogoForm {...resto} titulo={`Saída de ${nomeAnimal(animal)}`} confirmar="Registrar saída" perigo sucesso="Saída registrada."
      enviar={() => api(`/entradas/${entrada.id}/desfecho`, { metodo: 'POST', corpo: { tipo } })}>
      <label>Motivo<select value={tipo} onChange={(e) => setTipo(e.target.value)}>{opcoes(semAdocao)}</select></label>
      <p className="dica">O animal sai do catálogo. O registro não pode ser apagado depois.</p>
    </DialogoForm>
  )
}

function Reentrada({ animal, ...resto }) {
  const [origem, setOrigem] = useState('rua_recolhimento')
  const [saude, setSaude] = useState('')
  return (
    <DialogoForm {...resto} titulo={`${nomeAnimal(animal)} voltou ao abrigo`} confirmar="Registrar volta" sucesso="Volta ao abrigo registrada."
      enviar={() => api(`/animais/${animal.id}/entradas`, { metodo: 'POST', corpo: { origem, condicao_saude: saude } })}>
      <label>Origem<select value={origem} onChange={(e) => setOrigem(e.target.value)}>{opcoes(ORIGENS)}</select></label>
      <label>Condição de saúde<select value={saude} onChange={(e) => setSaude(e.target.value)}><option value="">Selecione</option>{opcoes(SAUDE)}</select></label>
    </DialogoForm>
  )
}

function Procedimento({ animal, ...resto }) {
  const [p, setP] = useState({ tipo: 'vacina', descricao: '', data: hoje() })
  const mudar = (campo) => (e) => setP({ ...p, [campo]: e.target.value })
  return (
    <DialogoForm {...resto} titulo="Novo procedimento" confirmar="Registrar" sucesso="Procedimento registrado."
      enviar={() => api(`/animais/${animal.id}/procedimentos`, { metodo: 'POST', corpo: p })}>
      <label>Tipo<select value={p.tipo} onChange={mudar('tipo')}>{opcoes(PROCEDIMENTOS)}</select></label>
      <label>Descrição<input value={p.descricao} onChange={mudar('descricao')} placeholder="Ex.: V10, antirrábica" /></label>
      <label>Data<input type="date" value={p.data} max={hoje()} onChange={mudar('data')} required /></label>
    </DialogoForm>
  )
}
