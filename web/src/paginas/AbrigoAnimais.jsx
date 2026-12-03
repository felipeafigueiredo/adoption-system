import { useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api.js'
import { Busca, Cabecalho, Carregado, Filtro, FotoAnimal, Selo, contem, nomeAnimal, useCarregar } from '../componentes/Comuns.jsx'
import FormAnimal from '../componentes/FormAnimal.jsx'
import { ESPECIES, SEXOS, STATUS_ANIMAL, idade, raca } from '../rotulos.jsx'

export default function AbrigoAnimais() {
  const [status, setStatus] = useState('')
  const [busca, setBusca] = useState('')
  const [novo, setNovo] = useState(false)
  const animais = useCarregar(() => api('/animais'), [])

  return (
    <section>
      <Cabecalho titulo="Animais">
        <button onClick={() => setNovo(true)} data-cy="btn-novo-animal">Novo animal</button>
      </Cabecalho>
      {novo && <FormAnimal aoFechar={() => setNovo(false)} aoConcluir={animais.recarregar} />}

      <Carregado de={animais} vazio="Nenhum animal cadastrado.">
        {(todos) => {
          const lista = todos.filter((a) => (!status || a.status === status) && contem(busca, nomeAnimal(a), raca(a)))
          return (
            <>
              <div className="barra">
                <Filtro rotulo="Filtrar por status" opcoes={STATUS_ANIMAL} itens={todos} campo="status" valor={status} aoMudar={setStatus} />
                <Busca rotulo="Buscar por nome ou raça" valor={busca} aoMudar={setBusca} />
              </div>
              {lista.length === 0 && <div className="vazio"><p>Nenhum animal encontrado com esse filtro.</p></div>}
              {lista.length > 0 && (
                <table className="tabela">
                  <thead>
                    <tr><th>Animal</th><th>Espécie</th><th>Sexo</th><th>Idade</th><th>Status</th></tr>
                  </thead>
                  <tbody>
                    {lista.map((a) => (
                      <tr key={a.id} className="clicavel" data-cy="linha-animal">
                        <td>
                          <div className="identidade">
                            <FotoAnimal animal={a} />
                            <div>
                              {/* O link cobre a linha inteira (CSS): não precisa de um "Ver ficha" repetido. */}
                              <Link to={`/abrigo/animais/${a.id}`} data-cy="ver-animal">{nomeAnimal(a)}</Link>
                              <small>{raca(a)}</small>
                            </div>
                          </div>
                        </td>
                        <td>{ESPECIES[a.especie]}</td>
                        <td>{SEXOS[a.sexo]}</td>
                        <td>{idade(a)}</td>
                        <td><Selo status={a.status} rotulos={STATUS_ANIMAL} /></td>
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
