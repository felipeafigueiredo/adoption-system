import { Link } from 'react-router-dom'
import { FotoAnimal, Mensagem, nomeAnimal } from './Comuns.jsx'
import { Dialogo } from './Dialogo.jsx'
import { CASTRACAO, ESPECIES, SEXOS, idade, raca } from '../rotulos.jsx'

// Painel que desliza da lateral com todos os detalhes de um animal do catálogo.
// Não troca de página: o catálogo continua aberto por trás.
export default function PainelAnimal({ animal, papel, semCadastro, pedido, aoFechar, aoAdotar, enviando, erro }) {
  const nome = nomeAnimal(animal)
  const cores = [animal.cor_principal, animal.cor_secundaria].filter(Boolean).join(' e ')
  const voltar = { voltarPara: `/?animal=${animal.id}` } // depois do login, reabre este painel

  return (
    <Dialogo titulo={nome} lateral aoFechar={aoFechar} data-cy="painel-animal">
      <div className="painel-corpo">
        <FotoAnimal animal={animal} />
        <dl className="detalhes">
          <dt>Espécie</dt><dd>{ESPECIES[animal.especie]}</dd>
          <dt>Sexo</dt><dd>{SEXOS[animal.sexo]}</dd>
          <dt>Idade</dt><dd>{idade(animal)}</dd>
          <dt>Raça</dt><dd>{raca(animal)}</dd>
          <dt>Cor</dt><dd>{cores || 'Não informada'}</dd>
          <dt>Castrado</dt><dd>{CASTRACAO[animal.castracao]}</dd>
        </dl>
      </div>

      <footer className="dialogo-rodape">
        <Mensagem texto={erro} />
        {!papel && (
          <>
            <Link className="botao" to="/login" state={voltar}>Entrar para adotar</Link>
            <p className="dica">Ainda não tem conta? <Link to="/registrar" state={voltar}>Crie uma</Link>.</p>
          </>
        )}
        {papel === 'adotante' && (
          pedido ? (
            <p>Seu pedido está em análise. <Link to="/minha-area">Acompanhar</Link></p>
          ) : semCadastro ? (
            <>
              <p className="dica">Para pedir a adoção, o abrigo precisa dos seus dados.</p>
              <Link className="botao" to="/minha-area" state={voltar}>Preencher cadastro</Link>
            </>
          ) : (
            <button onClick={() => aoAdotar(animal)} disabled={enviando} data-cy="btn-adotar">
              {enviando ? 'Enviando…' : 'Quero adotar'}
            </button>
          )
        )}
        {papel && papel !== 'adotante' && <Link className="botao secundario" to={`/abrigo/animais/${animal.id}`}>Abrir ficha do animal</Link>}
      </footer>
    </Dialogo>
  )
}
