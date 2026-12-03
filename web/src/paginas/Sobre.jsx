import { Link } from 'react-router-dom'
import { Cabecalho } from '../componentes/Comuns.jsx'

export default function Sobre() {
  return (
    <section className="leitura" data-cy="pagina-sobre">
      <Cabecalho titulo="Sobre nós" />
      <p>
        O <strong>Adote Pet</strong> é uma organização sem fins lucrativos que existe para unir pets a pessoas que vão
        amá-los. Recebemos cães e gatos resgatados das ruas, entregues por famílias que não puderam mais cuidar deles ou
        encaminhados por outros abrigos.
      </p>
      <p>
        Aqui, cada animal recebe abrigo, alimentação, vacinas, castração e todo o cuidado de que precisa enquanto espera
        por um novo lar. Acreditamos que adoção é um compromisso para a vida inteira; por isso conhecemos cada adotante
        antes de aprovar um pedido e continuamos por perto depois que o pet vai para casa.
      </p>
      <p>
        Nosso trabalho é feito por uma equipe pequena e por voluntários, e se mantém com doações de quem acredita, como
        nós, que todo animal merece uma família.
      </p>

      <h2>Como funciona a adoção</h2>
      <ol>
        <li>Escolha um animal no catálogo e crie sua conta.</li>
        <li>Preencha seu cadastro e envie o pedido.</li>
        <li>A equipe avalia seus dados, e você acompanha a resposta em "Minha área".</li>
      </ol>
      <Link className="botao" to="/">Ver os animais</Link>
    </section>
  )
}
