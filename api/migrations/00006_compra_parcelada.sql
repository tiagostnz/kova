-- Compra parcelada no cartão.
--
-- A tabela installment_plans já existe desde o schema inicial: um plano gera um
-- lançamento por parcela, com data futura ("previsto"). Aqui entra o que faltava
-- pra lançar e desfazer pela API:
--   - idempotency_key: clique duplo em "Salvar" não cria duas compras;
--   - canceled_at: a compra foi desfeita (as parcelas que já caíram ganham estorno
--     e as previstas são apagadas, porque ainda não aconteceram).

-- +goose Up
ALTER TABLE installment_plans
    ADD COLUMN idempotency_key text,
    ADD COLUMN canceled_at timestamptz,
    ADD CONSTRAINT installment_plans_idempotency UNIQUE (household_id, idempotency_key);

-- +goose Down
ALTER TABLE installment_plans
    DROP CONSTRAINT installment_plans_idempotency,
    DROP COLUMN canceled_at,
    DROP COLUMN idempotency_key;
