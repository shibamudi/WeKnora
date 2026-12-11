-- Migration: local/000001_invitation_deferred_trusted_id (fork-local
-- chain, postgres dialect)
-- Fork #7 CAS invitation adaptation: deferred invitations addressed
-- to a trusted-header identity (campus student/staff ID) issued BEFORE
-- that person has ever logged in. The row carries no invitee_user_id
-- (the account does not exist yet); the first trusted-session login
-- claims pending rows whose invitee_trusted_id matches the login
-- identity and fills invitee_user_id, after which the stock
-- /me/invitations inbox flow applies.
--
-- Schema changes:
--   * invitee_trusted_id stores the trusted-header user ID (e.g. the
--     student number). Empty for direct and share-link rows, which are
--     addressed by invitee_user_id / token respectively.
--
-- Index changes:
--   * Partial unique index on (tenant_id, invitee_trusted_id) for pending
--     rows guards against duplicate deferred invitations per tenant —
--     the stock (tenant_id, invitee_user_id) index cannot do this because
--     deferred rows keep invitee_user_id empty (same sentinel as share
--     links, which that index deliberately skips).
--   * Lookup index on invitee_trusted_id serves the login-time adoption
--     UPDATE (WHERE invitee_trusted_id = ? AND invitee_user_id = '').
DO $$ BEGIN RAISE NOTICE '[Migration local/000001] Adding invitee_trusted_id to tenant_invitations'; END $$;

ALTER TABLE tenant_invitations
    ADD COLUMN IF NOT EXISTS invitee_trusted_id VARCHAR(64) NOT NULL DEFAULT '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_tenant_invitations_unique_pending_trusted
    ON tenant_invitations(tenant_id, invitee_trusted_id)
    WHERE status = 'pending'
      AND deleted_at IS NULL
      AND invitee_trusted_id <> '';

CREATE INDEX IF NOT EXISTS idx_tenant_invitations_trusted_id
    ON tenant_invitations(invitee_trusted_id)
    WHERE invitee_trusted_id <> '' AND deleted_at IS NULL;

DO $$ BEGIN RAISE NOTICE '[Migration local/000001] tenant_invitations extended with invitee_trusted_id'; END $$;
