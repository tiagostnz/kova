-- name: CreateImportBatch :one
INSERT INTO import_batches (household_id, account_id, format, layout)
VALUES (@household_id, @account_id, 'csv', @layout)
RETURNING id;

-- name: SetImportBatchRowCount :exec
UPDATE import_batches SET row_count = @row_count WHERE id = @id;

-- Quais dessas chaves já foram importadas nesta casa (pra marcar na prévia).
-- name: ExistingIdempotencyKeys :many
SELECT idempotency_key::text AS idempotency_key
FROM transactions
WHERE household_id = @household_id
  AND idempotency_key = ANY(@keys::text[]);

-- Pra cada descrição "achatada", a conta do outro lado do lançamento mais recente
-- com essa descrição: é a categoria (ou conta) que a pessoa usou da última vez.
-- Ignora as contas "A classificar" e a própria conta que está sendo importada.
-- name: SuggestCounterparts :many
SELECT DISTINCT ON (t.match_key)
    t.match_key::text AS match_key,
    p.account_id
FROM transactions t
JOIN postings p ON p.transaction_id = t.id
JOIN accounts a ON a.id = p.account_id
WHERE t.household_id = @household_id
  AND t.match_key = ANY(@match_keys::text[])
  AND p.account_id <> @imported_account_id
  AND a.system_key IS NULL
  AND a.archived_at IS NULL
  AND a.kind <> 'equity'
ORDER BY t.match_key, t.occurred_on DESC, t.id DESC;

-- Já importado (mesma chave) não entra de novo e não dá erro: volta sem linha.
-- name: CreateImportedTransaction :one
INSERT INTO transactions (household_id, occurred_on, description, source, idempotency_key, import_batch_id, match_key)
VALUES (@household_id, @occurred_on, @description, 'import', @idempotency_key, @import_batch_id, @match_key)
ON CONFLICT (household_id, idempotency_key) DO NOTHING
RETURNING id;

-- Acha (ou cria na primeira vez) a conta "A classificar" de saída ou de entrada.
-- name: EnsureSystemAccount :one
INSERT INTO accounts (household_id, name, kind, icon, system_key)
VALUES (@household_id, @name, @kind, 'inbox', @system_key)
ON CONFLICT (household_id, system_key) WHERE system_key IS NOT NULL
DO UPDATE SET system_key = EXCLUDED.system_key
RETURNING id;
