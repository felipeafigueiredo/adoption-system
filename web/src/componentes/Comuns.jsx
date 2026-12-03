import { useCallback, useEffect, useState } from 'react'
import { ESPECIES, TONS } from '../rotulos.jsx'
import Retrato from './Retrato.jsx'

// Erro mostrado junto do formulário. Os avisos de sucesso ficam em Aviso.jsx.
export function Mensagem({ texto }) {
  if (!texto) return null
  return <p className="mensagem" data-cy="mensagem" role="alert">{texto}</p>
}

// useCarregar busca dados da API e guarda dados/erro.
// Devolve também "recarregar", para atualizar a tela depois de uma ação.
export function useCarregar(buscar, deps) {
  const [estado, setEstado] = useState({ dados: null, erro: null })
  const [vez, setVez] = useState(0)

  useEffect(() => {
    let atual = true // uma resposta atrasada não sobrescreve a busca mais nova
    buscar()
      .then((dados) => atual && setEstado({ dados, erro: null }))
      .catch((erro) => atual && setEstado((e) => ({ ...e, erro })))
    return () => { atual = false }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...deps, vez])

  const recarregar = useCallback(() => setVez((v) => v + 1), [])
  return { ...estado, recarregar }
}

// Carregado cuida do que toda lista precisa: carregando, falha (com "Tentar de novo") e vazio.
export function Carregado({ de, vazio, children }) {
  if (de.erro && !de.dados) {
    return (
      <div className="vazio" role="alert">
        <p>{de.erro.message}</p>
        <button className="secundario" onClick={de.recarregar}>Tentar de novo</button>
      </div>
    )
  }
  if (!de.dados) return <p className="carregando">Carregando…</p>
  if (vazio && de.dados.length === 0) return <div className="vazio"><p>{vazio}</p></div>
  return children(de.dados)
}

// Título da página, com a ação principal à direita. Também dá nome à aba do navegador.
export function Cabecalho({ titulo, texto, children }) {
  useEffect(() => { document.title = `${titulo} · Adote Pet` }, [titulo])
  return (
    <header className="cabecalho">
      <div>
        <h1>{titulo}</h1>
        {texto && <p>{texto}</p>}
      </div>
      {children && <div className="acoes">{children}</div>}
    </header>
  )
}

// Filtro em botões, com a quantidade de cada opção. opcoes = { valor: rótulo }; '' = todos.
export function Filtro({ rotulo, opcoes, itens, campo, valor, aoMudar }) {
  return (
    <div className="filtro" role="group" aria-label={rotulo}>
      {Object.entries({ '': 'Todos', ...opcoes }).map(([v, texto]) => {
        const total = v ? itens.filter((i) => i[campo] === v).length : itens.length
        if (v && !total && v !== valor) return null
        return (
          <button key={v} type="button" aria-pressed={v === valor} onClick={() => aoMudar(v)}>
            {texto} <span>{total}</span>
          </button>
        )
      })}
    </div>
  )
}

// Busca por texto, sem diferenciar maiúsculas nem acentos.
const simples = (t) => (t || '').normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
export const contem = (busca, ...textos) => simples(textos.join(' ')).includes(simples(busca.trim()))

export function Busca({ rotulo, valor, aoMudar }) {
  return (
    <input type="search" className="busca" aria-label={rotulo} placeholder={rotulo} value={valor} onChange={(e) => aoMudar(e.target.value)} />
  )
}

// Foto do animal. Sem foto (ou com o link quebrado), desenha um retrato com a espécie
// e a cor do pelo: não depende de internet na hora da demonstração.
export function FotoAnimal({ animal }) {
  const [quebrada, setQuebrada] = useState(null)
  if (animal.foto_url && quebrada !== animal.foto_url) {
    return <img className="foto" src={animal.foto_url} alt={`Foto de ${nomeAnimal(animal)}`} onError={() => setQuebrada(animal.foto_url)} />
  }
  return <Retrato animal={animal} />
}

export function Selo({ status, rotulos }) {
  return <span className={`selo ${TONS[status] || 'neutro'}`}>{rotulos[status] || status}</span>
}

export function nomeAnimal(a) {
  return a.nome || `${ESPECIES[a.especie] || 'Animal'} nº ${a.id}`
}
