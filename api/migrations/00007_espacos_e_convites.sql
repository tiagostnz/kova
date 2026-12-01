-- Login e espaços.
--
-- Cada pessoa tem dois tipos de espaço (os dois são uma "household" no banco):
--   - personal: o espaço pessoal, de uma pessoa só. Nasce no primeiro login e
--     ninguém mais entra: é o que garante que ninguém da Casa vê o pessoal.
--   - shared: a Casa, com membros (household_members) que entram por convite.
--
-- A privacidade vem da estrutura: toda tabela de dados tem household_id, e a API só
-- abre um espaço pra quem é membro dele. Não existe "conta pessoal dentro da Casa".

-- +goose Up
ALTER TABLE households
    ADD COLUMN kind text NOT NULL DEFAULT 'shared' CHECK (kind IN ('personal', 'shared')),
    -- Dono do espaço pessoal. Apagar a pessoa apaga o espaço pessoal dela (LGPD).
    ADD COLUMN owner_user_id uuid REFERENCES users (id) ON DELETE CASCADE,
    ADD CONSTRAINT households_personal_has_owner CHECK ((kind = 'personal') = (owner_user_id IS NOT NULL)),
    -- Um espaço pessoal por pessoa.
    ADD CONSTRAINT households_one_personal UNIQUE (owner_user_id);

-- Convite pra Casa: um link que vale uma vez, por pouco tempo. O banco guarda só o
-- hash do código (sha256): quem lê o banco não consegue montar o link.
CREATE TABLE household_invites (
    id           uuid PRIMARY KEY DEFAULT uuidv7(),
    household_id uuid NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    token_hash   bytea NOT NULL UNIQUE,
    created_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    expires_at   timestamptz NOT NULL,
    accepted_by  uuid REFERENCES users (id) ON DELETE SET NULL,
    accepted_at  timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX household_invites_household_idx ON household_invites (household_id);

-- +goose Down
DROP TABLE household_invites;
ALTER TABLE households
    DROP CONSTRAINT households_one_personal,
    DROP CONSTRAINT households_personal_has_owner,
    DROP COLUMN owner_user_id,
    DROP COLUMN kind;
