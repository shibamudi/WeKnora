-- Rollback local/000001: deferred invitations are dropped entirely —
-- the invitee_trusted_id column and its indexes go away. Rows that
-- were still unclaimed (invitee_user_id = '') become indistinguishable
-- from share links without a token, so roll this back only when no
-- deferred invitations are outstanding.
DROP INDEX IF EXISTS idx_tenant_invitations_trusted_id;
DROP INDEX IF EXISTS idx_tenant_invitations_unique_pending_trusted;
ALTER TABLE tenant_invitations DROP COLUMN IF EXISTS invitee_trusted_id;
