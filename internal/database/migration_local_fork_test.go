package database

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// The fork-local chain runs after the upstream chain, numbers from 1 in
// its own directory, and tracks progress in schema_migrations_local —
// upstream migrations of any future version can never collide with or
// shadow fork schema changes.
func TestLocalForkMigrationsApplyAfterUpstreamChain(t *testing.T) {
	repoRoot := sqliteRepoRoot(t)
	chdirAndRestore(t, repoRoot)

	dbPath := filepath.Join(t.TempDir(), "local-fork.db")
	require.NoError(t, RunMigrationsWithOptions("sqlite3://unused", MigrationOptions{SQLiteDBPath: dbPath}))

	db := openSQLiteDB(t, dbPath)
	defer db.Close()

	require.True(t, sqliteColumnExists(t, db, "tenant_invitations", "invitee_trusted_id"),
		"local chain must add tenant_invitations.invitee_trusted_id")
	require.True(t, sqliteIndexExists(t, db, "idx_tenant_invitations_unique_pending_trusted"),
		"local chain must add the deferred pending-uniqueness index")
	require.True(t, sqliteIndexExists(t, db, "idx_tenant_invitations_trusted_id"),
		"local chain must add the trusted-id lookup index")

	upstreamVersion, dirty := sqliteMigrationState(t, db)
	require.False(t, dirty)
	require.Equal(t, expectedSQLiteMigrationVersion, upstreamVersion,
		"upstream chain keeps its own version count")

	require.True(t, sqliteTableExists(t, db, "schema_migrations_local"),
		"local chain must track its own version table")
	var localVersion int
	var localDirty bool
	require.NoError(t, db.QueryRow(
		"SELECT version, dirty FROM schema_migrations_local").Scan(&localVersion, &localDirty))
	require.Equal(t, 2, localVersion)
	require.False(t, localDirty)

	// local/000002 flags deployment-seeded web search provider rows.
	var seededColumn int
	require.NoError(t, db.QueryRow(
		"SELECT COUNT(*) FROM pragma_table_info('web_search_providers') WHERE name = 'seeded'").Scan(&seededColumn))
	require.Equal(t, 1, seededColumn, "local chain must add web_search_providers.seeded")

	// One pending deferred row per (tenant, trusted_id).
	_, err := db.Exec("INSERT INTO tenants (name, business) VALUES ('local-fork', 'test')")
	require.NoError(t, err)
	deferredInsert := "INSERT INTO tenant_invitations " +
		"(tenant_id, invitee_user_id, invitee_trusted_id, role, status, expires_at) " +
		"VALUES (1, '', ?, 'contributor', 'pending', '2099-01-01 00:00:00')"
	_, err = db.Exec(deferredInsert, "202184000428")
	require.NoError(t, err)
	_, err = db.Exec(deferredInsert, "202184000428")
	require.Error(t, err,
		"duplicate pending deferred invitation for the same trusted id must be rejected")

	// A pending deferred row for the same person in another tenant coexists.
	_, err = db.Exec("INSERT INTO tenants (name, business) VALUES ('local-fork-2', 'test')")
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO tenant_invitations "+
		"(tenant_id, invitee_user_id, invitee_trusted_id, role, status, expires_at) "+
		"VALUES (2, '', ?, 'viewer', 'pending', '2099-01-01 00:00:00')", "202184000428")
	require.NoError(t, err)

	// Re-running migrations is a no-op for both chains.
	require.NoError(t, RunMigrationsWithOptions("sqlite3://unused", MigrationOptions{SQLiteDBPath: dbPath}))
}

// A checkout without the local directories (upstream-only) skips the
// local chain without failing the upstream run.
func TestLocalForkMigrationsSkippedWhenDirectoryMissing(t *testing.T) {
	legacyRoot := copySQLiteMigrationsV4(t, sqliteRepoRoot(t))
	chdirAndRestore(t, legacyRoot)

	dbPath := filepath.Join(t.TempDir(), "no-local.db")
	require.NoError(t, RunMigrationsWithOptions("sqlite3://unused", MigrationOptions{SQLiteDBPath: dbPath}))

	db := openSQLiteDB(t, dbPath)
	defer db.Close()
	require.False(t, sqliteTableExists(t, db, "schema_migrations_local"))
	require.False(t, sqliteColumnExists(t, db, "tenant_invitations", "invitee_trusted_id"))
}
