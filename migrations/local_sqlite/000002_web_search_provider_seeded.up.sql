-- Migration: local_sqlite/000002_web_search_provider_seeded (sqlite
-- counterpart of local/000002, fork-local chain)
-- Fork #1 config visibility: deployment-seeded web search provider rows
-- are system-admin-managed. See local/000002 for details.
ALTER TABLE web_search_providers ADD COLUMN seeded BOOLEAN NOT NULL DEFAULT FALSE;
