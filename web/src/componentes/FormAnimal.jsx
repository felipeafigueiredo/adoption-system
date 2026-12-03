import { useState } from 'react'
import { api } from '../api.js'
import { CASTRACAO, ESPECIES, ORIGENS, SAUDE, SEXOS, hoje, opcoes } from '../rotulos.jsx'
import { nomeAnimal } from './Comuns.jsx'
import { DialogoForm } from './Dialogo.jsx'

const NOVO = {
  nome: '', especie: 'cao', sexo: 'desconhecido', filhote: false, castracao: 'desconhecido',
  raca_principal: '', cor_principal: '', cor_secundaria: '', data_nascimento: '', nascimento_estimado: true, foto_url: '',
}
const ENTRADA = { origem: 'rua_recolhimento', condicao_saude: '', logradouro: '', numero: '', bairro: '', cidade: '', uf: '', cep: '' }

// O mesmo formulário serve para registrar a chegada (animal + primeira entrada) e para
// editar a ficha. As regras (saúde obrigatória, CEP com 8 dígitos, endereço do abrigo
// proibido) são checadas pela API; a tela só mostra a mensagem dela.
export default function FormAnimal({ animal, aoFechar, aoConcluir }) {
  const [f, setF] = useState(animal ? { ...animal, data_nascimento: animal.data_nascimento || '' } : NOVO)
  const [e, setE] = useState(ENTRADA)
  const campo = (estado, mudar) => (nome) => ({
    value: estado[nome],
    onChange: (ev) => mudar({ ...estado, [nome]: ev.target.value }),
  })
  const marca = (nome) => ({ type: 'checkbox', checked: f[nome], onChange: (ev) => setF({ ...f, [nome]: ev.target.checked }) })
  const a = campo(f, setF)
  const c = campo(e, setE)

  function enviar() {
    const dados = Object.fromEntries(Object.keys(NOVO).map((k) => [k, f[k]]))
    if (animal) return api(`/animais/${animal.id}`, { metodo: 'PATCH', corpo: dados })
    const { origem, condicao_saude, ...endereco } = e
    return api('/animais', { metodo: 'POST', corpo: { ...dados, entrada: { origem, condicao_saude, endereco } } })
  }

  return (
    <DialogoForm
      titulo={animal ? 'Editar dados' : 'Novo animal'}
      largo
      confirmar="Salvar"
      enviar={enviar}
      sucesso={(r) => (animal ? 'Dados atualizados.' : `${nomeAnimal(r.animal)} foi cadastrado no abrigo.`)}
      aoFechar={aoFechar}
      aoConcluir={aoConcluir}
      data-cy="form-animal"
    >
      <div className="grade-form">
        <label>Nome<input {...a('nome')} data-cy="animal-nome" /></label>
        <label>Espécie<select {...a('especie')} data-cy="animal-especie">{opcoes(ESPECIES)}</select></label>
        <label>Sexo<select {...a('sexo')}>{opcoes(SEXOS)}</select></label>
        <label>Castrado<select {...a('castracao')}>{opcoes(CASTRACAO)}</select></label>
        <label>Raça<input {...a('raca_principal')} placeholder="Sem raça definida" /></label>
        <label>Cor principal<input {...a('cor_principal')} /></label>
        <label>Segunda cor<input {...a('cor_secundaria')} /></label>
        <label>Nascimento<input type="date" max={hoje()} {...a('data_nascimento')} /></label>
        <label className="linha"><input {...marca('nascimento_estimado')} /> Data aproximada</label>
        <label className="linha"><input {...marca('filhote')} data-cy="animal-filhote" /> É filhote</label>
        <label className="inteira">Link da foto<input type="url" {...a('foto_url')} placeholder="https://" /></label>
      </div>

      {!animal && (
        <fieldset>
          <legend>Chegada ao abrigo</legend>
          <div className="grade-form">
            <label>Origem<select {...c('origem')} data-cy="entrada-origem">{opcoes(ORIGENS)}</select></label>
            <label>
              Condição de saúde
              <select {...c('condicao_saude')} data-cy="entrada-saude"><option value="">Selecione</option>{opcoes(SAUDE)}</select>
            </label>
          </div>
          <details>
            <summary>Local onde foi encontrado (opcional)</summary>
            <div className="grade-form">
              <label>Rua ou avenida<input {...c('logradouro')} data-cy="entrada-logradouro" /></label>
              <label>Número<input {...c('numero')} data-cy="entrada-numero" /></label>
              <label>Bairro<input {...c('bairro')} /></label>
              <label>Cidade<input {...c('cidade')} /></label>
              <label>UF<input {...c('uf')} maxLength={2} /></label>
              <label>CEP<input {...c('cep')} inputMode="numeric" placeholder="00000-000" data-cy="entrada-cep" /></label>
            </div>
          </details>
        </fieldset>
      )}
    </DialogoForm>
  )
}
