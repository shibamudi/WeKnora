-- Rollback local_sqlite/000002 (sqlite counterpart of local/000002).
-- NOTE: DROP COLUMN requires SQLite >= 3.35; older runtimes fail here
-- and must drop the column manually before re-running down.
ALTER TABLE web_search_providers DROP COLUMN seeded;
