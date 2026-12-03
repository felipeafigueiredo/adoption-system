import { useId, useLayoutEffect, useRef, useState } from 'react'
import { useAvisar } from './Aviso.jsx'
import { Mensagem } from './Comuns.jsx'
import { Icone } from './Icone.jsx'

// Janela por cima da página, com o <dialog> do próprio navegador: ele prende o foco
// dentro da janela, fecha com Esc e, ao fechar, devolve o foco ao botão que a abriu.
export function Dialogo({ titulo, lateral, largo, aoFechar, children, ...resto }) {
  const ref = useRef(null)
  const id = useId()

  useLayoutEffect(() => {
    const janela = ref.current
    janela.showModal()
    janela.querySelector('.dialogo-corpo :is(input, select, textarea)')?.focus() // começa no primeiro campo
    return () => janela.close()
  }, [])

  return (
    <dialog
      ref={ref}
      className={`dialogo ${lateral ? 'lateral' : ''} ${largo ? 'largo' : ''}`}
      aria-labelledby={id}
      onCancel={(e) => e.target === ref.current && aoFechar()}
      // Clicar fora só fecha o painel de leitura; num formulário, perderia o que foi digitado.
      onClick={(e) => lateral && e.target === ref.current && aoFechar()}
      {...resto}
    >
      <div className="dialogo-dentro">
        <header className="dialogo-topo">
          <h2 id={id}>{titulo}</h2>
          <button type="button" className="icone" onClick={aoFechar} aria-label="Fechar" data-cy="dialogo-fechar">
            <Icone nome="fechar" />
          </button>
        </header>
        {children}
      </div>
    </dialog>
  )
}

// Diálogo com formulário, usado por todas as ações da equipe.
// - enviar: faz a chamada à API. Se ela recusar, o motivo aparece aqui dentro e nada se perde.
// - sucesso: texto do aviso (ou função que recebe a resposta da API).
export function DialogoForm({ titulo, confirmar, perigo, enviar, sucesso, aoConcluir, aoFechar, children, ...resto }) {
  const avisar = useAvisar()
  const [erro, setErro] = useState(null)
  const [enviando, setEnviando] = useState(false)

  async function submeter(e) {
    e.preventDefault()
    setEnviando(true)
    setErro(null)
    try {
      const resposta = await enviar()
      avisar(typeof sucesso === 'function' ? sucesso(resposta) : sucesso)
      aoFechar()
      aoConcluir?.(resposta)
    } catch (falha) {
      setErro(falha.message)
      setEnviando(false)
    }
  }

  return (
    <Dialogo titulo={titulo} aoFechar={aoFechar} {...resto}>
      <form onSubmit={submeter} className="formulario">
        <div className="dialogo-corpo">{children}</div>
        <footer className="dialogo-rodape">
          <Mensagem texto={erro} />
          <button type="button" className="secundario" onClick={aoFechar}>Cancelar</button>
          <button type="submit" className={perigo ? 'perigo' : ''} disabled={enviando} data-cy="dialogo-confirmar">
            {enviando ? 'Enviando…' : confirmar}
          </button>
        </footer>
      </form>
    </Dialogo>
  )
}
