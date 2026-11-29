// api.js é o ÚNICO lugar que fala com a API.
// - Põe o token em toda requisição.
// - Em 401 com sessão aberta (token vencido ou conta desativada), limpa a sessão e volta ao login.
// - Transforma {"erro": "..."} da API numa exceção com a mensagem, para a tela mostrar.

const CHAVE = 'sessao-abrigo'

// sessionStorage, e não localStorage: a sessão some ao fechar a aba.
// Importante numa demonstração feita no computador de outra pessoa.
export const armazenamento = {
  ler() {
    try {
      return JSON.parse(sessionStorage.getItem(CHAVE)) || null
    } catch {
      return null
    }
  },
  gravar(sessao) {
    sessionStorage.setItem(CHAVE, JSON.stringify(sessao))
  },
  limpar() {
    sessionStorage.removeItem(CHAVE)
  },
}

export class ErroApi extends Error {
  constructor(status, mensagem) {
    super(mensagem)
    this.status = status
  }
}

export async function api(caminho, { metodo = 'GET', corpo } = {}) {
  const token = armazenamento.ler()?.token
  const cabecalhos = { 'Content-Type': 'application/json' }
  if (token) cabecalhos.Authorization = `Bearer ${token}`

  const resp = await fetch(`/api${caminho}`, {
    method: metodo,
    headers: cabecalhos,
    body: corpo === undefined ? undefined : JSON.stringify(corpo),
  })

  if (resp.status === 401 && token) {
    armazenamento.limpar()
    window.location.assign('/login?expirou=1')
    throw new ErroApi(401, 'sessão expirada')
  }

  const dados = await resp.json().catch(() => null)
  if (!resp.ok) {
    throw new ErroApi(resp.status, dados?.erro || `erro ${resp.status}`)
  }
  return dados
}
