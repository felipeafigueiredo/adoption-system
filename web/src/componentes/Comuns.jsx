import { useCallback, useEffect, useState } from 'react'
import { ESPECIES, STATUS_ANIMAL } from '../rotulos.jsx'

// Mensagem de sucesso ou erro, com data-cy para os testes E2E.
export function Mensagem({ msg }) {
  if (!msg) return null
  return (
    <p className={`mensagem ${msg.tipo}`} data-cy="mensagem" role={msg.tipo === 'erro' ? 'alert' : 'status'}>
      {msg.texto}
    </p>
  )
}

// useCarregar busca dados da API e guarda carregando/erro/dados.
// Devolve também "recarregar", para atualizar a tela depois de uma ação.
export function useCarregar(buscar, deps) {
  const [estado, setEstado] = useState({ dados: null, erro: null, carregando: true })
  // eslint-disable-next-line react-hooks/exhaustive-deps
  const executar = useCallback(buscar, deps)
  const recarregar = useCallback(() => {
    setEstado((e) => ({ ...e, carregando: true }))
    executar()
      .then((dados) => setEstado({ dados, erro: null, carregando: false }))
      .catch((erro) => setEstado({ dados: null, erro, carregando: false }))
  }, [executar])
  useEffect(recarregar, [recarregar])
  return { ...estado, recarregar }
}

// Foto do animal. Sem foto, desenha um cartão com o emoji da espécie
// (não depende de internet na hora da demonstração).
export function FotoAnimal({ animal }) {
  if (animal.foto_url) {
    return <img className="foto" src={animal.foto_url} alt={`Foto de ${animal.nome || 'animal'}`} />
  }
  const cores = ['#efe5d6', '#e1ebe5', '#ede2e4', '#e0e7ef', '#ece6d7', '#e6e2ee']
  return (
    <div className="foto sem-foto" style={{ background: cores[animal.id % cores.length] }} aria-hidden="true">
      {animal.especie === 'gato' ? '🐱' : '🐶'}
    </div>
  )
}

export function Selo({ status }) {
  return <span className={`selo selo-${status}`}>{STATUS_ANIMAL[status] || status}</span>
}

export function nomeAnimal(a) {
  return a.nome || `${ESPECIES[a.especie] || 'Animal'} #${a.id}`
}
