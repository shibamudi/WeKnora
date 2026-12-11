-- Rollback local_sqlite/000001 (sqlite counterpart of local/000001).
-- NOTE: DROP COLUMN requires SQLite >= 3.35; older runtimes fail here
-- and must drop the column manually before re-running down.
DROP INDEX IF EXISTS idx_tenant_invitations_trusted_id;
DROP INDEX IF EXISTS idx_tenant_invitations_unique_pending_trusted;
ALTER TABLE tenant_invitations DROP COLUMN invitee_trusted_id;
