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

func TestPopulateDefaultWebSearchProviderFromEnv(t *testing.T) {
	// The api_key column round-trips through AES-GCM at serialization, so the
	// assertions need a stable key present.
	t.Setenv("SYSTEM_AES_KEY", "kkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkk")

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&types.Tenant{}, &types.WebSearchProviderEntity{}))

	repo := repository.NewTenantRepository(db)
	webSearchRepo := repository.NewWebSearchProviderRepository(db)
	svc := NewTenantService(repo, nil, nil, nil, nil, nil, webSearchRepo)

	t.Run("env provider is seeded as the workspace default", func(t *testing.T) {
		t.Setenv("WEKNORA_DEFAULT_WEB_SEARCH_PROVIDER", "bocha")
		t.Setenv("WEKNORA_DEFAULT_WEB_SEARCH_API_KEY", "bocha-secret")
		tenant, err := svc.CreateTenant(context.Background(), &types.Tenant{Name: "ws-search"})
		require.NoError(t, err)

		def, err := webSearchRepo.GetDefault(context.Background(), tenant.ID)
		require.NoError(t, err)
		require.NotNil(t, def)
		require.Equal(t, types.WebSearchProviderType("bocha"), def.Provider)
		require.True(t, def.IsDefault)
		require.Equal(t, "bocha-secret", def.Parameters.APIKey)
	})

	t.Run("without env the workspace has no provider", func(t *testing.T) {
		t.Setenv("WEKNORA_DEFAULT_WEB_SEARCH_PROVIDER", "")
		tenant, err := svc.CreateTenant(context.Background(), &types.Tenant{Name: "ws-nosearch"})
		require.NoError(t, err)
		def, err := webSearchRepo.GetDefault(context.Background(), tenant.ID)
		require.NoError(t, err)
		require.Nil(t, def)
	})

	t.Run("incomplete env config is skipped without failing creation", func(t *testing.T) {
		// bocha without an API key fails provider validation.
		t.Setenv("WEKNORA_DEFAULT_WEB_SEARCH_PROVIDER", "bocha")
		t.Setenv("WEKNORA_DEFAULT_WEB_SEARCH_API_KEY", "")
		tenant, err := svc.CreateTenant(context.Background(), &types.Tenant{Name: "ws-badenv"})
		require.NoError(t, err)
		def, err := webSearchRepo.GetDefault(context.Background(), tenant.ID)
		require.NoError(t, err)
		require.Nil(t, def)
	})

	t.Run("an existing provider is never replaced", func(t *testing.T) {
		t.Setenv("WEKNORA_DEFAULT_WEB_SEARCH_PROVIDER", "bocha")
		t.Setenv("WEKNORA_DEFAULT_WEB_SEARCH_API_KEY", "bocha-secret")
		existing := &types.Tenant{Name: "ws-keep"}
		require.NoError(t, db.Create(existing).Error)
		userProvider := &types.WebSearchProviderEntity{
			ID: "user-provider", TenantID: existing.ID, Name: "my searxng",
			Provider:   types.WebSearchProviderType("searxng"),
			Parameters: types.WebSearchProviderParameters{BaseURL: "http://searxng:8080"},
			IsDefault:  true,
		}
		require.NoError(t, webSearchRepo.Create(context.Background(), userProvider))

		svc.(*tenantService).populateDefaultWebSearchProvider(context.Background(), existing)

		def, err := webSearchRepo.GetDefault(context.Background(), existing.ID)
		require.NoError(t, err)
		require.NotNil(t, def)
		require.Equal(t, types.WebSearchProviderType("searxng"), def.Provider)
	})
}
