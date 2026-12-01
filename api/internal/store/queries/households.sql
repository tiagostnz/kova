-- Casa compartilhada (kind = 'shared', o padrão). Quem cria entra como admin.
-- name: CreateHousehold :one
INSERT INTO households (name, pay_day)
VALUES (@name, sqlc.narg(pay_day))
RETURNING *;

-- Espaço pessoal: um por pessoa (UNIQUE owner_user_id). Se já existe, não cria outro.
-- name: CreatePersonalHousehold :one
INSERT INTO households (name, kind, owner_user_id)
VALUES (@name, 'personal', @owner_user_id)
ON CONFLICT (owner_user_id) DO NOTHING
RETURNING id;

-- name: GetHousehold :one
SELECT id, name, pay_day, kind FROM households WHERE id = @id;

-- Papel da pessoa no espaço. Sem linha = não é membro (a API responde 404).
-- name: GetMembership :one
SELECT m.role, h.kind
FROM household_members m
JOIN households h ON h.id = m.household_id
WHERE m.household_id = @household_id
  AND m.user_id = @user_id;

-- name: AddMember :execrows
INSERT INTO household_members (household_id, user_id, role)
VALUES (@household_id, @user_id, @role)
ON CONFLICT (household_id, user_id) DO NOTHING;

-- Os espaços da pessoa: o pessoal primeiro, depois as casas na ordem em que entrou.
-- name: ListMyHouseholds :many
SELECT h.id, h.name, h.kind, h.pay_day, m.role
FROM household_members m
JOIN households h ON h.id = m.household_id
WHERE m.user_id = @user_id
ORDER BY (h.kind = 'personal') DESC, m.created_at;

-- Quem é da casa. Só o nome: o e-mail de um não aparece pros outros.
-- name: ListMembers :many
SELECT u.id, u.name, m.role
FROM household_members m
JOIN users u ON u.id = m.user_id
WHERE m.household_id = @household_id
ORDER BY m.created_at;

-- Nome e dia do pagamento do espaço. O espaço pessoal se chama sempre "Meu" na tela,
-- então lá só o dia muda.
-- name: UpdateHousehold :one
UPDATE households
SET name = @name, pay_day = sqlc.narg(pay_day)
WHERE id = @id
RETURNING id, name, pay_day, kind;
