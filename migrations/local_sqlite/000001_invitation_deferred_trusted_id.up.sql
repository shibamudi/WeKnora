-- Fork-local chain (sqlite dialect), mirrors local/000001:
-- deferred invitations addressed to a trusted-header identity before
-- the invitee's first login; the login-time adoption fills
-- invitee_user_id.

ALTER TABLE tenant_invitations ADD COLUMN invitee_trusted_id VARCHAR(64) NOT NULL DEFAULT '';

-- One pending deferred invitation per (tenant, trusted id) — mirrors the
-- stock (tenant_id, invitee_user_id) pending uniqueness.
CREATE UNIQUE INDEX IF NOT EXISTS idx_tenant_invitations_unique_pending_trusted
    ON tenant_invitations(tenant_id, invitee_trusted_id)
    WHERE status = 'pending'
      AND deleted_at IS NULL
      AND invitee_trusted_id <> '';

-- Serves the login-time adoption UPDATE.
CREATE INDEX IF NOT EXISTS idx_tenant_invitations_trusted_id
    ON tenant_invitations(invitee_trusted_id)
    WHERE invitee_trusted_id <> '' AND deleted_at IS NULL;
