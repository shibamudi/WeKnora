package service

import (
	"context"
	"testing"

	"github.com/Tencent/WeKnora/internal/application/repository"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestPopulateDefaultParserEngineConfigFromEnv(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&types.Tenant{}))
	repo := repository.NewTenantRepository(db)
	svc := NewTenantService(repo, nil, nil, nil, nil, nil, nil)

	t.Run("env values are materialized into the new workspace", func(t *testing.T) {
		t.Setenv("MINERU_ENDPOINT", "http://mineru:8000")
		t.Setenv("MINERU_SERVER_API_KEY", "server-secret")
		tenant, err := svc.CreateTenant(context.Background(), &types.Tenant{Name: "ws-env"})
		require.NoError(t, err)
		require.NotNil(t, tenant.ParserEngineConfig)
		require.Equal(t, "http://mineru:8000", tenant.ParserEngineConfig.MinerUEndpoint)
		require.Equal(t, "server-secret", tenant.ParserEngineConfig.MinerUServerAPIKey)

		// Materialization must persist, not just mutate the in-memory object.
		stored, err := svc.GetTenantByID(context.Background(), tenant.ID)
		require.NoError(t, err)
		require.Equal(t, "http://mineru:8000", stored.ParserEngineConfig.MinerUEndpoint)
	})

	t.Run("without env the workspace config stays empty", func(t *testing.T) {
		t.Setenv("MINERU_ENDPOINT", "")
		t.Setenv("MINERU_SERVER_API_KEY", "")
		tenant, err := svc.CreateTenant(context.Background(), &types.Tenant{Name: "ws-noenv"})
		require.NoError(t, err)
		require.Nil(t, tenant.ParserEngineConfig)
	})

	t.Run("values already on the tenant are never overwritten", func(t *testing.T) {
		t.Setenv("MINERU_ENDPOINT", "http://env-mineru:8000")
		explicit := &types.ParserEngineConfig{MinerUEndpoint: "http://explicit-mineru:8000"}
		tenant, err := svc.CreateTenant(context.Background(), &types.Tenant{
			Name: "ws-explicit", ParserEngineConfig: explicit,
		})
		require.NoError(t, err)
		require.Equal(t, "http://explicit-mineru:8000", tenant.ParserEngineConfig.MinerUEndpoint)
	})
}
