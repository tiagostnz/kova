-- O mesmo dinheiro visto de dois extratos.
--
-- Pagar a fatura aparece no extrato da conta ("Pagamento de fatura", −R$ 1.014,10)
-- e na fatura do cartão ("Pagamento recebido", +R$ 1.014,10). É UM lançamento só:
-- sai da conta e quita o cartão. Quando o segundo extrato chega, a linha dele não
-- cria lançamento novo: ela é "casada" com o que já existe e a chave dela fica
-- guardada aqui, pra importar de novo continuar não duplicando.
--
-- Um lançamento de transferência tem duas pontas, então tem no máximo dois
-- extratos: o que criou (import_batch_id + idempotency_key) e o espelho (estas colunas).

-- +goose Up
ALTER TABLE transactions
    ADD COLUMN mirror_key      text,
    ADD COLUMN mirror_batch_id uuid,
    -- A mesma linha de extrato não casa com dois lançamentos.
    ADD CONSTRAINT transactions_mirror_unique UNIQUE (household_id, mirror_key),
    -- Apagar o lote solta o vínculo, igual ao import_batch_id.
    ADD CONSTRAINT transactions_mirror_batch_fk FOREIGN KEY (mirror_batch_id, household_id)
        REFERENCES import_batches (id, household_id) ON DELETE SET NULL (mirror_batch_id);

-- +goose Down
ALTER TABLE transactions
    DROP CONSTRAINT transactions_mirror_batch_fk,
    DROP CONSTRAINT transactions_mirror_unique,
    DROP COLUMN mirror_batch_id,
    DROP COLUMN mirror_key;
