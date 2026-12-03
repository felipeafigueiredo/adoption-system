import { useState } from 'react'
import { useLocation } from 'react-router-dom'
import { api } from '../api.js'
import { useAvisar } from '../componentes/Aviso.jsx'
import { Busca, Cabecalho, Carregado, Filtro, Selo, contem, useCarregar } from '../componentes/Comuns.jsx'
import { MORADIAS, TRIAGEM, telefoneBR } from '../rotulos.jsx'

export default function AbrigoAdotantes() {
  const { state } = useLocation() // "Ver cadastro de..." na tela de pedidos já chega com a busca
  const avisar = useAvisar()
  const [triagem, setTriagem] = useState('')
  const [busca, setBusca] = useState(state?.busca || '')
  const [enviando, setEnviando] = useState(null)
  const adotantes = useCarregar(() => api('/adotantes'), [])

  async function triar(a, status) {
    setEnviando(a.id)
    try {
      await api(`/adotantes/${a.id}/triagem`, { metodo: 'PATCH', corpo: { status } })
      avisar(`Cadastro de ${a.nome} ${status}.`)
      adotantes.recarregar()
    } catch (e) {
      avisar(e.message, 'erro')
    } finally {
      setEnviando(null)
    }
  }

  return (
    <section>
      <Cabecalho titulo="Adotantes" />
      <Carregado de={adotantes} vazio="Nenhum adotante cadastrado.">
        {(todos) => {
          const lista = todos.filter((a) => (!triagem || a.status_triagem === triagem) && contem(busca, a.nome, a.email))
          return (
            <>
              <div className="barra">
                <Filtro rotulo="Filtrar por triagem" opcoes={TRIAGEM} itens={todos} campo="status_triagem" valor={triagem} aoMudar={setTriagem} />
                <Busca rotulo="Buscar por nome ou e-mail" valor={busca} aoMudar={setBusca} />
              </div>
              {lista.length === 0 && <div className="vazio"><p>Nenhum adotante encontrado com esse filtro.</p></div>}
              {lista.length > 0 && (
                <table className="tabela">
                  <thead>
                    <tr><th>Adotante</th><th>Telefone</th><th>Moradia</th><th>Triagem</th><th><span className="oculto">Ações</span></th></tr>
                  </thead>
                  <tbody>
                    {lista.map((a) => (
                      <tr key={a.id} data-cy="linha-adotante">
                        <td><strong>{a.nome}</strong><small>{a.email}</small></td>
                        <td>{telefoneBR(a.telefone) || 'Não informado'}</td>
                        <td>
                          {[MORADIAS[a.tipo_moradia], a.cidade].filter(Boolean).join(' em ')}
                          <small>{a.tem_outros_pets ? 'Tem outros animais' : 'Sem outros animais'}</small>
                        </td>
                        <td><Selo status={a.status_triagem} rotulos={TRIAGEM} /></td>
                        <td>
                          <div className="acoes">
                            {a.status_triagem !== 'reprovado' && (
                              <button className={a.status_triagem === 'pendente' ? 'secundario' : 'discreto'} disabled={enviando === a.id} onClick={() => triar(a, 'reprovado')}>Reprovar</button>
                            )}
                            {a.status_triagem !== 'aprovado' && (
                              <button disabled={enviando === a.id} onClick={() => triar(a, 'aprovado')} data-cy="btn-aprovar-triagem">Aprovar</button>
                            )}
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </>
          )
        }}
      </Carregado>
    </section>
  )
}
