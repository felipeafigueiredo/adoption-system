import { useEffect, useState } from 'react'
import { Link, NavLink, useLocation } from 'react-router-dom'
import { api } from '../api.js'
import { useSessao } from '../sessao.jsx'
import { PAPEIS } from '../rotulos.jsx'
import { useCarregar } from './Comuns.jsx'
import { Icone } from './Icone.jsx'

// O menu mostra só o que o papel de quem está logado usa: a equipe vê as ferramentas
// do abrigo; visitante e adotante veem o site público.
export default function Menu() {
  const { usuario, papel, ehEquipe } = useSessao()
  const { pathname } = useLocation()
  const [aberto, setAberto] = useState(false) // só em telas pequenas
  useEffect(() => setAberto(false), [pathname])

  return (
    <header className={`menu ${aberto ? 'aberto' : ''}`}>
      <div className="menu-dentro">
        <Link to="/" className="marca"><Icone nome="pata" /> Adote Pet</Link>
        <button className="icone abrir-menu" onClick={() => setAberto(!aberto)} aria-expanded={aberto} aria-label={aberto ? 'Fechar menu' : 'Abrir menu'}>
          <Icone nome={aberto ? 'fechar' : 'menu'} />
        </button>
        <nav aria-label="Principal">
          {ehEquipe ? (
            <>
              {papel === 'admin' && <NavLink to="/admin" data-cy="menu-admin">Painel</NavLink>}
              <NavLink to="/abrigo/pedidos" data-cy="menu-pedidos">Pedidos <EmAnalise /></NavLink>
              <NavLink to="/abrigo/animais" data-cy="menu-animais">Animais</NavLink>
              <NavLink to="/abrigo/adotantes" data-cy="menu-adotantes">Adotantes</NavLink>
            </>
          ) : (
            <>
              <NavLink to="/" end>Catálogo</NavLink>
              <NavLink to="/sobre" data-cy="menu-sobre">Sobre nós</NavLink>
              <NavLink to="/contato" data-cy="menu-contato">Contato</NavLink>
              {papel === 'adotante' && <NavLink to="/minha-area" data-cy="menu-minha-area">Minha área</NavLink>}
            </>
          )}
        </nav>
        <div className="conta">
          {usuario ? (
            <>
              <span className="quem" data-cy="usuario-logado">{usuario.email}<small>{PAPEIS[papel]}</small></span>
              <Link key="sair" className="botao secundario" to="/sair" data-cy="sair">Sair</Link>
            </>
          ) : (
            <>
              <Link className="botao discreto" to="/login" data-cy="menu-login">Entrar</Link>
              <Link className="botao" to="/registrar">Criar conta</Link>
            </>
          )}
        </div>
      </div>
    </header>
  )
}

// Quantos pedidos esperam uma decisão. Atualiza sozinho depois de qualquer alteração.
function EmAnalise() {
  const { dados, recarregar } = useCarregar(() => api('/pedidos?status=em_analise'), [])
  useEffect(() => {
    window.addEventListener('dados-alterados', recarregar)
    return () => window.removeEventListener('dados-alterados', recarregar)
  }, [recarregar])
  if (!dados?.length) return null
  return <span className="contador" title="Pedidos em análise">{dados.length}</span>
}
