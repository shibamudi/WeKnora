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

func TestPopulateDefaultSandboxConfigFromEnv(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&types.Tenant{}, &types.TenantSandboxConfigEntity{}))

	repo := repository.NewTenantRepository(db)
	sandboxConfigRepo := repository.NewTenantSandboxConfigRepository(db)
	svc := NewTenantService(repo, nil, nil, nil, sandboxConfigRepo, nil, nil)

	fetchConfig := func(t *testing.T, tenantID uint64) *types.TenantSandboxConfig {
		t.Helper()
		var entity types.TenantSandboxConfigEntity
		require.NoError(t, db.Where("tenant_id = ?", tenantID).First(&entity).Error)
		return entity.Config
	}

	requireNoConfig := func(t *testing.T, tenantID uint64) {
		t.Helper()
		var count int64
		require.NoError(t, db.Model(&types.TenantSandboxConfigEntity{}).
			Where("tenant_id = ?", tenantID).Count(&count).Error)
		require.Zero(t, count)
	}

	t.Run("remote daemon env is seeded into the default config", func(t *testing.T) {
		t.Setenv("WEKNORA_SANDBOX_DOCKER_ENABLED", "true")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_HOST", "tcp://10.1.2.3:2376")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_TLS_CERT_PATH", "/etc/weknora/docker-tls")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_IMAGE", "wechatopenai/weknora-sandbox:v0.9.1")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_RUNTIME", "runsc")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_ALLOW_PRIVATE", "true")

		tenant, err := svc.CreateTenant(context.Background(), &types.Tenant{Name: "sbx-remote"})
		require.NoError(t, err)

		cfg := fetchConfig(t, tenant.ID)
		require.Equal(t, "docker", cfg.SandboxType)
		require.NotNil(t, cfg.Docker)
		require.Equal(t, "tcp://10.1.2.3:2376", cfg.Docker.Host)
		require.Equal(t, "/etc/weknora/docker-tls", cfg.Docker.TLSCertPath)
		require.Equal(t, "wechatopenai/weknora-sandbox:v0.9.1", cfg.Docker.Image)
		require.Equal(t, "runsc", cfg.Docker.Runtime)
		require.True(t, cfg.AllowPrivateEndpoints)
	})

	t.Run("without host env the seed stays local-socket oriented", func(t *testing.T) {
		t.Setenv("WEKNORA_SANDBOX_DOCKER_ENABLED", "true")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_HOST", "")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_IMAGE", "")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_RUNTIME", "")

		tenant, err := svc.CreateTenant(context.Background(), &types.Tenant{Name: "sbx-local"})
		require.NoError(t, err)

		cfg := fetchConfig(t, tenant.ID)
		require.NotNil(t, cfg.Docker)
		require.Empty(t, cfg.Docker.Host)
		require.Empty(t, cfg.Docker.TLSCertPath)
		require.Empty(t, cfg.Docker.Runtime)
		require.Equal(t, "wechatopenai/weknora-sandbox:latest", cfg.Docker.Image)
		require.False(t, cfg.AllowPrivateEndpoints)
	})

	t.Run("private host without allow-private is skipped without failing creation", func(t *testing.T) {
		t.Setenv("WEKNORA_SANDBOX_DOCKER_ENABLED", "true")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_HOST", "tcp://10.1.2.3:2376")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_TLS_CERT_PATH", "/etc/weknora/docker-tls")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_ALLOW_PRIVATE", "")

		tenant, err := svc.CreateTenant(context.Background(), &types.Tenant{Name: "sbx-noprivate"})
		require.NoError(t, err)
		requireNoConfig(t, tenant.ID)
	})

	t.Run("tcp host without tls cert path is skipped", func(t *testing.T) {
		t.Setenv("WEKNORA_SANDBOX_DOCKER_ENABLED", "true")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_HOST", "tcp://10.1.2.3:2376")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_TLS_CERT_PATH", "")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_ALLOW_PRIVATE", "true")

		tenant, err := svc.CreateTenant(context.Background(), &types.Tenant{Name: "sbx-notls"})
		require.NoError(t, err)
		requireNoConfig(t, tenant.ID)
	})

	t.Run("host without a scheme is skipped", func(t *testing.T) {
		t.Setenv("WEKNORA_SANDBOX_DOCKER_ENABLED", "true")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_HOST", "10.1.2.3:2376")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_ALLOW_PRIVATE", "true")

		tenant, err := svc.CreateTenant(context.Background(), &types.Tenant{Name: "sbx-noscheme"})
		require.NoError(t, err)
		requireNoConfig(t, tenant.ID)
	})

	t.Run("disabled switch seeds nothing", func(t *testing.T) {
		t.Setenv("WEKNORA_SANDBOX_DOCKER_ENABLED", "false")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_HOST", "tcp://10.1.2.3:2376")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_TLS_CERT_PATH", "/etc/weknora/docker-tls")
		t.Setenv("WEKNORA_SANDBOX_DOCKER_ALLOW_PRIVATE", "true")

		tenant, err := svc.CreateTenant(context.Background(), &types.Tenant{Name: "sbx-off"})
		require.NoError(t, err)
		requireNoConfig(t, tenant.ID)
	})
}
