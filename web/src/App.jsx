import { useEffect } from 'react'
import { Link, Navigate, Route, Routes, useLocation, useNavigate } from 'react-router-dom'
import { useSessao } from './sessao.jsx'
import { useAvisar } from './componentes/Aviso.jsx'
import { Cabecalho } from './componentes/Comuns.jsx'
import Menu from './componentes/Menu.jsx'
import Catalogo from './paginas/Catalogo.jsx'
import Login from './paginas/Login.jsx'
import Registrar from './paginas/Registrar.jsx'
import MinhaArea from './paginas/MinhaArea.jsx'
import AbrigoAnimais from './paginas/AbrigoAnimais.jsx'
import AbrigoAnimal from './paginas/AbrigoAnimal.jsx'
import AbrigoPedidos from './paginas/AbrigoPedidos.jsx'
import AbrigoAdotantes from './paginas/AbrigoAdotantes.jsx'
import Admin from './paginas/Admin.jsx'
import Sobre from './paginas/Sobre.jsx'
import Contato from './paginas/Contato.jsx'

const EQUIPE = ['funcionario', 'admin']

// Protegida esconde a página de quem não tem o papel. Isso é só conforto:
// quem garante a permissão de verdade é a API (401/403 em cada rota).
function Protegida({ papeis, children }) {
  const { usuario } = useSessao()
  const local = useLocation()
  if (!usuario) return <Navigate to="/login" replace state={{ voltarPara: local.pathname }} />
  if (!papeis.includes(usuario.papel)) {
    return <Navigate to="/" replace state={{ aviso: 'Você não tem acesso a essa página.', tipo: 'erro' }} />
  }
  return children
}

// Sair é uma rota pública: ao chegar aqui a página protegida já saiu da tela, e por isso
// não tenta mais mandar a pessoa para o login quando a sessão acaba (erro E19).
function Sair() {
  const { usuario, sair } = useSessao()
  useEffect(() => { sair() }, []) // eslint-disable-line react-hooks/exhaustive-deps
  return usuario ? null : <Navigate to="/" replace state={{ aviso: 'Você saiu da sua conta.' }} />
}

// Ao trocar de página: volta ao topo e mostra o aviso que veio junto com a navegação.
// O aviso é apagado do histórico, para não reaparecer ao recarregar.
function AoNavegar() {
  const avisar = useAvisar()
  const navegar = useNavigate()
  const { pathname, search, state } = useLocation()
  useEffect(() => { window.scrollTo(0, 0) }, [pathname]) // com chaves: o Chrome novo devolve uma Promise aqui
  useEffect(() => {
    if (!state?.aviso) return
    avisar(state.aviso, state.tipo)
    navegar(pathname + search, { replace: true, state: { ...state, aviso: undefined } })
  }, [state]) // eslint-disable-line react-hooks/exhaustive-deps
  return null
}

export default function App() {
  const { ehEquipe } = useSessao()
  return (
    <>
      <a className="pular" href="#conteudo">Ir para o conteúdo</a>
      <AoNavegar />
      <Menu />
      <main className="conteudo" id="conteudo" tabIndex={-1}>
        <Routes>
          <Route path="/" element={<Catalogo />} />
          <Route path="/sobre" element={<Sobre />} />
          <Route path="/contato" element={<Contato />} />
          <Route path="/login" element={<Login />} />
          <Route path="/registrar" element={<Registrar />} />
          <Route path="/sair" element={<Sair />} />
          <Route path="/minha-area" element={<Protegida papeis={['adotante']}><MinhaArea /></Protegida>} />
          <Route path="/abrigo/animais" element={<Protegida papeis={EQUIPE}><AbrigoAnimais /></Protegida>} />
          <Route path="/abrigo/animais/:id" element={<Protegida papeis={EQUIPE}><AbrigoAnimal /></Protegida>} />
          <Route path="/abrigo/pedidos" element={<Protegida papeis={EQUIPE}><AbrigoPedidos /></Protegida>} />
          <Route path="/abrigo/adotantes" element={<Protegida papeis={EQUIPE}><AbrigoAdotantes /></Protegida>} />
          <Route path="/admin" element={<Protegida papeis={['admin']}><Admin /></Protegida>} />
          <Route path="*" element={<NaoEncontrada />} />
        </Routes>
      </main>
      <footer className="rodape">
        <span>Adote Pet · Natal, RN</span>
        {/* Visitante e adotante já têm estes links no menu; a equipe, só aqui. */}
        {ehEquipe && (
          <nav aria-label="Site público">
            <Link to="/">Catálogo público</Link>
            <Link to="/sobre">Sobre nós</Link>
            <Link to="/contato">Contato</Link>
          </nav>
        )}
      </footer>
    </>
  )
}

function NaoEncontrada() {
  return (
    <section>
      <Cabecalho titulo="Página não encontrada" texto="O endereço pode ter mudado ou sido digitado errado." />
      <Link className="botao secundario" to="/">Ver os animais</Link>
    </section>
  )
}
