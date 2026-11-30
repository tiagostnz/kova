-- name: CreateAccount :one
INSERT INTO accounts (household_id, name, kind, is_savings, icon, goal_cents)
VALUES (@household_id, @name, @kind, @is_savings, sqlc.narg(icon), sqlc.narg(goal_cents))
RETURNING *;

-- Saldo de cada conta ativa, contando só lançamentos até @as_of (hoje).
-- Lançamento com data futura (ex.: parcela) é previsto e fica de fora.
-- name: ListAccountsWithBalance :many
SELECT
    a.id,
    a.name,
    a.kind,
    a.is_savings,
    a.icon,
    a.goal_cents,
    a.system_key,
    coalesce(sum(p.amount_cents) FILTER (WHERE t.occurred_on <= @as_of::date), 0)::bigint AS balance_cents
FROM accounts a
LEFT JOIN postings p ON p.account_id = a.id
LEFT JOIN transactions t ON t.id = p.transaction_id
WHERE a.household_id = @household_id
  AND a.archived_at IS NULL
GROUP BY a.id
ORDER BY a.kind, a.name;

-- Usado pra validar um lançamento: as contas existem, são dessa casa e de que tipo são.
-- name: GetActiveAccounts :many
SELECT id, kind, is_savings
FROM accounts
WHERE household_id = @household_id
  AND id = ANY(@ids::uuid[])
  AND archived_at IS NULL;
