import { useId, useState } from 'react'

// Campo de senha com o botão "Mostrar", para conferir o que foi digitado.
export default function CampoSenha({ valor, aoMudar, dica, ...resto }) {
  const [visivel, setVisivel] = useState(false)
  const id = useId()
  return (
    <div className="campo">
      <label htmlFor={id}>Senha</label>
      <div className="senha">
        <input id={id} type={visivel ? 'text' : 'password'} value={valor} onChange={(e) => aoMudar(e.target.value)}
          required aria-describedby={dica ? `${id}-dica` : undefined} {...resto} />
        <button type="button" className="discreto" onClick={() => setVisivel(!visivel)} aria-label={visivel ? 'Ocultar senha' : 'Mostrar senha'}>
          {visivel ? 'Ocultar' : 'Mostrar'}
        </button>
      </div>
      {dica && <span className="dica" id={`${id}-dica`}>{dica}</span>}
    </div>
  )
}
