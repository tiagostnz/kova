-- Emoji vira ícone-token: a conta guarda só a chave ("food", "plane"...).
-- Quem desenha o ícone é o front (web/src/lib/icons.ts), então o visual muda
-- sem mexer em dado nenhum.
--
-- Migration nova em vez de editar a 00001: a 00001 já foi commitada e pode
-- estar aplicada em algum banco. Migration publicada não se reescreve.

-- +goose Up
ALTER TABLE accounts RENAME COLUMN emoji TO icon;

-- Nada de emoji antigo sobrando: o que não for chave válida vira NULL (ícone padrão).
UPDATE accounts SET icon = NULL WHERE icon !~ '^[a-z0-9-]{1,32}$';

ALTER TABLE accounts
    ADD CONSTRAINT accounts_icon_key CHECK (icon ~ '^[a-z0-9-]{1,32}$');

-- +goose Down
ALTER TABLE accounts DROP CONSTRAINT accounts_icon_key;
ALTER TABLE accounts RENAME COLUMN icon TO emoji;
