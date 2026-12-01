-- name: CreateInstallmentPlan :one
INSERT INTO installment_plans (
    household_id, description, total_cents, installments, first_due_on,
    expense_account_id, card_account_id, idempotency_key
) VALUES (
    @household_id, @description, @total_cents, @installments, @first_due_on,
    @expense_account_id, @card_account_id, sqlc.narg(idempotency_key)
)
RETURNING id;

-- Uma parcela é um lançamento normal (manual) que aponta pro plano.
-- name: CreateInstallment :one
INSERT INTO transactions (
    household_id, occurred_on, description, source, installment_plan_id, installment_number, match_key
) VALUES (
    @household_id, @occurred_on, @description, 'manual', @installment_plan_id, @installment_number, sqlc.narg(match_key)
)
RETURNING id;

-- Trava o plano pra desfazer e diz se pode: matched = alguma parcela já apareceu
-- numa fatura importada (aí a compra é de verdade e não se desfaz pelo Kova).
-- name: LockInstallmentPlan :one
SELECT
    ip.canceled_at,
    EXISTS (
        SELECT 1 FROM transactions t
        WHERE t.installment_plan_id = ip.id AND t.mirror_key IS NOT NULL
    )::bool AS matched
FROM installment_plans ip
WHERE ip.id = @id
  AND ip.household_id = @household_id
FOR UPDATE;

-- As parcelas que já caíram (até hoje) e ainda não foram desfeitas: ganham estorno.
-- name: ListPastInstallments :many
SELECT t.id, t.occurred_on, t.description
FROM transactions t
WHERE t.installment_plan_id = @installment_plan_id
  AND t.household_id = @household_id
  AND t.occurred_on <= @as_of::date
  AND NOT EXISTS (SELECT 1 FROM transactions rv WHERE rv.reverses_id = t.id)
ORDER BY t.installment_number;

-- As parcelas previstas (depois de hoje) ainda não aconteceram: são apagadas.
-- As linhas (postings) vão junto pelo ON DELETE CASCADE.
-- name: DeletePlannedInstallments :execrows
DELETE FROM transactions
WHERE installment_plan_id = @installment_plan_id
  AND household_id = @household_id
  AND occurred_on > @as_of::date;

-- name: CancelInstallmentPlan :exec
UPDATE installment_plans
SET canceled_at = now()
WHERE id = @id
  AND household_id = @household_id;

-- Parcelas previstas (depois de hoje), pro herói descontar as que vencem antes do
-- próximo pagamento e mostrar o resto como comprometido. amount_cents é positivo.
-- name: ListUpcomingInstallments :many
SELECT
    t.id                 AS transaction_id,
    t.occurred_on,
    t.description,
    t.installment_number::int AS installment_number,
    ip.installments::int      AS installment_count,
    ip.card_account_id,
    (-p.amount_cents)::bigint AS amount_cents
FROM transactions t
JOIN installment_plans ip ON ip.id = t.installment_plan_id
JOIN postings p ON p.transaction_id = t.id AND p.account_id = ip.card_account_id
WHERE t.household_id = @household_id
  AND t.occurred_on > @as_of::date
  AND ip.canceled_at IS NULL
ORDER BY t.occurred_on, t.id;

-- Parcelas lançadas à mão neste cartão que ainda não apareceram em fatura: podem
-- ser a linha "Parcela n/N" de uma fatura que está sendo importada.
-- name: InstallmentCandidates :many
SELECT
    t.id                 AS transaction_id,
    t.occurred_on,
    ip.first_due_on,
    ip.description,
    t.installment_number::int AS installment_number,
    ip.installments::int      AS installment_count,
    (-p.amount_cents)::bigint AS amount_cents
FROM transactions t
JOIN installment_plans ip ON ip.id = t.installment_plan_id
JOIN postings p ON p.transaction_id = t.id AND p.account_id = ip.card_account_id
WHERE t.household_id = @household_id
  AND ip.card_account_id = @card_account_id
  AND ip.canceled_at IS NULL
  AND t.mirror_key IS NULL
  AND NOT EXISTS (SELECT 1 FROM transactions rv WHERE rv.reverses_id = t.id)
ORDER BY t.occurred_on, t.id;

-- A fatura é quem manda no valor: se a parcela casada difere por arredondamento,
-- as duas linhas passam a ter o valor da fatura (continua fechando em zero).
-- name: SetInstallmentAmount :execrows
UPDATE postings
SET amount_cents = CASE WHEN amount_cents > 0 THEN @amount_cents::bigint ELSE -@amount_cents::bigint END
WHERE transaction_id = @transaction_id
  AND household_id = @household_id;
