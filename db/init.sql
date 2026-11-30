-- Esquema do banco do sistema de adoção.
-- O Postgres roda este arquivo sozinho na PRIMEIRA subida (volume vazio).
-- Mudou este arquivo? Recrie o banco com: docker compose down -v

-- ---------- Tipos enumerados (listas fixas) ----------
CREATE TYPE papel_usuario    AS ENUM ('admin', 'funcionario', 'adotante');
CREATE TYPE especie_animal   AS ENUM ('cao', 'gato');
CREATE TYPE sexo_animal      AS ENUM ('macho', 'femea', 'desconhecido');
CREATE TYPE estado_castracao AS ENUM ('sim', 'nao', 'desconhecido');
CREATE TYPE status_animal    AS ENUM ('disponivel', 'em_tratamento', 'reservado', 'adotado', 'fora_do_abrigo');
CREATE TYPE origem_entrada   AS ENUM ('rua_recolhimento', 'programa_comunitario', 'entrega_tutor', 'devolucao', 'outras');
CREATE TYPE condicao_saude   AS ENUM ('saudavel', 'ferido', 'doente', 'gestante', 'outro');
CREATE TYPE tipo_desfecho    AS ENUM ('adocao', 'devolucao_ao_tutor', 'transferencia', 'obito');
CREATE TYPE tipo_moradia     AS ENUM ('casa', 'apartamento');
CREATE TYPE status_triagem   AS ENUM ('pendente', 'aprovado', 'reprovado');
CREATE TYPE status_pedido    AS ENUM ('em_analise', 'aprovado', 'recusado');
CREATE TYPE motivo_devolucao AS ENUM ('comportamento', 'saude', 'incompatibilidade', 'mudanca', 'outro');
CREATE TYPE tipo_procedimento AS ENUM ('vacina', 'castracao', 'tratamento');

-- ---------- Usuários ----------
CREATE TABLE usuario (
    id         SERIAL PRIMARY KEY,
    email      TEXT NOT NULL UNIQUE,
    senha_hash TEXT NOT NULL,
    papel      papel_usuario NOT NULL,
    ativo      BOOLEAN NOT NULL DEFAULT TRUE,
    criado_em  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ---------- Animal (dados permanentes) ----------
CREATE TABLE animal (
    id                  SERIAL PRIMARY KEY,
    nome                TEXT NOT NULL DEFAULT '',
    especie             especie_animal NOT NULL,
    filhote             BOOLEAN NOT NULL DEFAULT FALSE,
    sexo                sexo_animal NOT NULL DEFAULT 'desconhecido',
    castracao           estado_castracao NOT NULL DEFAULT 'desconhecido',
    raca_principal      TEXT NOT NULL DEFAULT '',
    cor_principal       TEXT NOT NULL DEFAULT '',
    cor_secundaria      TEXT NOT NULL DEFAULT '',
    data_nascimento     DATE,
    nascimento_estimado BOOLEAN NOT NULL,
    foto_url            TEXT NOT NULL DEFAULT '',
    status              status_animal NOT NULL DEFAULT 'disponivel'
);

-- ---------- Adotante ----------
CREATE TABLE adotante (
    id              SERIAL PRIMARY KEY,
    usuario_id      INTEGER NOT NULL UNIQUE REFERENCES usuario(id),
    nome            TEXT NOT NULL,
    cpf             TEXT NOT NULL UNIQUE,
    telefone        TEXT NOT NULL DEFAULT '',
    cidade          TEXT NOT NULL DEFAULT '',
    tipo_moradia    tipo_moradia NOT NULL,
    tem_outros_pets BOOLEAN NOT NULL DEFAULT FALSE,
    status_triagem  status_triagem NOT NULL DEFAULT 'pendente'
);

-- ---------- Pedido, adoção e devolução ----------
CREATE TABLE pedido_adocao (
    id            SERIAL PRIMARY KEY,
    adotante_id   INTEGER NOT NULL REFERENCES adotante(id),
    animal_id     INTEGER NOT NULL REFERENCES animal(id),
    status        status_pedido NOT NULL DEFAULT 'em_analise',
    criado_em     TIMESTAMPTZ NOT NULL DEFAULT now(),
    motivo_recusa TEXT NOT NULL DEFAULT ''
);
-- RN07: o animal pode ter vários pedidos em análise, mas cada adotante só um por animal
CREATE UNIQUE INDEX um_pedido_em_analise_por_adotante_e_animal
    ON pedido_adocao (adotante_id, animal_id) WHERE status = 'em_analise';

-- ---------- Entrada (cada chegada ao abrigo) ----------
CREATE TABLE entrada (
    id             SERIAL PRIMARY KEY,
    animal_id      INTEGER NOT NULL REFERENCES animal(id),
    data_hora      TIMESTAMPTZ NOT NULL,
    origem         origem_entrada NOT NULL,
    condicao_saude condicao_saude NOT NULL,           -- RN01: obrigatória
    logradouro     TEXT NOT NULL DEFAULT '',
    numero         TEXT NOT NULL DEFAULT '',
    bairro         TEXT NOT NULL DEFAULT '',
    cidade         TEXT NOT NULL DEFAULT '',
    uf             CHAR(2) NOT NULL DEFAULT '',
    cep            CHAR(8) CHECK (cep IS NULL OR cep ~ '^[0-9]{8}$'), -- RN03
    devolucao_id   INTEGER                             -- FK adicionada abaixo
);

CREATE TABLE adocao (
    id          SERIAL PRIMARY KEY,
    pedido_id   INTEGER NOT NULL UNIQUE REFERENCES pedido_adocao(id),
    animal_id   INTEGER NOT NULL REFERENCES animal(id),
    adotante_id INTEGER NOT NULL REFERENCES adotante(id),
    entrada_id  INTEGER NOT NULL UNIQUE REFERENCES entrada(id),
    data        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE devolucao (
    id          SERIAL PRIMARY KEY,
    adocao_id   INTEGER NOT NULL UNIQUE REFERENCES adocao(id),
    adotante_id INTEGER NOT NULL REFERENCES adotante(id),
    data        TIMESTAMPTZ NOT NULL DEFAULT now(),
    motivo      motivo_devolucao NOT NULL,
    detalhe     TEXT NOT NULL DEFAULT ''
);

ALTER TABLE entrada
    ADD CONSTRAINT entrada_devolucao_fk FOREIGN KEY (devolucao_id) REFERENCES devolucao(id);

-- ---------- Desfecho de uma entrada ----------
CREATE TABLE desfecho (
    id         SERIAL PRIMARY KEY,
    entrada_id INTEGER NOT NULL UNIQUE REFERENCES entrada(id), -- uma entrada, no máximo um desfecho
    tipo       tipo_desfecho NOT NULL,
    data       TIMESTAMPTZ NOT NULL
);

-- ---------- Saúde e procedimentos ----------
CREATE TABLE procedimento (
    id        SERIAL PRIMARY KEY,
    animal_id INTEGER NOT NULL REFERENCES animal(id),
    tipo      tipo_procedimento NOT NULL,
    descricao TEXT NOT NULL DEFAULT '',
    data      DATE NOT NULL
);
