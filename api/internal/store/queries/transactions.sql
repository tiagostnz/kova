-- name: CreateTransaction :one
INSERT INTO transactions (household_id, occurred_on, description, source, idempotency_key)
VALUES (@household_id, @occurred_on, @description, @source, sqlc.narg(idempotency_key))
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
    a.is_savings  AS account_is_savings
FROM transactions t
JOIN postings p ON p.transaction_id = t.id
JOIN accounts a ON a.id = p.account_id
WHERE t.household_id = @household_id
  AND t.occurred_on >= @from_date
  AND t.occurred_on < @to_date
ORDER BY t.occurred_on DESC, t.id DESC, p.amount_cents DESC;
