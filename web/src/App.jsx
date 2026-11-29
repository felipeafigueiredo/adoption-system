import { Link, Navigate, Route, Routes, useLocation } from 'react-router-dom'
import { useSessao } from './sessao.jsx'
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
    return <Navigate to="/" replace state={{ aviso: 'Você não tem acesso a essa página.' }} />
  }
  return children
}

export default function App() {
  return (
    <>
      <Menu />
      <main className="conteudo">
        <Routes>
          <Route path="/" element={<Catalogo />} />
          <Route path="/sobre" element={<Sobre />} />
          <Route path="/contato" element={<Contato />} />
          <Route path="/login" element={<Login />} />
          <Route path="/registrar" element={<Registrar />} />
          <Route path="/minha-area" element={<Protegida papeis={['adotante']}><MinhaArea /></Protegida>} />
          <Route path="/abrigo/animais" element={<Protegida papeis={EQUIPE}><AbrigoAnimais /></Protegida>} />
          <Route path="/abrigo/animais/:id" element={<Protegida papeis={EQUIPE}><AbrigoAnimal /></Protegida>} />
          <Route path="/abrigo/pedidos" element={<Protegida papeis={EQUIPE}><AbrigoPedidos /></Protegida>} />
          <Route path="/abrigo/adotantes" element={<Protegida papeis={EQUIPE}><AbrigoAdotantes /></Protegida>} />
          <Route path="/admin" element={<Protegida papeis={['admin']}><Admin /></Protegida>} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </main>
      <footer className="rodape">
        <div className="rodape-dentro">
          <span><strong>Adote Pet</strong> · unindo pets a pessoas que os amam · Natal, RN</span>
          <nav>
            <Link to="/">Catálogo</Link>
            <Link to="/sobre">Sobre nós</Link>
            <Link to="/contato">Contato</Link>
          </nav>
        </div>
      </footer>
    </>
  )
}
