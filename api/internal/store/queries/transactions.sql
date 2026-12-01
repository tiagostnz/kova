-- name: CreateTransaction :one
INSERT INTO transactions (household_id, occurred_on, description, source, idempotency_key, match_key)
VALUES (@household_id, @occurred_on, @description, @source, sqlc.narg(idempotency_key), sqlc.narg(match_key))
RETURNING *;

-- name: CreatePosting :exec
INSERT INTO postings (transaction_id, household_id, account_id, amount_cents)
VALUES (@transaction_id, @household_id, @account_id, @amount_cents);

-- Lançamentos de um período, já com as linhas e o tipo de cada conta,
-- pra API conseguir traduzir de volta pra "entrou / saiu / transferi".
-- name: ListPostingsInPeriod :many
SELECT
    t.id          AS transaction_id,
    t.occurred_on,
    t.description,
    t.source,
    p.account_id,
    p.amount_cents,
    a.kind        AS account_kind,
    a.is_savings  AS account_is_savings,
    b.account_id  AS statement_account_id, -- conta do extrato, se veio de importação
    mb.account_id AS mirror_account_id,    -- o outro extrato onde o mesmo dinheiro apareceu
    t.reverses_id,                         -- este é o estorno de qual lançamento
    EXISTS (SELECT 1 FROM transactions rv WHERE rv.reverses_id = t.id)::bool AS reversed,
    t.installment_plan_id,                 -- parcela de compra parcelada: qual compra
    t.installment_number,                  -- e qual parcela
    ip.installments AS installment_count   -- de quantas
FROM transactions t
JOIN postings p ON p.transaction_id = t.id
JOIN accounts a ON a.id = p.account_id
LEFT JOIN import_batches b ON b.id = t.import_batch_id
LEFT JOIN import_batches mb ON mb.id = t.mirror_batch_id
LEFT JOIN installment_plans ip ON ip.id = t.installment_plan_id
WHERE t.household_id = @household_id
  AND t.occurred_on >= @from_date
  AND t.occurred_on < @to_date
ORDER BY t.occurred_on DESC, t.id DESC, p.amount_cents DESC;

-- Os últimos @lim lançamentos até @as_of (hoje), já com as linhas. O LIMIT vale
-- pra lançamentos (no CTE), não pra linhas: um lançamento nunca sai pela metade.
-- Lançamento com data futura (parcela prevista) fica de fora, igual ao saldo.
-- name: ListRecentPostings :many
WITH recent AS (
    SELECT tr.id
    FROM transactions tr
    WHERE tr.household_id = @household_id
      AND tr.occurred_on <= @as_of::date
    ORDER BY tr.occurred_on DESC, tr.id DESC
    LIMIT @lim::int
)
SELECT
    t.id          AS transaction_id,
    t.occurred_on,
    t.description,
    t.source,
    p.account_id,
    p.amount_cents,
    a.kind        AS account_kind,
    a.is_savings  AS account_is_savings,
    b.account_id  AS statement_account_id,
    mb.account_id AS mirror_account_id,
    t.reverses_id,
    EXISTS (SELECT 1 FROM transactions rv WHERE rv.reverses_id = t.id)::bool AS reversed,
    t.installment_plan_id,
    t.installment_number,
    ip.installments AS installment_count
FROM recent r
JOIN transactions t ON t.id = r.id
JOIN postings p ON p.transaction_id = t.id
JOIN accounts a ON a.id = p.account_id
LEFT JOIN import_batches b ON b.id = t.import_batch_id
LEFT JOIN import_batches mb ON mb.id = t.mirror_batch_id
LEFT JOIN installment_plans ip ON ip.id = t.installment_plan_id
ORDER BY t.occurred_on DESC, t.id DESC, p.amount_cents DESC;

-- Trava o lançamento pra trocar a categoria e diz se ele veio de importação
-- (statement_account_id = conta do extrato; null = lançado à mão).
-- name: LockTransactionForRecategorize :one
SELECT t.source, b.account_id AS statement_account_id, (t.mirror_key IS NOT NULL)::bool AS mirrored
FROM transactions t
LEFT JOIN import_batches b ON b.id = t.import_batch_id
WHERE t.id = @id
  AND t.household_id = @household_id
FOR UPDATE OF t;

-- Troca o outro lado do lançamento (a categoria): a linha que NÃO é da conta do
-- extrato. O valor não muda, então o lançamento continua fechando em zero.
-- name: SetCounterpartAccount :execrows
UPDATE postings
SET account_id = @new_account_id
WHERE transaction_id = @transaction_id
  AND household_id = @household_id
  AND account_id <> @statement_account_id;

-- Trava o lançamento pra desfazer e diz se pode: só manual, que não é estorno,
-- que ainda não foi desfeito e que não é parcela (parcela se desfaz com a compra toda).
-- name: LockTransactionForReversal :one
SELECT
    t.source,
    t.occurred_on,
    t.description,
    t.reverses_id,
    t.installment_plan_id,
    EXISTS (SELECT 1 FROM transactions rv WHERE rv.reverses_id = t.id)::bool AS reversed
FROM transactions t
WHERE t.id = @id
  AND t.household_id = @household_id
FOR UPDATE OF t;

-- name: ListPostingsOfTransaction :many
SELECT account_id, amount_cents
FROM postings
WHERE transaction_id = @transaction_id
  AND household_id = @household_id;

-- O estorno: mesma data e descrição do original (o mês dele volta a bater), sem
-- match_key (não ensina sugestão de categoria).
-- name: CreateReversal :one
INSERT INTO transactions (household_id, occurred_on, description, source, reverses_id)
VALUES (@household_id, @occurred_on, @description, 'manual', @reverses_id)
RETURNING id;
