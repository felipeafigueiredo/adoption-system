// Textos para mostrar os valores que a API usa (ex.: "em_tratamento" → "Em tratamento").

export const ESPECIES = { cao: 'Cão', gato: 'Gato' }
export const SEXOS = { macho: 'Macho', femea: 'Fêmea', desconhecido: 'Não informado' }
export const CASTRACAO = { sim: 'Sim', nao: 'Não', desconhecido: 'Não se sabe' }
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
export const MOTIVOS_DEVOLUCAO = {
  comportamento: 'Comportamento',
  saude: 'Saúde',
  incompatibilidade: 'Incompatibilidade',
  mudanca: 'Mudança',
  outro: 'Outro',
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

export function porcentagem(taxa) {
  return `${Math.round((taxa || 0) * 1000) / 10}%`
}

// opcoes transforma um mapa de rótulos em <option>s.
export function opcoes(mapa) {
  return Object.entries(mapa).map(([valor, rotulo]) => (
    <option key={valor} value={valor}>
      {rotulo}
    </option>
  ))
}
