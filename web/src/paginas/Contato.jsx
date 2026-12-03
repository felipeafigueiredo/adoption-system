import { Cabecalho } from '../componentes/Comuns.jsx'

// Dados de contato FICTÍCIOS, só para a demonstração do trabalho.
export default function Contato() {
  return (
    <section className="leitura" data-cy="pagina-contato">
      <Cabecalho titulo="Contato" texto="Tem dúvidas sobre adoção, quer ser voluntário ou fazer uma doação? Fale com a gente." />
      <dl className="detalhes">
        <dt>Telefone</dt>
        <dd><a href="tel:+558432000000">(84) 3200-0000</a></dd>
        <dt>WhatsApp</dt>
        <dd>(84) 99900-0000</dd>
        <dt>E-mail</dt>
        <dd><a href="mailto:contato@adotepet.local">contato@adotepet.local</a></dd>
        <dt>Endereço</dt>
        <dd>Rua do Abrigo, 100, Lagoa Nova<br />Natal - RN, CEP 59000-000</dd>
        <dt>Visitas</dt>
        <dd>Terça a sábado, das 9h às 17h</dd>
      </dl>
      <p className="dica">Dados fictícios, usados apenas na demonstração deste trabalho.</p>
    </section>
  )
}
