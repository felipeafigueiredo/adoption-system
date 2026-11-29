import { useEffect, useState } from 'react'
import { api } from '../api.js'
import { Mensagem, useCarregar } from '../componentes/Comuns.jsx'
import { MORADIAS, STATUS_PEDIDO, TRIAGEM, dataBR, opcoes } from '../rotulos.jsx'

const VAZIO = { nome: '', cpf: '', telefone: '', cidade: '', tipo_moradia: 'casa', tem_outros_pets: false }

export default function MinhaArea() {
  const [form, setForm] = useState(VAZIO)
  const [cadastro, setCadastro] = useState(null)
  const [msg, setMsg] = useState(null)
  const pedidos = useCarregar(() => api('/pedidos'), [])
  const adocoes = useCarregar(() => api('/adocoes'), [])

  // 404 = ainda não preencheu o cadastro: mostra o formulário vazio.
  useEffect(() => {
    api('/adotantes/eu')
      .then((a) => {
        setCadastro(a)
        setForm({ ...VAZIO, ...a })
      })
      .catch(() => {})
  }, [])

  function mudar(campo, valor) {
    setForm((f) => ({ ...f, [campo]: valor }))
  }

  async function salvar(e) {
    e.preventDefault()
    try {
      const { nome, cpf, telefone, cidade, tipo_moradia, tem_outros_pets } = form
      const a = await api('/adotantes/eu', { metodo: 'PUT', corpo: { nome, cpf, telefone, cidade, tipo_moradia, tem_outros_pets } })
      setCadastro(a)
      setMsg({ tipo: 'ok', texto: 'Cadastro salvo. A equipe do abrigo vai avaliar a sua triagem.' })
    } catch (erro) {
      setMsg({ tipo: 'erro', texto: erro.message })
    }
  }

  return (
    <section>
      <h1>Minha área</h1>
      <div className="colunas">
        <div>
          <h2>Meu cadastro</h2>
          {cadastro && (
            <p>
              Triagem:{' '}
              <span className={`selo triagem-${cadastro.status_triagem}`} data-cy="status-triagem">
                {TRIAGEM[cadastro.status_triagem]}
              </span>
            </p>
          )}
          <form onSubmit={salvar} className="formulario">
            <label>Nome<input value={form.nome} onChange={(e) => mudar('nome', e.target.value)} required data-cy="adotante-nome" /></label>
            <label>CPF<input value={form.cpf} onChange={(e) => mudar('cpf', e.target.value)} required placeholder="000.000.000-00" data-cy="adotante-cpf" /></label>
            <label>Telefone<input value={form.telefone} onChange={(e) => mudar('telefone', e.target.value)} data-cy="adotante-telefone" /></label>
            <label>Cidade<input value={form.cidade} onChange={(e) => mudar('cidade', e.target.value)} data-cy="adotante-cidade" /></label>
            <label>
              Moradia
              <select value={form.tipo_moradia} onChange={(e) => mudar('tipo_moradia', e.target.value)} data-cy="adotante-moradia">
                {opcoes(MORADIAS)}
              </select>
            </label>
            <label className="linha">
              <input type="checkbox" checked={form.tem_outros_pets} onChange={(e) => mudar('tem_outros_pets', e.target.checked)} />
              Tenho outros animais
            </label>
            <Mensagem msg={msg} />
            <button type="submit" data-cy="adotante-salvar">Salvar cadastro</button>
          </form>
          <p className="dica">Ao alterar o cadastro, a triagem volta para "Pendente" até a equipe avaliar de novo.</p>
        </div>

        <div>
          <h2>Meus pedidos</h2>
          {pedidos.dados?.length === 0 && <p>Nenhum pedido ainda. Escolha um animal no catálogo.</p>}
          <ul className="lista">
            {pedidos.dados?.map((p) => (
              <li key={p.id} data-cy="meu-pedido">
                <strong>{p.animal_nome || `Animal #${p.animal_id}`}</strong> · {dataBR(p.criado_em)} ·{' '}
                <span className={`selo pedido-${p.status}`}>{STATUS_PEDIDO[p.status]}</span>
                {p.motivo_recusa && <div className="dica">Motivo: {p.motivo_recusa}</div>}
              </li>
            ))}
          </ul>

          <h2>Minhas adoções</h2>
          {adocoes.dados?.length === 0 && <p>Nenhuma adoção ainda.</p>}
          <ul className="lista">
            {adocoes.dados?.map((a) => (
              <li key={a.id} data-cy="minha-adocao">
                <strong>{a.animal_nome}</strong> · adotado em {dataBR(a.data)}
                {a.devolucao && <div className="dica">Devolvido em {dataBR(a.devolucao.data)}</div>}
              </li>
            ))}
          </ul>
        </div>
      </div>
    </section>
  )
}
