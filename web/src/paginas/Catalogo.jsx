import { useCallback, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { api } from '../api.js'
import { useSessao } from '../sessao.jsx'
import { FotoAnimal, Mensagem, nomeAnimal, useCarregar } from '../componentes/Comuns.jsx'
import PainelAnimal from '../componentes/PainelAnimal.jsx'
import { ESPECIES, SEXOS, idade } from '../rotulos.jsx'

export default function Catalogo() {
  const { papel } = useSessao()
  const local = useLocation()
  const [especie, setEspecie] = useState('')
  const [msg, setMsg] = useState(local.state?.aviso ? { tipo: 'erro', texto: local.state.aviso } : null)
  const [aberto, setAberto] = useState(null) // animal mostrado no painel lateral
  const [enviando, setEnviando] = useState(false)
  const [erroPainel, setErroPainel] = useState(null)

  // status=disponivel: mesmo a equipe logada vê aqui só o catálogo público.
  const { dados: animais, erro, carregando, recarregar } = useCarregar(
    () => api(`/animais?status=disponivel${especie ? `&especie=${especie}` : ''}`),
    [especie],
  )

  const fechar = useCallback(() => setAberto(null), [])
  function abrir(animal) {
    setErroPainel(null)
    setAberto(animal)
  }

  async function querAdotar(animal) {
    setEnviando(true)
    try {
      await api('/pedidos', { metodo: 'POST', corpo: { animal_id: animal.id } })
      setAberto(null)
      setMsg({ tipo: 'ok', texto: `Pedido enviado para ${nomeAnimal(animal)}! Acompanhe em "Minha área".` })
      recarregar()
    } catch (e) {
      setErroPainel({ tipo: 'erro', texto: e.message }) // o erro aparece dentro do painel
    } finally {
      setEnviando(false)
    }
  }

  return (
    <section>
      <div className="destaque-topo">
        <span className="rotulo-topo">Adoção responsável</span>
        <h1>Encontre um novo melhor amigo</h1>
        <p>Cães e gatos que já foram cuidados, vacinados e estão prontos para um lar. Clique em um animal para conhecê-lo.</p>
      </div>
      <div className="barra">
        <label>
          Espécie{' '}
          <select value={especie} onChange={(e) => setEspecie(e.target.value)} data-cy="filtro-especie">
            <option value="">Todas</option>
            <option value="cao">Cães</option>
            <option value="gato">Gatos</option>
          </select>
        </label>
        {!papel && (
          <span className="dica">
            Quer adotar? <Link to="/registrar">Crie sua conta</Link> ou <Link to="/login">entre</Link>.
          </span>
        )}
      </div>
      <Mensagem msg={msg} />
      {erro && <Mensagem msg={{ tipo: 'erro', texto: erro.message }} />}
      {carregando && !animais && <p>Carregando…</p>}
      {animais && animais.length === 0 && <p data-cy="catalogo-vazio">Nenhum animal disponível no momento.</p>}
      <div className="grade">
        {animais?.map((a) => (
          <article key={a.id} className="cartao clicavel" data-cy="card-animal">
            {/* O cartão inteiro é um botão: funciona com mouse e com teclado (Tab + Enter). */}
            <button className="cartao-botao" onClick={() => abrir(a)}>
              <FotoAnimal animal={a} />
              <h3>{nomeAnimal(a)}</h3>
              <p>
                {ESPECIES[a.especie]} · {SEXOS[a.sexo]} · {idade(a)}
              </p>
              <span className="ver-mais">Ver detalhes →</span>
            </button>
          </article>
        ))}
      </div>
      {aberto && (
        <PainelAnimal animal={aberto} papel={papel} aoFechar={fechar} aoAdotar={querAdotar} enviando={enviando} erro={erroPainel} />
      )}
    </section>
  )
}
