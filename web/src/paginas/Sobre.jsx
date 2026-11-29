import { Link } from 'react-router-dom'

export default function Sobre() {
  return (
    <section className="texto-institucional" data-cy="pagina-sobre">
      <h1>Sobre nós</h1>
      <p>
        O <strong>Adote Pet</strong> é uma organização sem fins lucrativos que existe para unir pets a pessoas que vão
        amá-los. Recebemos cães e gatos resgatados das ruas, entregues por famílias que não puderam mais cuidar deles ou
        encaminhados por outros abrigos. Aqui, cada animal recebe abrigo, alimentação, vacinas, castração e todo o cuidado
        de que precisa enquanto espera por um novo lar. Acreditamos que adoção é um compromisso para a vida inteira; por
        isso conhecemos cada adotante antes de aprovar um pedido e continuamos por perto depois que o pet vai para casa.
        Nosso trabalho é feito por uma equipe pequena e por voluntários, e se mantém com doações de quem acredita, como
        nós, que todo animal merece uma família.
      </p>
      <p>
        <Link to="/">Conheça os animais disponíveis</Link> ou <Link to="/contato">fale com a gente</Link>.
      </p>
    </section>
  )
}
