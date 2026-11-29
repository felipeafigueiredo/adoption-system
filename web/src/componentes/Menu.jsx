import { NavLink, useNavigate } from 'react-router-dom'
import { useSessao } from '../sessao.jsx'

// O menu mostra só os links do papel de quem está logado.
export default function Menu() {
  const { usuario, papel, ehEquipe, sair } = useSessao()
  const navegar = useNavigate()

  // Ao sair numa página protegida, ela ainda pode mandar para o login guardando
  // "voltar para esta página". O Login só obedece se a próxima pessoa puder
  // abrir a página (destinoAposLogin, erro E18).
  function clicarSair() {
    navegar('/', { replace: true })
    sair()
  }

  return (
    <header className="menu">
      <NavLink to="/" className="marca">🐾 Adote Pet</NavLink>
      <nav>
        <NavLink to="/" end>Catálogo</NavLink>
        <NavLink to="/sobre" data-cy="menu-sobre">Sobre nós</NavLink>
        <NavLink to="/contato" data-cy="menu-contato">Contato</NavLink>
        {papel === 'adotante' && <NavLink to="/minha-area" data-cy="menu-minha-area">Minha área</NavLink>}
        {ehEquipe && (
          <>
            <NavLink to="/abrigo/animais" data-cy="menu-animais">Animais</NavLink>
            <NavLink to="/abrigo/pedidos" data-cy="menu-pedidos">Pedidos</NavLink>
            <NavLink to="/abrigo/adotantes" data-cy="menu-adotantes">Adotantes e adoções</NavLink>
          </>
        )}
        {papel === 'admin' && <NavLink to="/admin" data-cy="menu-admin">Painel</NavLink>}
      </nav>
      <div className="conta">
        {usuario ? (
          <>
            <span data-cy="usuario-logado">{usuario.email} ({usuario.papel})</span>
            <button className="secundario" onClick={clicarSair} data-cy="sair">Sair</button>
          </>
        ) : (
          <>
            <NavLink to="/login" data-cy="menu-login">Entrar</NavLink>
            <NavLink to="/registrar">Criar conta</NavLink>
          </>
        )}
      </div>
    </header>
  )
}
