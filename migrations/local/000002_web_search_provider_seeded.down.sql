-- Rollback local/000002: drop the seeded flag. Seeded rows become
-- user-managed again.
ALTER TABLE web_search_providers DROP COLUMN IF EXISTS seeded;
