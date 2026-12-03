// Retrato desenhado para animais sem foto. A cor do pelo vem do cadastro do animal.
const PELOS = [
  ['pret', '#55565a'], ['branc', '#f4f0e8'], ['caramel', '#c69c70'], ['laranj', '#d6a06c'], ['amarel', '#dcc293'],
  ['crem', '#e7d8bf'], ['cinza', '#9fa4a8'], ['rajad', '#a8937c'], ['marrom', '#86695a'], ['tricolor', '#b8906a'],
]

export default function Retrato({ animal }) {
  const cor = (animal.cor_principal || '').toLowerCase()
  const pelo = PELOS.find(([trecho]) => cor.includes(trecho))?.[1] || '#c3ad92'
  const traco = pelo === '#55565a' ? '#f0e6d2' : '#33322f'
  const gato = animal.especie === 'gato'
  return (
    <svg className="foto retrato" viewBox="0 0 200 150" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
      <path d="M44 150c2-30 24-44 56-44s54 14 56 44z" fill={pelo} />
      <path d="M44 150c2-30 24-44 56-44s54 14 56 44z" fill="#000" opacity="0.1" />
      {gato ? (
        <g>
          <path d="M60 80 57 36c0-5 4-7 8-4l27 20zM140 80l3-44c0-5-4-7-8-4l-27 20z" fill={pelo} />
          <path d="M66 62 64 43l14 10zM134 62l2-19-14 10z" fill="#b98378" opacity="0.5" />
          <ellipse cx="100" cy="82" rx="45" ry="37" fill={pelo} />
          <ellipse cx="100" cy="96" rx="17" ry="12" fill="#fff" opacity="0.3" />
          <ellipse cx="82" cy="80" rx="3.8" ry="5" fill={traco} />
          <ellipse cx="118" cy="80" rx="3.8" ry="5" fill={traco} />
          <path d="M96 90h8l-4 4.5z" fill="#a8685c" />
          <path d="M100 94.5v3m0 0c-2 4-7 4-9 1m9-1c2 4 7 4 9 1" fill="none" stroke={traco} strokeWidth="1.6" strokeLinecap="round" />
          <path d="M72 92l-20-3m20 8-19 3m75-8 20-3m-20 8 19 3" stroke={traco} strokeWidth="1" strokeLinecap="round" opacity="0.35" />
        </g>
      ) : (
        <g>
          <path d="M100 38c25 0 40 18 40 42s-16 43-40 43-40-19-40-43 15-42 40-42z" fill={pelo} />
          <ellipse cx="100" cy="99" rx="22" ry="19" fill="#fff" opacity="0.35" />
          <g fill={pelo}>
            <path d="M74 43c-20-5-34 10-35 35-1 18 14 24 20 9 4-10 4-27 15-44zM126 43c20-5 34 10 35 35 1 18-14 24-20 9-4-10-4-27-15-44z" />
            <path d="M74 43c-20-5-34 10-35 35-1 18 14 24 20 9 4-10 4-27 15-44zM126 43c20-5 34 10 35 35 1 18-14 24-20 9-4-10-4-27-15-44z" fill="#000" opacity="0.2" />
          </g>
          <circle cx="84" cy="77" r="4.2" fill={traco} />
          <circle cx="116" cy="77" r="4.2" fill={traco} />
          <ellipse cx="100" cy="91" rx="7.5" ry="5.3" fill="#33322f" />
          <path d="M100 96v5m0 0c-2 5-8 5-11 1m11-1c2 5 8 5 11 1" fill="none" stroke="#33322f" strokeWidth="1.8" strokeLinecap="round" />
        </g>
      )}
    </svg>
  )
}
