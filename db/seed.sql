-- Dados de DEMONSTRAÇÃO. Roda depois do init.sql (ordem alfabética), só na primeira subida.
-- Senhas de teste (públicas, só para a aula):
--   funcionario@abrigo.local  / func-demo-123
--   maria@demo.local, joao@demo.local, carla@demo.local / adotante-demo-123
--   professor@demo.local      / 12345678 (adotante com triagem aprovada, para a avaliação)
-- O admin NÃO está aqui: a API cria a partir de ADMIN_EMAIL/ADMIN_PASSWORD (decisão D11).
--
-- As datas são relativas a "agora" (now() - interval), para os indicadores sempre
-- mostrarem um histórico recente, em qualquer dia em que o sistema for instalado.

-- ---------- Contas (hash bcrypt das senhas acima) ----------
INSERT INTO usuario (id, email, senha_hash, papel) VALUES
  (1, 'funcionario@abrigo.local', '$2a$12$pRtYuzab/P6dDq5Swxr10OWKiwnraUdF9NtdGgjztMw4PuV6Fv3Uq', 'funcionario'),
  (2, 'maria@demo.local',         '$2a$12$Y9KmzUbn1ONnlwBq5f9VGOThw3hroqLsZ2oRaluTZRnArS8R451Za', 'adotante'),
  (3, 'joao@demo.local',          '$2a$12$Y9KmzUbn1ONnlwBq5f9VGOThw3hroqLsZ2oRaluTZRnArS8R451Za', 'adotante'),
  (4, 'carla@demo.local',         '$2a$12$Y9KmzUbn1ONnlwBq5f9VGOThw3hroqLsZ2oRaluTZRnArS8R451Za', 'adotante'),
  (5, 'professor@demo.local',     '$2a$12$.J5hITnhRvpQxpSQvhEn9.M1flbMYvab9MwD1tIYl8dAXnPOCouVq', 'adotante');

-- Maria: aprovada. João: pendente e mora em apartamento. Carla: aprovada, já devolveu um animal.
-- Professor: aprovado e sem histórico, pronto para pedir uma adoção pelo catálogo.
INSERT INTO adotante (id, usuario_id, nome, cpf, telefone, cidade, tipo_moradia, tem_outros_pets, status_triagem) VALUES
  (1, 2, 'Maria Oliveira', '12345678909', '84991110001', 'Natal',     'casa',        TRUE,  'aprovado'),
  (2, 3, 'João Pereira',   '98765432100', '84992220002', 'Parnamirim', 'apartamento', FALSE, 'pendente'),
  (3, 4, 'Carla Santos',   '45678912364', '84993330003', 'Natal',     'casa',        TRUE,  'aprovado'),
  (4, 5, 'Professor',      '11144477735', '84994440004', 'Natal',     'casa',        FALSE, 'aprovado');

-- ---------- Animais ----------
INSERT INTO animal (id, nome, especie, filhote, sexo, castracao, raca_principal, cor_principal, data_nascimento, nascimento_estimado, status) VALUES
  (1,  'Thor',    'cao',  FALSE, 'macho', 'sim',          'SRD',           'caramelo', current_date - interval '4 years',  TRUE,  'disponivel'),
  (2,  'Luna',    'gato', FALSE, 'femea', 'sim',          'SRD',           'preta',    current_date - interval '2 years',  TRUE,  'disponivel'),
  (3,  'Pipoca',  'cao',  TRUE,  'femea', 'nao',          'SRD',           'branca',   current_date - interval '4 months', TRUE,  'disponivel'),
  (4,  'Mel',     'gato', TRUE,  'femea', 'desconhecido', 'SRD',           'laranja',  NULL,                               TRUE,  'disponivel'),
  (5,  'Bob',     'cao',  FALSE, 'macho', 'sim',          'Labrador',      'amarela',  current_date - interval '6 years',  FALSE, 'disponivel'),
  (6,  'Nina',    'gato', FALSE, 'femea', 'sim',          'Siamês',        'creme',    current_date - interval '3 years',  TRUE,  'disponivel'),
  (7,  'Fred',    'cao',  FALSE, 'macho', 'nao',          'SRD',           'preta',    NULL,                               TRUE,  'em_tratamento'),
  (8,  'Amora',   'gato', FALSE, 'femea', 'desconhecido', 'SRD',           'cinza',    current_date - interval '1 year',   TRUE,  'em_tratamento'),
  (9,  'Bento',   'cao',  FALSE, 'macho', 'sim',          'Beagle',        'tricolor', current_date - interval '5 years',  FALSE, 'adotado'),
  (10, 'Frida',   'gato', FALSE, 'femea', 'sim',          'SRD',           'rajada',   current_date - interval '2 years',  TRUE,  'adotado'),
  (11, 'Paçoca',  'cao',  TRUE,  'macho', 'nao',          'SRD',           'caramelo', current_date - interval '5 months', TRUE,  'adotado'),
  (12, 'Simba',   'gato', FALSE, 'macho', 'sim',          'SRD',           'laranja',  current_date - interval '3 years',  TRUE,  'disponivel'),
  (13, 'Lola',    'cao',  FALSE, 'femea', 'sim',          'Poodle',        'branca',   current_date - interval '8 years',  FALSE, 'fora_do_abrigo'),
  (14, 'Toddy',   'cao',  FALSE, 'macho', 'desconhecido', 'SRD',           'marrom',   NULL,                               TRUE,  'disponivel'),
  (15, 'Mingau',  'gato', FALSE, 'macho', 'nao',          'SRD',           'branca',   current_date - interval '1 year',   TRUE,  'disponivel');

-- ---------- Entradas ----------
INSERT INTO entrada (id, animal_id, data_hora, origem, condicao_saude, logradouro, numero, bairro, cidade, uf, cep) VALUES
  (1,  1,  now() - interval '120 days', 'rua_recolhimento',     'saudavel', 'Av. Salgado Filho', '1500', 'Lagoa Nova', 'Natal', 'RN', '59075000'),
  (2,  2,  now() - interval '100 days', 'entrega_tutor',        'saudavel', '', '', '', 'Natal', 'RN', NULL),
  (3,  3,  now() - interval '30 days',  'rua_recolhimento',     'saudavel', 'Rua Mossoró', '45', 'Tirol', 'Natal', 'RN', '59020090'),
  (4,  4,  now() - interval '20 days',  'programa_comunitario', 'saudavel', '', '', 'Alecrim', 'Natal', 'RN', NULL),
  (5,  5,  now() - interval '150 days', 'rua_recolhimento',     'saudavel', 'Av. Prudente de Morais', '3000', 'Lagoa Nova', 'Natal', 'RN', '59064500'),
  (6,  6,  now() - interval '80 days',  'entrega_tutor',        'saudavel', '', '', '', 'Parnamirim', 'RN', NULL),
  (7,  7,  now() - interval '10 days',  'rua_recolhimento',     'ferido',   'Rua Jaguarari', '800', 'Lagoa Nova', 'Natal', 'RN', '59054500'),
  (8,  8,  now() - interval '5 days',   'rua_recolhimento',     'doente',   '', '', 'Rocas', 'Natal', 'RN', NULL),
  (9,  9,  now() - interval '90 days',  'rua_recolhimento',     'saudavel', 'Av. Hermes da Fonseca', '200', 'Petrópolis', 'Natal', 'RN', '59020000'),
  (10, 10, now() - interval '60 days',  'programa_comunitario', 'saudavel', '', '', 'Quintas', 'Natal', 'RN', NULL),
  (11, 11, now() - interval '40 days',  'rua_recolhimento',     'saudavel', 'Rua Apodi', '12', 'Tirol', 'Natal', 'RN', '59020130'),
  (12, 12, now() - interval '50 days',  'entrega_tutor',        'saudavel', '', '', '', 'Natal', 'RN', NULL),
  (13, 13, now() - interval '70 days',  'rua_recolhimento',     'saudavel', '', '', 'Ponta Negra', 'Natal', 'RN', NULL),
  (14, 14, now() - interval '15 days',  'outras',               'saudavel', '', '', '', 'Macaíba', 'RN', NULL),
  (15, 15, now() - interval '7 days',   'rua_recolhimento',     'saudavel', 'Rua Seridó', '90', 'Petrópolis', 'Natal', 'RN', '59020010');

-- ---------- Pedidos ----------
INSERT INTO pedido_adocao (id, adotante_id, animal_id, status, criado_em, motivo_recusa) VALUES
  (1, 3, 5,  'aprovado',   now() - interval '132 days', ''),
  (2, 1, 9,  'aprovado',   now() - interval '72 days',  ''),
  (3, 1, 10, 'aprovado',   now() - interval '47 days',  ''),
  (4, 3, 11, 'aprovado',   now() - interval '27 days',  ''),
  (5, 2, 1,  'recusado',   now() - interval '12 days',  'cão adulto de porte grande e moradia em apartamento'),
  (6, 2, 12, 'em_analise', now() - interval '2 days',   ''),   -- para mostrar na demo: triagem pendente
  (7, 1, 12, 'em_analise', now() - interval '1 day',    '');   -- Maria também quer o Simba: aprovar um recusa o outro

-- ---------- Adoções e seus desfechos ----------
INSERT INTO adocao (id, pedido_id, animal_id, adotante_id, entrada_id, data) VALUES
  (1, 1, 5,  3, 5,  now() - interval '130 days'),
  (2, 2, 9,  1, 9,  now() - interval '70 days'),
  (3, 3, 10, 1, 10, now() - interval '45 days'),
  (4, 4, 11, 3, 11, now() - interval '25 days');

INSERT INTO desfecho (entrada_id, tipo, data) VALUES
  (5,  'adocao',        now() - interval '130 days'),
  (9,  'adocao',        now() - interval '70 days'),
  (10, 'adocao',        now() - interval '45 days'),
  (11, 'adocao',        now() - interval '25 days'),
  (13, 'transferencia', now() - interval '40 days');

-- ---------- Devolução do Bob e a reentrada que ela gerou ----------
INSERT INTO devolucao (id, adocao_id, adotante_id, data, motivo, detalhe) VALUES
  (1, 1, 3, now() - interval '60 days', 'comportamento', 'não se adaptou ao outro cão da casa');

INSERT INTO entrada (id, animal_id, data_hora, origem, condicao_saude, devolucao_id) VALUES
  (16, 5, now() - interval '60 days', 'devolucao', 'saudavel', 1);

-- ---------- Procedimentos de saúde ----------
INSERT INTO procedimento (animal_id, tipo, descricao, data) VALUES
  (1,  'vacina',     'V10',              current_date - 110),
  (1,  'castracao',  '',                 current_date - 100),
  (2,  'vacina',     'V4 felina',        current_date - 95),
  (3,  'vacina',     'V10 (1ª dose)',    current_date - 25),
  (5,  'vacina',     'Antirrábica',      current_date - 55),
  (7,  'tratamento', 'Curativo na pata', current_date - 9),
  (8,  'tratamento', 'Antibiótico',      current_date - 4),
  (12, 'vacina',     'V4 felina',        current_date - 45);

-- ---------- Ajusta os contadores de id ----------
-- Os ids acima foram escritos à mão; sem isto, o próximo INSERT tentaria usar o id 1 de novo.
SELECT setval(pg_get_serial_sequence('usuario', 'id'),       (SELECT max(id) FROM usuario));
SELECT setval(pg_get_serial_sequence('adotante', 'id'),      (SELECT max(id) FROM adotante));
SELECT setval(pg_get_serial_sequence('animal', 'id'),        (SELECT max(id) FROM animal));
SELECT setval(pg_get_serial_sequence('entrada', 'id'),       (SELECT max(id) FROM entrada));
SELECT setval(pg_get_serial_sequence('pedido_adocao', 'id'), (SELECT max(id) FROM pedido_adocao));
SELECT setval(pg_get_serial_sequence('adocao', 'id'),        (SELECT max(id) FROM adocao));
SELECT setval(pg_get_serial_sequence('devolucao', 'id'),     (SELECT max(id) FROM devolucao));
