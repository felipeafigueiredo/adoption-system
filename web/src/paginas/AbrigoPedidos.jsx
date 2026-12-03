import { useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api.js'
import { Busca, Cabecalho, Carregado, Filtro, Selo, contem, useCarregar } from '../componentes/Comuns.jsx'
import { DialogoForm } from '../componentes/Dialogo.jsx'
import { MOTIVOS_DEVOLUCAO, SAUDE, SITUACAO_PEDIDO, dataBR, juntarAdocoes, opcoes } from '../rotulos.jsx'

const FILTROS = { em_analise: 'Em análise', adotado: 'Adotados', devolvido: 'Devolvidos', recusado: 'Recusados' }

// Do pedido até o desfecho, numa lista só. A adoção é um pedido aprovado, então ela
// aparece aqui (com a devolução), e não repetida em outra tela.
export default function AbrigoPedidos() {
  const [situacao, setSituacao] = useState('') // abre em "Todos": a equipe vê todas as solicitações
  const [busca, setBusca] = useState('')
  const pedidos = useCarregar(async () => {
    const lista = juntarAdocoes(...(await Promise.all([api('/pedidos'), api('/adocoes')])))
    // Primeiro o que espera decisão; dentro de cada grupo, vale a ordem da API.
    return lista.sort((a, b) => (b.situacao === 'em_analise') - (a.situacao === 'em_analise'))
  }, [])

  return (
    <section>
      <Cabecalho titulo="Pedidos de adoção" />
      <Carregado de={pedidos} vazio="Nenhum pedido ainda.">
        {(todos) => {
          const lista = todos.filter((p) => (!situacao || p.situacao === situacao) && contem(busca, p.animal_nome, p.adotante_nome))
          return (
            <>
              <div className="barra">
                <Filtro rotulo="Filtrar por situação" opcoes={FILTROS} itens={todos} campo="situacao" valor={situacao} aoMudar={setSituacao} />
                <Busca rotulo="Buscar animal ou adotante" valor={busca} aoMudar={setBusca} />
              </div>
              {lista.length === 0 && <div className="vazio"><p>Nenhum pedido encontrado com esse filtro.</p></div>}
              {lista.length > 0 && (
                <ul className="lista caixa">
                  {lista.map((p) => <Pedido key={p.id} pedido={p} concorrentes={concorrentes(todos, p)} recarregar={pedidos.recarregar} />)}
                </ul>
              )}
            </>
          )
        }}
      </Carregado>
    </section>
  )
}

// concorrentes: quantos OUTROS pedidos em análise existem para o mesmo animal.
// Ao aprovar um, a API recusa os outros na mesma transação.
function concorrentes(pedidos, p) {
  if (p.status !== 'em_analise') return 0
  return pedidos.filter((o) => o.id !== p.id && o.animal_id === p.animal_id && o.status === 'em_analise').length
}

function Pedido({ pedido: p, concorrentes, recarregar }) {
  const [janela, setJanela] = useState(null)
  const animal = p.animal_nome || `Animal nº ${p.animal_id}`
  const dialogo = { pedido: p, animal, aoFechar: () => setJanela(null), aoConcluir: recarregar }
  const dev = p.adocao?.devolucao

  return (
    <li data-cy="pedido">
      <div className="linha-lista">
        <div>
          <strong><Link to={`/abrigo/animais/${p.animal_id}`}>{animal}</Link> para {p.adotante_nome}</strong>
          <p className="dica">
            {p.adocao ? `Adotado em ${dataBR(p.adocao.data)}` : `Pedido em ${dataBR(p.criado_em)}`}
            {p.motivo_recusa && `. Motivo da recusa: ${p.motivo_recusa}`}
            {dev && `. Devolvido em ${dataBR(dev.data)}: ${MOTIVOS_DEVOLUCAO[dev.motivo].toLowerCase()}${dev.detalhe ? ` (${dev.detalhe})` : ''}`}
          </p>
        </div>
        <div className="acoes">
          {p.situacao === 'adotado' && (
            <button className="discreto" onClick={() => setJanela('devolucao')} data-cy="btn-devolucao">Registrar devolução</button>
          )}
          <Selo status={p.situacao} rotulos={SITUACAO_PEDIDO} />
        </div>
      </div>

      {p.status === 'em_analise' && (
        <Analise pedido={p} concorrentes={concorrentes} aoAprovar={() => setJanela('aprovar')} aoRecusar={() => setJanela('recusar')} />
      )}

      {janela === 'aprovar' && (
        <DialogoForm aoFechar={dialogo.aoFechar} aoConcluir={recarregar} titulo="Aprovar adoção" confirmar="Aprovar adoção" sucesso="Adoção aprovada."
          enviar={() => api(`/pedidos/${p.id}/aprovar`, { metodo: 'POST' })}>
          <p><strong>{animal}</strong> vai para <strong>{p.adotante_nome}</strong> e sai do catálogo.</p>
          {concorrentes > 0 && <p>{concorrentes === 1 ? 'O outro pedido deste animal será recusado.' : `Os outros ${concorrentes} pedidos deste animal serão recusados.`}</p>}
        </DialogoForm>
      )}
      {janela === 'recusar' && <Recusar {...dialogo} />}
      {janela === 'devolucao' && <Devolucao {...dialogo} />}
    </li>
  )
}

// O resultado da triagem aparece junto da decisão, sem precisar pedir.
function Analise({ pedido: p, concorrentes, aoAprovar, aoRecusar }) {
  const triagem = useCarregar(() => api(`/pedidos/${p.id}/triagem`), [p.id])
  return (
    <div className="analise">
      <div data-cy="resultado-triagem">
        <Carregado de={triagem}>
          {(r) => r.aprovado ? <p>Triagem: todas as regras passaram.</p> : (
            <>
              <p>A triagem não permite aprovar:</p>
              <ul>{r.motivos.map((m) => <li key={m}>{m}</li>)}</ul>
              <Link to="/abrigo/adotantes" state={{ busca: p.adotante_nome }}>Ver cadastro de {p.adotante_nome}</Link>
            </>
          )}
        </Carregado>
        {concorrentes > 0 && (
          <p className="dica" data-cy="pedido-concorrentes">
            {concorrentes === 1 ? 'Há outro pedido' : `Há outros ${concorrentes} pedidos`} em análise para este animal.
          </p>
        )}
      </div>
      <div className="acoes">
        <button className="secundario" onClick={aoRecusar} data-cy="btn-recusar">Recusar</button>
        <button onClick={aoAprovar} disabled={!triagem.dados?.aprovado} data-cy="btn-aprovar">Aprovar</button>
      </div>
    </div>
  )
}

function Recusar({ pedido, animal, ...resto }) {
  const [motivo, setMotivo] = useState('')
  return (
    <DialogoForm {...resto} titulo="Recusar pedido" confirmar="Recusar pedido" perigo sucesso="Pedido recusado."
      enviar={() => api(`/pedidos/${pedido.id}/recusar`, { metodo: 'POST', corpo: { motivo } })}>
      <p>Pedido de <strong>{pedido.adotante_nome}</strong> para adotar <strong>{animal}</strong>.</p>
      <label>Motivo (opcional)<textarea rows={3} value={motivo} onChange={(e) => setMotivo(e.target.value)} data-cy="motivo-recusa" /></label>
      <p className="dica">O adotante vê esse motivo na área dele.</p>
    </DialogoForm>
  )
}

function Devolucao({ pedido, animal, ...resto }) {
  const [d, setD] = useState({ motivo: '', detalhe: '', condicao_saude: 'saudavel' })
  const mudar = (campo) => (e) => setD({ ...d, [campo]: e.target.value })
  return (
    <DialogoForm {...resto} titulo={`Devolução de ${animal}`} confirmar="Registrar devolução" sucesso="Devolução registrada. O animal voltou ao abrigo."
      enviar={() => api(`/adocoes/${pedido.adocao.id}/devolucao`, { metodo: 'POST', corpo: d })} data-cy="form-devolucao">
      <label>
        Motivo
        <select value={d.motivo} onChange={mudar('motivo')} data-cy="devolucao-motivo">
          <option value="">Selecione</option>
          {opcoes(MOTIVOS_DEVOLUCAO)}
        </select>
      </label>
      <label>{d.motivo === 'outro' ? 'Detalhe' : 'Detalhe (opcional)'}<input value={d.detalhe} onChange={mudar('detalhe')} data-cy="devolucao-detalhe" /></label>
      <label>Como o animal voltou<select value={d.condicao_saude} onChange={mudar('condicao_saude')}>{opcoes(SAUDE)}</select></label>
    </DialogoForm>
  )
}
