-- Cria um banco separado para os testes de integração.
-- Os testes apagam e recriam tudo nele, sem tocar nos dados da demonstração.
-- (O Postgres roda os .sql desta pasta em ordem alfabética: este vem antes do init.sql.)
CREATE DATABASE adocao_teste;
