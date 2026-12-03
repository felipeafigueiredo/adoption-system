// api.js é o ÚNICO lugar que fala com a API.
// - Põe o token em toda requisição.
// - Em 401 com sessão aberta (token vencido ou conta desativada), avisa a sessão (evento
//   "sessao-expirada"); quem decide o que mostrar é o SessaoProvider.
// - Depois de qualquer alteração que deu certo, avisa com o evento "dados-alterados"
//   (o menu usa para atualizar o número de pedidos em análise).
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

// "token" só é passado no login, quando a sessão ainda não foi gravada.
export async function api(caminho, { metodo = 'GET', corpo, token = armazenamento.ler()?.token } = {}) {
  const cabecalhos = { 'Content-Type': 'application/json' }
  if (token) cabecalhos.Authorization = `Bearer ${token}`

  let resp
  try {
    resp = await fetch(`/api${caminho}`, {
      method: metodo,
      headers: cabecalhos,
      body: corpo === undefined ? undefined : JSON.stringify(corpo),
    })
  } catch {
    throw new ErroApi(0, 'Sem conexão com o servidor. Confira a internet e tente de novo.')
  }

  if (resp.status === 401 && token) {
    // Só encerra se a sessão atual ainda é a desta requisição (a pessoa pode ter entrado de novo).
    if (armazenamento.ler()?.token === token) window.dispatchEvent(new Event('sessao-expirada'))
    throw new ErroApi(401, 'Sua sessão expirou. Entre de novo.')
  }

  const dados = await resp.json().catch(() => null)
  if (!resp.ok) {
    throw new ErroApi(resp.status, dados?.erro || 'O servidor não respondeu como esperado. Tente de novo em instantes.')
  }
  if (metodo !== 'GET') window.dispatchEvent(new Event('dados-alterados'))
  return dados
}
