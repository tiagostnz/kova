-- Desfazer um lançamento feito à mão.
--
-- Lançamento manual não se edita nem se apaga (ledger imutável). Errou? O Kova grava
-- o lançamento inverso (estorno): mesmas contas, valores com o sinal trocado. Os dois
-- ficam no histórico e se anulam no saldo. reverses_id liga o estorno ao original.

-- +goose Up
ALTER TABLE transactions
    ADD COLUMN reverses_id uuid,
    -- Cada lançamento só se desfaz uma vez.
    ADD CONSTRAINT transactions_reverses_unique UNIQUE (reverses_id),
    -- Estorno e original são da mesma casa; apagar a casa apaga os dois.
    ADD CONSTRAINT transactions_reverses_fk FOREIGN KEY (reverses_id, household_id)
        REFERENCES transactions (id, household_id) ON DELETE CASCADE,
    ADD CONSTRAINT transactions_reverses_not_self CHECK (reverses_id <> id);

-- +goose Down
ALTER TABLE transactions
    DROP CONSTRAINT transactions_reverses_not_self,
    DROP CONSTRAINT transactions_reverses_fk,
    DROP CONSTRAINT transactions_reverses_unique,
    DROP COLUMN reverses_id;
