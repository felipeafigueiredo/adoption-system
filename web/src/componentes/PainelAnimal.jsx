import { useEffect, useRef } from 'react'
import { Link } from 'react-router-dom'
import { FotoAnimal, Mensagem, nomeAnimal } from './Comuns.jsx'
import { CASTRACAO, ESPECIES, SEXOS, dataBR, idade } from '../rotulos.jsx'

// Painel que desliza da lateral com todos os detalhes de um animal do catálogo.
// Não troca de página: o catálogo continua aberto por trás.
// Fecha com o botão ×, com a tecla Esc ou clicando fora do painel.
export default function PainelAnimal({ animal, papel, aoFechar, aoAdotar, enviando, erro }) {
  const botaoFechar = useRef(null)

  useEffect(() => {
    botaoFechar.current?.focus() // o foco vai para o painel (acessibilidade e teclado)
    const tecla = (e) => e.key === 'Escape' && aoFechar()
    document.addEventListener('keydown', tecla)
    document.body.style.overflow = 'hidden' // a página de trás não rola junto
    return () => {
      document.removeEventListener('keydown', tecla)
      document.body.style.overflow = ''
    }
  }, [aoFechar])

  const nome = nomeAnimal(animal)
  const cores = [animal.cor_principal, animal.cor_secundaria].filter(Boolean).join(' e ')
  const nascimento = animal.data_nascimento
    ? `${dataBR(animal.data_nascimento)}${animal.nascimento_estimado ? ' (estimada)' : ''}`
    : 'Não informada'

  return (
    <div className="painel-fundo" onClick={aoFechar}>
      <aside
        className="painel"
        role="dialog"
        aria-modal="true"
        aria-labelledby="painel-titulo"
        onClick={(e) => e.stopPropagation()} // clicar dentro não fecha
        data-cy="painel-animal"
      >
        <div className="painel-topo">
          <h2 id="painel-titulo">{nome}</h2>
          <button ref={botaoFechar} className="fechar" onClick={aoFechar} aria-label="Fechar" data-cy="painel-fechar">
            ×
          </button>
        </div>

        <FotoAnimal animal={animal} />

        <dl className="detalhes">
          <dt>Espécie</dt><dd>{ESPECIES[animal.especie]}</dd>
          <dt>Sexo</dt><dd>{SEXOS[animal.sexo]}</dd>
          <dt>Idade</dt><dd>{idade(animal)}</dd>
          <dt>Nascimento</dt><dd>{nascimento}</dd>
          <dt>Filhote</dt><dd>{animal.filhote ? 'Sim' : 'Não'}</dd>
          <dt>Castrado</dt><dd>{CASTRACAO[animal.castracao]}</dd>
          <dt>Raça</dt><dd>{animal.raca_principal || 'Sem raça definida'}</dd>
          <dt>Cor</dt><dd>{cores || 'Não informada'}</dd>
        </dl>

        <div className="painel-rodape">
          <Mensagem msg={erro} />
          {papel === 'adotante' && (
            <button onClick={() => aoAdotar(animal)} disabled={enviando} data-cy="btn-adotar">
              {enviando ? 'Enviando…' : 'Quero adotar'}
            </button>
          )}
          {!papel && (
            <p className="dica">
              Para adotar {nome}, <Link to="/registrar">crie sua conta</Link> ou <Link to="/login">entre</Link>.
            </p>
          )}
          {papel && papel !== 'adotante' && (
            <p className="dica">Pedidos de adoção são feitos pela conta de um adotante.</p>
          )}
        </div>
      </aside>
    </div>
  )
}
