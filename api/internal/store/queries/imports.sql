-- name: CreateImportBatch :one
INSERT INTO import_batches (household_id, account_id, format, layout)
VALUES (@household_id, @account_id, 'csv', @layout)
RETURNING id;

-- name: SetImportBatchRowCount :exec
UPDATE import_batches SET row_count = @row_count WHERE id = @id;

-- Quais dessas chaves já estão nesta casa (pra marcar na prévia e pular na
-- confirmação): as que criaram um lançamento e as que foram casadas com um.
-- name: ExistingIdempotencyKeys :many
SELECT ti.idempotency_key::text AS idempotency_key
FROM transactions ti
WHERE ti.household_id = @household_id
  AND ti.idempotency_key = ANY(@keys::text[])
UNION
SELECT tm.mirror_key::text
FROM transactions tm
WHERE tm.household_id = @household_id
  AND tm.mirror_key = ANY(@keys::text[]);

-- Lançamentos de OUTRO extrato que podem ser o mesmo dinheiro de uma linha deste.
-- Duas situações:
--   - a pessoa já disse que foi transferência pra esta conta (o outro lado é @account_id);
--   - o outro lado ainda está "A classificar" (uma conta do sistema).
-- amount_cents é o valor do outro lado: é o que a linha deste extrato tem que ter.
-- Só importados de duas linhas, ainda sem espelho, dentro da janela de datas.
-- name: MirrorCandidates :many
SELECT
    t.id           AS transaction_id,
    t.occurred_on,
    t.description,
    b.account_id   AS statement_account_id,
    sa.kind        AS statement_account_kind,
    op.amount_cents,
    (op.account_id = @account_id)::bool AS already_transfer
FROM transactions t
JOIN import_batches b ON b.id = t.import_batch_id
JOIN accounts sa ON sa.id = b.account_id
JOIN postings sp ON sp.transaction_id = t.id AND sp.account_id = b.account_id
JOIN postings op ON op.transaction_id = t.id AND op.id <> sp.id
JOIN accounts oa ON oa.id = op.account_id
WHERE t.household_id = @household_id
  AND t.mirror_key IS NULL
  AND b.account_id <> @account_id
  AND t.occurred_on BETWEEN @from_date AND @to_date
  AND (op.account_id = @account_id OR oa.system_key IS NOT NULL)
  AND NOT EXISTS (
      SELECT 1 FROM postings x
      WHERE x.transaction_id = t.id AND x.id <> sp.id AND x.id <> op.id
  )
ORDER BY t.occurred_on, t.id;

-- Casa a linha deste extrato com um lançamento que já existe. Só se ele ainda não
-- tem espelho: duas importações ao mesmo tempo não casam a mesma coisa.
-- name: SetMirror :execrows
UPDATE transactions
SET mirror_key = @mirror_key, mirror_batch_id = @mirror_batch_id
WHERE id = @id
  AND household_id = @household_id
  AND mirror_key IS NULL;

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
  -- Lançamento desfeito (ou o estorno dele) foi erro: não ensina sugestão.
  AND t.reverses_id IS NULL
  AND NOT EXISTS (SELECT 1 FROM transactions rv WHERE rv.reverses_id = t.id)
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
