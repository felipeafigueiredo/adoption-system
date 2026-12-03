import { useState } from 'react'
import { api } from '../api.js'
import { useSessao } from '../sessao.jsx'
import { Cabecalho, Carregado, useCarregar } from '../componentes/Comuns.jsx'
import CampoSenha from '../componentes/CampoSenha.jsx'
import { DialogoForm } from '../componentes/Dialogo.jsx'
import { ESPECIES, plural, porcentagem } from '../rotulos.jsx'

export default function Admin() {
  const { recursos } = useSessao()
  const [novo, setNovo] = useState(false)
  return (
    <section>
      <Cabecalho titulo="Painel">
        <button className="secundario" onClick={() => setNovo(true)} data-cy="btn-novo-funcionario">Nova conta de funcionário</button>
      </Cabecalho>
      {/* Feature flag: com FEATURE_INDICADORES desligada, a API nem tem a rota. */}
      {recursos.indicadores === false && <p className="dica">O painel de indicadores está desligado nesta instalação.</p>}
      {recursos.indicadores && <Indicadores />}
      {novo && <NovoFuncionario aoFechar={() => setNovo(false)} />}
    </section>
  )
}

function Indicadores() {
  const indicadores = useCarregar(() => api('/indicadores'), [])
  return (
    <Carregado de={indicadores}>
      {(ind) => (
        <>
          <dl className="indicadores caixa" data-cy="indicadores">
            <Numero titulo="Taxa de adoção" valor={porcentagem(ind.taxa_adocao)}
              detalhe={`${ind.adocoes} de ${plural(ind.entradas_encerradas, 'saída', 'saídas')} do abrigo`} />
            <Numero titulo="Tempo até a adoção" valor={`${ind.tempo_medio_adocao_dias.toLocaleString('pt-BR', { maximumFractionDigits: 1 })} dias`}
              detalhe="Média desde a chegada" />
            <Numero titulo="Taxa de devolução" valor={porcentagem(ind.taxa_devolucao)}
              detalhe={`${ind.devolucoes} de ${plural(ind.adocoes, 'adoção', 'adoções')}`} />
          </dl>
          <h2>Reentradas no abrigo, por espécie</h2>
          <div className="caixa grafico" data-cy="grafico-reentrada">
            {ind.reentrada_por_especie.length === 0 && <p className="dica">Nenhuma entrada registrada.</p>}
            {ind.reentrada_por_especie.map((r) => (
              <div key={r.especie} className="barra-grafico">
                <span>{ESPECIES[r.especie]}</span>
                <div className="trilho"><div style={{ width: `${r.taxa * 100}%` }} /></div>
                <span><strong>{porcentagem(r.taxa)}</strong> {r.reentradas} de {plural(r.entradas, 'entrada', 'entradas')}</span>
              </div>
            ))}
          </div>
        </>
      )}
    </Carregado>
  )
}

function Numero({ titulo, valor, detalhe }) {
  return (
    <div>
      <dt>{titulo}</dt>
      <dd className="numero">{valor}</dd>
      <dd className="dica">{detalhe}</dd>
    </div>
  )
}

function NovoFuncionario({ aoFechar }) {
  const [email, setEmail] = useState('')
  const [senha, setSenha] = useState('')
  return (
    <DialogoForm titulo="Nova conta de funcionário" confirmar="Criar conta" sucesso={`Conta criada para ${email}.`} aoFechar={aoFechar}
      enviar={() => api('/usuarios', { metodo: 'POST', corpo: { email, senha } })}>
      <label>E-mail<input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required autoComplete="off" /></label>
      <CampoSenha valor={senha} aoMudar={setSenha} dica="De 8 a 72 caracteres." minLength={8} maxLength={72} autoComplete="new-password" />
    </DialogoForm>
  )
}
