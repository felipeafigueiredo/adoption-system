import { useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { api } from '../api.js'
import { useSessao } from '../sessao.jsx'
import { useAvisar } from '../componentes/Aviso.jsx'
import { Cabecalho, Carregado, Filtro, FotoAnimal, nomeAnimal, useCarregar } from '../componentes/Comuns.jsx'
import PainelAnimal from '../componentes/PainelAnimal.jsx'
import { SEXOS, idade } from '../rotulos.jsx'

export default function Catalogo() {
  const { papel } = useSessao()
  const avisar = useAvisar()
  const [especie, setEspecie] = useState('')
  const [enviando, setEnviando] = useState(false)
  const [erro, setErro] = useState(null)

  // O animal aberto fica no endereço (/?animal=3): dá para compartilhar o link,
  // e o "voltar" do navegador fecha o painel.
  const [params, setParams] = useSearchParams()

  // status=disponivel: mesmo a equipe logada vê aqui só o catálogo público.
  const animais = useCarregar(() => api('/animais?status=disponivel'), [papel])

  // Do adotante, interessa saber se já tem cadastro e o que já pediu.
  const meu = useCarregar(async () => {
    if (papel !== 'adotante') return { pedidos: [] }
    const [pedidos, semCadastro] = await Promise.all([
      api('/pedidos?status=em_analise'),
      api('/adotantes/eu').then(() => false).catch((e) => e.status === 404),
    ])
    return { pedidos, semCadastro }
  }, [papel])
  const pedidoDe = (a) => meu.dados?.pedidos.find((p) => p.animal_id === a.id)

  const aberto = animais.dados?.find((a) => String(a.id) === params.get('animal'))
  function fechar() {
    setErro(null)
    setParams({}, { replace: true, preventScrollReset: true })
  }

  async function querAdotar(animal) {
    setEnviando(true)
    setErro(null)
    try {
      await api('/pedidos', { metodo: 'POST', corpo: { animal_id: animal.id } })
      fechar()
      avisar(`Pedido enviado para ${nomeAnimal(animal)}. Acompanhe em "Minha área".`)
      meu.recarregar()
    } catch (e) {
      setErro(e.message) // o erro aparece dentro do painel
    } finally {
      setEnviando(false)
    }
  }

  return (
    <section className="catalogo">
      <Cabecalho titulo="Encontre um novo melhor amigo" texto="Cães e gatos cuidados pelo abrigo e prontos para um lar." />
      <Carregado de={animais} vazio="Nenhum animal disponível no momento. Volte em alguns dias.">
        {(lista) => (
          <>
            <Filtro rotulo="Filtrar por espécie" opcoes={{ cao: 'Cães', gato: 'Gatos' }} itens={lista} campo="especie" valor={especie} aoMudar={setEspecie} />
            <div className="grade">
              {lista.filter((a) => !especie || a.especie === especie).map((a) => (
                // O cartão inteiro é um botão: funciona com mouse e com teclado (Tab + Enter).
                <button key={a.id} className="cartao-animal" onClick={() => setParams({ animal: a.id })} data-cy="card-animal">
                  <FotoAnimal animal={a} />
                  <strong>{nomeAnimal(a)}</strong>
                  <span>{SEXOS[a.sexo]} · {idade(a)}</span>
                  {pedidoDe(a) && <span className="etiqueta">Pedido enviado</span>}
                </button>
              ))}
            </div>
          </>
        )}
      </Carregado>
      {aberto && (
        <PainelAnimal animal={aberto} papel={papel} semCadastro={meu.dados?.semCadastro} pedido={pedidoDe(aberto)}
          aoFechar={fechar} aoAdotar={querAdotar} enviando={enviando} erro={erro} />
      )}
    </section>
  )
}
