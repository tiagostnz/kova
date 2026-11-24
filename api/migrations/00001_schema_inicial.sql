-- Schema inicial do ledger. Explicação completa em docs/modelo-de-dados.md.
--
-- Convenções:
--   * IDs em UUID v7 (ordenados por tempo).
--   * Dinheiro em centavos, bigint. Positivo = débito, negativo = crédito.
--   * Toda tabela de dados tem household_id; chaves estrangeiras compostas
--     (id, household_id) impedem que algo de uma casa aponte pra outra.
--   * Listas fechadas usam text + CHECK em vez de ENUM: é mais fácil de evoluir.
--   * Chaves que apontam pra accounts são DEFERRABLE INITIALLY DEFERRED: conferidas
--     no COMMIT. Sem isso, apagar uma casa falha, porque o Postgres pode apagar as
--     contas antes de apagar os lançamentos que apontam pra elas. Apagar uma conta
--     com histórico continua proibido; só o momento da conferência muda.

-- +goose Up

CREATE TABLE users (
    id           uuid PRIMARY KEY DEFAULT uuidv7(),
    auth_subject text UNIQUE,              -- id no provedor de login; NULL para visitante
    name         text NOT NULL CHECK (btrim(name) <> ''),
    email        text,
    created_at   timestamptz NOT NULL DEFAULT now()
);

-- Recursos liberados por conta (ex.: só o dono usa o agente e a Pluggy de verdade).
CREATE TABLE user_features (
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    feature    text NOT NULL CHECK (feature IN ('agent', 'pluggy_live')),
    granted_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, feature)
);

CREATE TABLE households (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    name       text NOT NULL CHECK (btrim(name) <> ''),
    pay_day    smallint CHECK (pay_day BETWEEN 1 AND 31),
    is_demo    boolean NOT NULL DEFAULT false,
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    -- Casa de visitante sempre expira; casa real nunca.
    CONSTRAINT households_demo_expires CHECK (is_demo = (expires_at IS NOT NULL))
);

-- Usado pelo job que limpa as casas de visitante vencidas.
CREATE INDEX households_expires_at_idx ON households (expires_at) WHERE is_demo;

CREATE TABLE household_members (
    household_id uuid NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role         text NOT NULL CHECK (role IN ('admin', 'editor', 'viewer')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (household_id, user_id)
);

CREATE INDEX household_members_user_idx ON household_members (user_id);

CREATE TABLE accounts (
    id           uuid PRIMARY KEY DEFAULT uuidv7(),
    household_id uuid NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    name         text NOT NULL CHECK (btrim(name) <> ''),
    kind         text NOT NULL CHECK (kind IN ('asset', 'liability', 'income', 'expense', 'equity')),
    is_savings   boolean NOT NULL DEFAULT false,  -- true = caixinha
    emoji        text,
    goal_cents   bigint CHECK (goal_cents > 0),
    archived_at  timestamptz,                     -- conta com histórico é arquivada, nunca apagada
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, household_id),
    CONSTRAINT accounts_savings_is_asset CHECK (NOT is_savings OR kind = 'asset'),
    CONSTRAINT accounts_goal_only_savings CHECK (goal_cents IS NULL OR is_savings)
);

-- Não deixa ter duas "Comida" ativas na mesma casa.
CREATE UNIQUE INDEX accounts_name_unique
    ON accounts (household_id, kind, lower(name))
    WHERE archived_at IS NULL;

CREATE TABLE installment_plans (
    id                 uuid PRIMARY KEY DEFAULT uuidv7(),
    household_id       uuid NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    description        text NOT NULL,
    total_cents        bigint NOT NULL CHECK (total_cents > 0),
    installments       smallint NOT NULL CHECK (installments BETWEEN 2 AND 120),
    first_due_on       date NOT NULL,
    expense_account_id uuid NOT NULL,
    card_account_id    uuid NOT NULL,
    created_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, household_id),
    FOREIGN KEY (expense_account_id, household_id) REFERENCES accounts (id, household_id)
        DEFERRABLE INITIALLY DEFERRED,
    FOREIGN KEY (card_account_id, household_id) REFERENCES accounts (id, household_id)
        DEFERRABLE INITIALLY DEFERRED
);

CREATE TABLE import_batches (
    id           uuid PRIMARY KEY DEFAULT uuidv7(),
    household_id uuid NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    account_id   uuid NOT NULL,
    format       text NOT NULL CHECK (format IN ('csv', 'ofx')),
    row_count    integer NOT NULL DEFAULT 0 CHECK (row_count >= 0),
    created_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, household_id),
    FOREIGN KEY (account_id, household_id) REFERENCES accounts (id, household_id)
        DEFERRABLE INITIALLY DEFERRED
);

CREATE TABLE transactions (
    id                  uuid PRIMARY KEY DEFAULT uuidv7(),
    household_id        uuid NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    occurred_on         date NOT NULL,              -- data futura = previsto (ex.: parcela)
    description         text NOT NULL DEFAULT '',
    source              text NOT NULL CHECK (source IN ('manual', 'import', 'pluggy', 'demo')),
    idempotency_key     text,
    import_batch_id     uuid,
    installment_plan_id uuid,
    installment_number  smallint CHECK (installment_number >= 1),
    created_by          uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, household_id),
    -- Importar o mesmo extrato de novo não duplica nada.
    CONSTRAINT transactions_idempotency UNIQUE (household_id, idempotency_key),
    -- Apagar o lote de importação mantém os lançamentos, só solta o vínculo.
    FOREIGN KEY (import_batch_id, household_id)
        REFERENCES import_batches (id, household_id) ON DELETE SET NULL (import_batch_id),
    -- Apagar o plano de parcelas apaga as parcelas dele.
    FOREIGN KEY (installment_plan_id, household_id)
        REFERENCES installment_plans (id, household_id) ON DELETE CASCADE,
    CONSTRAINT transactions_installment_pair
        CHECK ((installment_plan_id IS NULL) = (installment_number IS NULL)),
    CONSTRAINT transactions_installment_unique UNIQUE (installment_plan_id, installment_number)
);

CREATE INDEX transactions_household_date_idx ON transactions (household_id, occurred_on);

-- Cada linha de um lançamento: quanto entrou ou saiu de uma conta.
CREATE TABLE postings (
    id             uuid PRIMARY KEY DEFAULT uuidv7(),
    transaction_id uuid NOT NULL,
    household_id   uuid NOT NULL,
    account_id     uuid NOT NULL,
    amount_cents   bigint NOT NULL CHECK (amount_cents <> 0),
    FOREIGN KEY (transaction_id, household_id)
        REFERENCES transactions (id, household_id) ON DELETE CASCADE,
    FOREIGN KEY (account_id, household_id)
        REFERENCES accounts (id, household_id) DEFERRABLE INITIALLY DEFERRED
);

CREATE INDEX postings_transaction_idx ON postings (transaction_id);
CREATE INDEX postings_account_idx ON postings (account_id);

-- ---------------------------------------------------------------------------
-- Partidas dobradas: todo lançamento tem 2+ linhas e soma exatamente zero.
--
-- Um CHECK só enxerga uma linha, então a regra vira um "constraint trigger"
-- DEFERRABLE INITIALLY DEFERRED: ele roda no COMMIT, depois que todas as
-- linhas do lançamento já foram inseridas. Se não fechar, o COMMIT falha
-- e nada é gravado.
-- A mensagem de erro leva só o id, nunca a descrição (nada pessoal nos logs).
-- ---------------------------------------------------------------------------

-- +goose StatementBegin
CREATE FUNCTION assert_transaction_balanced(tx uuid) RETURNS void
LANGUAGE plpgsql AS $$
DECLARE
    line_count integer;
    total      bigint;
BEGIN
    -- O lançamento inteiro foi apagado: não há o que conferir.
    IF NOT EXISTS (SELECT 1 FROM transactions WHERE id = tx) THEN
        RETURN;
    END IF;

    SELECT count(*), coalesce(sum(amount_cents), 0)
      INTO line_count, total
      FROM postings
     WHERE transaction_id = tx;

    IF line_count < 2 THEN
        RAISE EXCEPTION 'lançamento % precisa de pelo menos 2 linhas (tem %)', tx, line_count
            USING ERRCODE = 'check_violation';
    END IF;

    IF total <> 0 THEN
        RAISE EXCEPTION 'lançamento % não fecha: soma = % centavos', tx, total
            USING ERRCODE = 'check_violation';
    END IF;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION postings_balance_trigger() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP IN ('UPDATE', 'DELETE') THEN
        PERFORM assert_transaction_balanced(OLD.transaction_id);
    END IF;
    IF TG_OP IN ('INSERT', 'UPDATE') THEN
        PERFORM assert_transaction_balanced(NEW.transaction_id);
    END IF;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION transactions_balance_trigger() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    -- Pega o lançamento criado sem nenhuma linha.
    PERFORM assert_transaction_balanced(NEW.id);
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

CREATE CONSTRAINT TRIGGER postings_must_balance
    AFTER INSERT OR UPDATE OR DELETE ON postings
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION postings_balance_trigger();

CREATE CONSTRAINT TRIGGER transactions_must_have_postings
    AFTER INSERT ON transactions
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION transactions_balance_trigger();

-- +goose Down

DROP TABLE IF EXISTS postings;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS import_batches;
DROP TABLE IF EXISTS installment_plans;
DROP TABLE IF EXISTS accounts;
DROP TABLE IF EXISTS household_members;
DROP TABLE IF EXISTS households;
DROP TABLE IF EXISTS user_features;
DROP TABLE IF EXISTS users;
DROP FUNCTION IF EXISTS transactions_balance_trigger();
DROP FUNCTION IF EXISTS postings_balance_trigger();
DROP FUNCTION IF EXISTS assert_transaction_balanced(uuid);
