-- Migration: local/000002_web_search_provider_seeded (fork-local chain,
-- postgres dialect)
-- Fork #1 config visibility: web search provider rows seeded from
-- deployment env (populateDefaultWebSearchProvider) are deployment assets.
-- Mutating or deleting a seeded row requires a system administrator; the
-- service layer enforces this via the seeded flag. Fresh deployments set
-- the flag at seeding time; the column default keeps pre-existing rows
-- user-managed.
ALTER TABLE web_search_providers
    ADD COLUMN IF NOT EXISTS seeded BOOLEAN NOT NULL DEFAULT FALSE;
