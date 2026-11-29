import { useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api.js'
import { Mensagem, Selo, nomeAnimal, useCarregar } from '../componentes/Comuns.jsx'
import { CASTRACAO, ESPECIES, ORIGENS, SAUDE, SEXOS, STATUS_ANIMAL, idade, opcoes } from '../rotulos.jsx'

const NOVO = {
  nome: '', especie: 'cao', sexo: 'desconhecido', filhote: false, castracao: 'desconhecido',
  raca_principal: '', cor_principal: '', data_nascimento: '', nascimento_estimado: true, foto_url: '',
  origem: 'rua_recolhimento', condicao_saude: '',
  logradouro: '', numero: '', bairro: '', cidade: '', uf: '', cep: '',
}

export default function AbrigoAnimais() {
  const [status, setStatus] = useState('')
  const [mostrarForm, setMostrarForm] = useState(false)
  const [msg, setMsg] = useState(null)
  const { dados: animais, recarregar } = useCarregar(() => api(`/animais${status ? `?status=${status}` : ''}`), [status])

  return (
    <section>
      <h1>Animais do abrigo</h1>
      <div className="barra">
        <label>
          Status{' '}
          <select value={status} onChange={(e) => setStatus(e.target.value)} data-cy="filtro-status">
            <option value="">Todos</option>
            {opcoes(STATUS_ANIMAL)}
          </select>
        </label>
        <button onClick={() => setMostrarForm(!mostrarForm)} data-cy="btn-novo-animal">
          {mostrarForm ? 'Fechar formulário' : 'Registrar chegada de animal'}
        </button>
      </div>
      <Mensagem msg={msg} />
      {mostrarForm && (
        <NovoAnimal
          aoSalvar={(a) => {
            setMsg({ tipo: 'ok', texto: `${nomeAnimal(a)} cadastrado como "${STATUS_ANIMAL[a.status]}".` })
            setMostrarForm(false)
            recarregar()
          }}
        />
      )}
      <table className="tabela">
        <thead>
          <tr><th>Nome</th><th>Espécie</th><th>Sexo</th><th>Idade</th><th>Status</th><th></th></tr>
        </thead>
        <tbody>
          {animais?.map((a) => (
            <tr key={a.id} data-cy="linha-animal">
              <td>{nomeAnimal(a)}</td>
              <td>{ESPECIES[a.especie]}</td>
              <td>{SEXOS[a.sexo]}</td>
              <td>{idade(a)}</td>
              <td><Selo status={a.status} /></td>
              <td><Link to={`/abrigo/animais/${a.id}`} data-cy="ver-animal">Ver ficha</Link></td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  )
}

// Formulário de animal + primeira entrada. As regras (saúde obrigatória, CEP com 8 dígitos,
// endereço do abrigo proibido) são checadas pela API; a tela só mostra a mensagem dela.
function NovoAnimal({ aoSalvar }) {
  const [f, setF] = useState(NOVO)
  const [msg, setMsg] = useState(null)
  const mudar = (campo) => (e) => setF({ ...f, [campo]: e.target.type === 'checkbox' ? e.target.checked : e.target.value })

  async function salvar(e) {
    e.preventDefault()
    try {
      const { animal } = await api('/animais', {
        metodo: 'POST',
        corpo: {
          nome: f.nome, especie: f.especie, sexo: f.sexo, filhote: f.filhote, castracao: f.castracao,
          raca_principal: f.raca_principal, cor_principal: f.cor_principal,
          data_nascimento: f.data_nascimento || null, nascimento_estimado: f.nascimento_estimado, foto_url: f.foto_url,
          entrada: {
            origem: f.origem, condicao_saude: f.condicao_saude,
            endereco: { logradouro: f.logradouro, numero: f.numero, bairro: f.bairro, cidade: f.cidade, uf: f.uf, cep: f.cep },
          },
        },
      })
      aoSalvar(animal)
    } catch (erro) {
      setMsg({ tipo: 'erro', texto: erro.message })
    }
  }

  return (
    <form onSubmit={salvar} className="formulario caixa" data-cy="form-animal">
      <h2>Dados do animal</h2>
      <div className="grade-form">
        <label>Nome<input value={f.nome} onChange={mudar('nome')} data-cy="animal-nome" /></label>
        <label>Espécie<select value={f.especie} onChange={mudar('especie')} data-cy="animal-especie">{opcoes(ESPECIES)}</select></label>
        <label>Sexo<select value={f.sexo} onChange={mudar('sexo')}>{opcoes(SEXOS)}</select></label>
        <label>Castrado<select value={f.castracao} onChange={mudar('castracao')}>{opcoes(CASTRACAO)}</select></label>
        <label>Raça<input value={f.raca_principal} onChange={mudar('raca_principal')} /></label>
        <label>Cor<input value={f.cor_principal} onChange={mudar('cor_principal')} /></label>
        <label>Nascimento<input type="date" value={f.data_nascimento} onChange={mudar('data_nascimento')} /></label>
        <label className="linha"><input type="checkbox" checked={f.nascimento_estimado} onChange={mudar('nascimento_estimado')} /> Data estimada</label>
        <label className="linha"><input type="checkbox" checked={f.filhote} onChange={mudar('filhote')} data-cy="animal-filhote" /> Filhote</label>
        <label>Foto (link https://)<input value={f.foto_url} onChange={mudar('foto_url')} /></label>
      </div>
      <h2>Entrada no abrigo</h2>
      <div className="grade-form">
        <label>Origem<select value={f.origem} onChange={mudar('origem')} data-cy="entrada-origem">{opcoes(ORIGENS)}</select></label>
        <label>
          Condição de saúde
          <select value={f.condicao_saude} onChange={mudar('condicao_saude')} data-cy="entrada-saude">
            <option value="">Selecione…</option>
            {opcoes(SAUDE)}
          </select>
        </label>
        <label>Logradouro (onde foi encontrado)<input value={f.logradouro} onChange={mudar('logradouro')} data-cy="entrada-logradouro" /></label>
        <label>Número<input value={f.numero} onChange={mudar('numero')} data-cy="entrada-numero" /></label>
        <label>Bairro<input value={f.bairro} onChange={mudar('bairro')} /></label>
        <label>Cidade<input value={f.cidade} onChange={mudar('cidade')} /></label>
        <label>UF<input value={f.uf} onChange={mudar('uf')} maxLength={2} /></label>
        <label>CEP<input value={f.cep} onChange={mudar('cep')} placeholder="00000-000" data-cy="entrada-cep" /></label>
      </div>
      <Mensagem msg={msg} />
      <button type="submit" data-cy="animal-salvar">Salvar</button>
    </form>
  )
}
