-- name: CreateHousehold :one
INSERT INTO households (name, pay_day)
VALUES (@name, sqlc.narg(pay_day))
RETURNING *;

-- name: HouseholdExists :one
SELECT EXISTS (SELECT 1 FROM households WHERE id = @id);
