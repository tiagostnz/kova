-- Importação de extrato (CSV do Nubank, por enquanto).

-- +goose Up

-- Descrição "achatada" ("ifood restaurante sabor"), pra sugerir a categoria que a
-- pessoa já usou da última vez que esse estabelecimento apareceu.
ALTER TABLE transactions ADD COLUMN match_key text;
CREATE INDEX transactions_match_key_idx ON transactions (household_id, match_key)
    WHERE match_key IS NOT NULL;

-- Qual leitor foi usado no lote (o formato do arquivo já está em "format").
ALTER TABLE import_batches
    ADD COLUMN layout text NOT NULL DEFAULT 'nubank_conta'
        CONSTRAINT import_batches_layout_check CHECK (layout IN ('nubank_conta', 'nubank_cartao'));
ALTER TABLE import_batches ALTER COLUMN layout DROP DEFAULT;

-- Contas que o próprio sistema cria, achadas pela chave e não pelo nome (a pessoa
-- pode renomear "A classificar" sem quebrar nada). Uma de cada por casa.
ALTER TABLE accounts
    ADD COLUMN system_key text
        CONSTRAINT accounts_system_key_check CHECK (system_key IN ('unclassified_expense', 'unclassified_income'));
CREATE UNIQUE INDEX accounts_system_key_unique ON accounts (household_id, system_key)
    WHERE system_key IS NOT NULL;

-- +goose Down
DROP INDEX accounts_system_key_unique;
ALTER TABLE accounts DROP COLUMN system_key;
ALTER TABLE import_batches DROP COLUMN layout;
DROP INDEX transactions_match_key_idx;
ALTER TABLE transactions DROP COLUMN match_key;
