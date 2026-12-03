// Os poucos ícones do site, desenhados em SVG (nada vem da internet).
const DESENHOS = {
  fechar: <path d="M6 6l12 12M18 6L6 18" />,
  menu: <path d="M4 8h16M4 16h16" />,
  pata: (
    <g fill="currentColor" stroke="none">
      <ellipse cx="4.8" cy="11" rx="2" ry="2.6" /><ellipse cx="9.3" cy="6.3" rx="2" ry="2.7" />
      <ellipse cx="14.7" cy="6.3" rx="2" ry="2.7" /><ellipse cx="19.2" cy="11" rx="2" ry="2.6" />
      <path d="M12 11.5c3.1 0 6 3.2 6 5.9 0 2-1.5 2.9-3.1 2.9-1.2 0-1.9-.5-2.9-.5s-1.7.5-2.9.5C7.5 20.3 6 19.4 6 17.4c0-2.7 2.9-5.9 6-5.9z" />
    </g>
  ),
}

export function Icone({ nome }) {
  return (
    <svg className="desenho" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" aria-hidden="true">
      {DESENHOS[nome]}
    </svg>
  )
}
