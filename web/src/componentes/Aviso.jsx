import { createContext, useCallback, useContext, useEffect, useState } from 'react'
import { Icone } from './Icone.jsx'

// Avisos do sistema ("Pedido enviado", "Sua sessão expirou"). Ficam fixos no rodapé da
// janela: aparecem mesmo para quem rolou a página. Um por vez; o novo substitui o anterior.
const AvisoContexto = createContext(() => {})
export const useAvisar = () => useContext(AvisoContexto)

export function AvisoProvider({ children }) {
  const [aviso, setAviso] = useState(null)
  const avisar = useCallback((texto, tipo = 'ok') => setAviso({ texto, tipo }), [])

  useEffect(() => {
    if (!aviso) return
    const relogio = setTimeout(() => setAviso(null), aviso.tipo === 'erro' ? 12000 : 7000)
    return () => clearTimeout(relogio)
  }, [aviso])

  return (
    <AvisoContexto value={avisar}>
      {children}
      {/* A região existe desde o início: só assim o leitor de tela anuncia o que entra nela. */}
      <div className="avisos" aria-live="polite">
        {aviso && (
          <div className={`aviso ${aviso.tipo}`}>
            <span data-cy="mensagem">{aviso.texto}</span>
            <button className="icone" onClick={() => setAviso(null)} aria-label="Fechar aviso"><Icone nome="fechar" /></button>
          </div>
        )}
      </div>
    </AvisoContexto>
  )
}
