import { useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { api } from '../api.js'
import { useAvisar } from '../componentes/Aviso.jsx'
import { Cabecalho, Carregado, Mensagem, Selo, useCarregar } from '../componentes/Comuns.jsx'
import { MORADIAS, SITUACAO_PEDIDO, TRIAGEM, cpfBR, dataBR, juntarAdocoes, opcoes, telefoneBR } from '../rotulos.jsx'

const VAZIO = { nome: '', cpf: '', telefone: '', cidade: '', tipo_moradia: 'casa', tem_outros_pets: false }

export default function MinhaArea() {
  // 404 = ainda não preencheu o cadastro. Outras falhas são falhas de verdade.
  const cadastro = useCarregar(
    () => api('/adotantes/eu').catch((e) => { if (e.status === 404) return VAZIO; throw e }),
    [],
  )
  // Uma lista só: a adoção é o pedido que deu certo, não outra coisa.
  const pedidos = useCarregar(async () => juntarAdocoes(...(await Promise.all([api('/pedidos'), api('/adocoes')]))), [])

  return (
    <section>
      <Cabecalho titulo="Minha área" />
      <div className="colunas">
        <div>
          <h2>Pedidos e adoções</h2>
          <Carregado de={pedidos}>
            {(lista) => lista.length === 0 ? (
              <div className="vazio">
                <p>Você ainda não pediu nenhum animal.</p>
                <Link className="botao secundario" to="/">Ver os animais</Link>
              </div>
            ) : (
              <ul className="lista">{lista.map((p) => <Pedido key={p.id} pedido={p} />)}</ul>
            )}
          </Carregado>
        </div>
        <div>
          <h2>Meu cadastro</h2>
          <Carregado de={cadastro}>
            {(c) => <Cadastro key={c.id || 'novo'} dados={c} aoSalvar={cadastro.recarregar} />}
          </Carregado>
        </div>
      </div>
    </section>
  )
}

function Pedido({ pedido: p, pedido: { adocao } }) {
  let situacao = `Pedido em ${dataBR(p.criado_em)}`
  if (adocao) situacao = `Adotado em ${dataBR(adocao.data)}`
  if (adocao?.devolucao) situacao = `Adotado em ${dataBR(adocao.data)}, devolvido em ${dataBR(adocao.devolucao.data)}`
  return (
    <li className="linha-lista" data-cy={adocao ? 'minha-adocao' : 'meu-pedido'}>
      <div>
        <strong>{p.animal_nome || `Animal nº ${p.animal_id}`}</strong>
        <p className="dica">{situacao}{p.motivo_recusa && `. Motivo da recusa: ${p.motivo_recusa}`}</p>
      </div>
      <Selo status={p.situacao} rotulos={SITUACAO_PEDIDO} />
    </li>
  )
}

const SITUACAO = {
  pendente: 'A equipe do abrigo vai avaliar seus dados. Você já pode pedir um animal.',
  aprovado: 'Tudo certo com seus dados.',
  reprovado: 'Fale com o abrigo para entender o motivo e saber como seguir.',
}

// Com cadastro salvo, mostra os dados; o formulário só abre em "Editar", porque
// salvar de novo faz a triagem voltar para "Pendente".
function Cadastro({ dados, aoSalvar }) {
  const avisar = useAvisar()
  const navegar = useNavigate()
  const { state } = useLocation()
  const novo = !dados.id
  const [editando, setEditando] = useState(novo)
  const [form, setForm] = useState({ ...dados, cpf: cpfBR(dados.cpf) })
  const [erro, setErro] = useState(null)
  const [enviando, setEnviando] = useState(false)
  const mudar = (campo) => (e) => setForm({ ...form, [campo]: e.target.type === 'checkbox' ? e.target.checked : e.target.value })

  async function salvar(e) {
    e.preventDefault()
    setEnviando(true)
    setErro(null)
    try {
      const { nome, cpf, telefone, cidade, tipo_moradia, tem_outros_pets } = form
      await api('/adotantes/eu', { metodo: 'PUT', corpo: { nome, cpf, telefone, cidade, tipo_moradia, tem_outros_pets } })
      // Veio do catálogo para se cadastrar? Volta ao animal que queria.
      if (novo && state?.voltarPara?.startsWith('/?animal=')) return navegar(state.voltarPara, { state: { aviso: 'Cadastro salvo. Agora é só pedir a adoção.' } })
      avisar('Cadastro salvo.')
      if (!novo) setEditando(false) // no primeiro cadastro, quem troca a tela é a recarga
      aoSalvar()
    } catch (falha) {
      setErro(falha.message)
    } finally {
      setEnviando(false)
    }
  }

  if (!editando) {
    return (
      <div className="caixa">
        <div className="situacao">
          <span data-cy="status-triagem"><Selo status={dados.status_triagem} rotulos={TRIAGEM} /></span>
          <p className="dica">{SITUACAO[dados.status_triagem]}</p>
        </div>
        <dl className="detalhes">
          <dt>Nome</dt><dd>{dados.nome}</dd>
          <dt>CPF</dt><dd>{cpfBR(dados.cpf)}</dd>
          <dt>Telefone</dt><dd>{telefoneBR(dados.telefone) || 'Não informado'}</dd>
          <dt>Cidade</dt><dd>{dados.cidade || 'Não informada'}</dd>
          <dt>Moradia</dt><dd>{MORADIAS[dados.tipo_moradia]}</dd>
          <dt>Outros animais</dt><dd>{dados.tem_outros_pets ? 'Sim' : 'Não'}</dd>
        </dl>
        <button className="secundario" onClick={() => setEditando(true)}>Editar</button>
      </div>
    )
  }

  return (
    <form onSubmit={salvar} className="formulario caixa">
      <p className="dica">
        {novo ? 'O abrigo usa estes dados para avaliar seus pedidos.' : 'Ao salvar, seus dados passam por uma nova avaliação da equipe.'}
      </p>
      <label>Nome<input value={form.nome} onChange={mudar('nome')} required autoComplete="name" data-cy="adotante-nome" /></label>
      <label>CPF<input value={form.cpf} onChange={mudar('cpf')} required inputMode="numeric" placeholder="000.000.000-00" data-cy="adotante-cpf" /></label>
      {/* A triagem exige telefone e cidade: melhor pedir aqui do que recusar depois. */}
      <label>Telefone com DDD<input type="tel" value={form.telefone} onChange={mudar('telefone')} required autoComplete="tel" data-cy="adotante-telefone" /></label>
      <label>Cidade<input value={form.cidade} onChange={mudar('cidade')} required autoComplete="address-level2" data-cy="adotante-cidade" /></label>
      <label>Moradia<select value={form.tipo_moradia} onChange={mudar('tipo_moradia')} data-cy="adotante-moradia">{opcoes(MORADIAS)}</select></label>
      <label className="linha"><input type="checkbox" checked={form.tem_outros_pets} onChange={mudar('tem_outros_pets')} /> Tenho outros animais</label>
      <Mensagem texto={erro} />
      <div className="acoes">
        <button type="submit" disabled={enviando} data-cy="adotante-salvar">{enviando ? 'Salvando…' : 'Salvar cadastro'}</button>
        {!novo && <button type="button" className="secundario" onClick={() => { setForm({ ...dados, cpf: cpfBR(dados.cpf) }); setErro(null); setEditando(false) }}>Cancelar</button>}
      </div>
    </form>
  )
}
