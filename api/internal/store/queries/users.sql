-- Primeiro login cria a pessoa; os seguintes atualizam nome e e-mail (podem mudar no
-- Google). auth_subject é o id no provedor de login, ex.: "google:1234".
-- name: UpsertUser :one
INSERT INTO users (auth_subject, name, email)
VALUES (@auth_subject, @name, sqlc.narg(email))
ON CONFLICT (auth_subject) DO UPDATE
SET name = EXCLUDED.name, email = EXCLUDED.email
RETURNING id, name, email;

-- name: GetUserBySubject :one
SELECT id, name, email FROM users WHERE auth_subject = @auth_subject;

-- name: CreateInvite :one
INSERT INTO household_invites (household_id, token_hash, created_by, expires_at)
VALUES (@household_id, @token_hash, @created_by, @expires_at)
RETURNING id, expires_at;

-- O convite pelo hash do código, com o nome da casa e de quem convidou (pra tela
-- "Ana te chamou pra Casa X"). FOR UPDATE: aceitar duas vezes ao mesmo tempo não
-- gasta o convite duas vezes.
-- name: LockInvite :one
SELECT
    i.id,
    i.household_id,
    i.expires_at,
    i.accepted_at,
    h.name AS household_name,
    u.name AS invited_by
FROM household_invites i
JOIN households h ON h.id = i.household_id
LEFT JOIN users u ON u.id = i.created_by
WHERE i.token_hash = @token_hash
FOR UPDATE OF i;

-- name: AcceptInvite :exec
UPDATE household_invites
SET accepted_by = @accepted_by, accepted_at = now()
WHERE id = @id;
