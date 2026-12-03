// Textos para mostrar os valores que a API usa (ex.: "em_tratamento" → "Em tratamento").

export const ESPECIES = { cao: 'Cão', gato: 'Gato' }
export const SEXOS = { macho: 'Macho', femea: 'Fêmea', desconhecido: 'Não informado' }
export const CASTRACAO = { sim: 'Sim', nao: 'Não', desconhecido: 'Não informado' }
export const STATUS_ANIMAL = {
  disponivel: 'Disponível',
  em_tratamento: 'Em tratamento',
  reservado: 'Reservado',
  adotado: 'Adotado',
  fora_do_abrigo: 'Fora do abrigo',
}
// "devolucao" fica de fora: essa origem só nasce do registro de devolução.
export const ORIGENS = {
  rua_recolhimento: 'Recolhido na rua',
  programa_comunitario: 'Programa comunitário',
  entrega_tutor: 'Entregue pelo tutor',
  outras: 'Outras',
}
export const ORIGENS_TODAS = { ...ORIGENS, devolucao: 'Devolução de adoção' }
export const SAUDE = {
  saudavel: 'Saudável',
  ferido: 'Ferido',
  doente: 'Doente',
  gestante: 'Gestante',
  outro: 'Outro',
}
export const DESFECHOS = {
  adocao: 'Adoção',
  transferencia: 'Transferência',
  obito: 'Óbito',
  devolucao_ao_tutor: 'Devolução ao tutor',
}
export const PROCEDIMENTOS = { vacina: 'Vacina', castracao: 'Castração', tratamento: 'Tratamento' }
export const MORADIAS = { casa: 'Casa', apartamento: 'Apartamento' }
export const TRIAGEM = { pendente: 'Pendente', aprovado: 'Aprovado', reprovado: 'Reprovado' }
export const STATUS_PEDIDO = { em_analise: 'Em análise', aprovado: 'Aprovado', recusado: 'Recusado' }
// O que a tela mostra é a situação: um pedido aprovado vira "Adotado" ou "Devolvido".
export const SITUACAO_PEDIDO = { ...STATUS_PEDIDO, adotado: 'Adotado', devolvido: 'Devolvido' }
export const MOTIVOS_DEVOLUCAO = {
  comportamento: 'Comportamento',
  saude: 'Saúde',
  incompatibilidade: 'Incompatibilidade',
  mudanca: 'Mudança',
  outro: 'Outro',
}

export const PAPEIS = { admin: 'Administrador', funcionario: 'Funcionário', adotante: 'Adotante' }

// Cor do selo de cada status. O texto vem sempre junto: a cor nunca informa sozinha.
export const TONS = {
  disponivel: 'ok', aprovado: 'ok',
  em_tratamento: 'espera', pendente: 'espera', em_analise: 'espera', reservado: 'espera',
  adotado: 'neutro', fora_do_abrigo: 'neutro', devolvido: 'neutro',
  recusado: 'erro', reprovado: 'erro',
}

// idade: "2 anos (aprox.)", "5 meses", "Filhote" ou "Idade não informada".
export function idade(animal, hoje = new Date()) {
  if (!animal.data_nascimento) return animal.filhote ? 'Filhote' : 'Idade não informada'
  const nasc = new Date(animal.data_nascimento + 'T00:00:00')
  let meses = (hoje.getFullYear() - nasc.getFullYear()) * 12 + (hoje.getMonth() - nasc.getMonth())
  if (hoje.getDate() < nasc.getDate()) meses--
  meses = Math.max(meses, 0)
  const texto = meses < 12 ? `${meses} ${meses === 1 ? 'mês' : 'meses'}` : `${Math.floor(meses / 12)} ${meses < 24 ? 'ano' : 'anos'}`
  return animal.nascimento_estimado ? `${texto} (aprox.)` : texto
}

export function dataBR(valor) {
  if (!valor) return '-'
  const d = valor.length === 10 ? new Date(valor + 'T00:00:00') : new Date(valor)
  return d.toLocaleDateString('pt-BR')
}

// juntarAdocoes põe em cada pedido a adoção que nasceu dele (se houver) e a situação atual.
export function juntarAdocoes(pedidos, adocoes) {
  return pedidos.map((p) => {
    const adocao = adocoes.find((a) => a.pedido_id === p.id)
    const situacao = adocao ? (adocao.devolucao ? 'devolvido' : 'adotado') : p.status
    return { ...p, adocao, situacao }
  })
}

// hoje no fuso da pessoa, no formato de <input type="date">. Com toISOString() (UTC),
// depois das 21h em Natal a data já seria a de amanhã, e a API a recusaria.
export function hoje() {
  const d = new Date()
  return new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 10)
}

// "84991110001" → "(84) 99111-0001"; outros formatos ficam como a pessoa digitou.
export function telefoneBR(t) {
  const n = (t || '').replace(/\D/g, '')
  return /^\d{10,11}$/.test(n) ? `(${n.slice(0, 2)}) ${n.slice(2, -4)}-${n.slice(-4)}` : t
}

export function cpfBR(cpf) {
  return (cpf || '').replace(/^(\d{3})(\d{3})(\d{3})(\d{2})$/, '$1.$2.$3-$4')
}

export const raca = (a) => (!a.raca_principal || a.raca_principal === 'SRD' ? 'Sem raça definida' : a.raca_principal)

export const plural = (n, um, varios) => `${n} ${n === 1 ? um : varios}`

export function porcentagem(taxa) {
  return `${((taxa || 0) * 100).toLocaleString('pt-BR', { maximumFractionDigits: 1 })}%`
}

// opcoes transforma um mapa de rótulos em <option>s.
export function opcoes(mapa) {
  return Object.entries(mapa).map(([valor, rotulo]) => (
    <option key={valor} value={valor}>
      {rotulo}
    </option>
  ))
}
