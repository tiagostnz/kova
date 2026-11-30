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
    b.account_id  AS statement_account_id -- conta do extrato, se veio de importação
FROM transactions t
JOIN postings p ON p.transaction_id = t.id
JOIN accounts a ON a.id = p.account_id
LEFT JOIN import_batches b ON b.id = t.import_batch_id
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
    b.account_id  AS statement_account_id
FROM recent r
JOIN transactions t ON t.id = r.id
JOIN postings p ON p.transaction_id = t.id
JOIN accounts a ON a.id = p.account_id
LEFT JOIN import_batches b ON b.id = t.import_batch_id
ORDER BY t.occurred_on DESC, t.id DESC, p.amount_cents DESC;
