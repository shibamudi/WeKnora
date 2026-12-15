package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// roleCtx builds a context with the given tenant role and optional
// system-admin flag.
func roleCtx(role types.TenantRole, sysAdmin bool) context.Context {
	ctx := context.Background()
	ctx = context.WithValue(ctx, types.TenantRoleContextKey, role)
	ctx = context.WithValue(ctx, types.SystemAdminContextKey, sysAdmin)
	return ctx
}

func TestVectorStoreResponseForCallerStripsConnection(t *testing.T) {
	store := &types.VectorStore{
		ID:         "vs-1",
		Name:       "team-es",
		EngineType: types.ElasticsearchRetrieverEngineType,
		ConnectionConfig: types.ConnectionConfig{
			Addr: "https://es.internal:9200",
		},
	}

	t.Run("env store, non-sysadmin viewer — connection stripped", func(t *testing.T) {
		resp := vectorStoreResponseForCaller(roleCtx(types.TenantRoleViewer, false), store, "env", true)
		assert.Equal(t, "vs-1", resp.ID)
		assert.Equal(t, "team-es", resp.Name)
		assert.Empty(t, resp.VectorStore.ConnectionConfig.Addr)
	})

	t.Run("env store, sysadmin — connection visible", func(t *testing.T) {
		resp := vectorStoreResponseForCaller(roleCtx(types.TenantRoleViewer, true), store, "env", true)
		assert.Equal(t, "https://es.internal:9200", resp.VectorStore.ConnectionConfig.Addr)
	})

	t.Run("user store, workspace admin — connection visible (BYO round-trip)", func(t *testing.T) {
		resp := vectorStoreResponseForCaller(roleCtx(types.TenantRoleAdmin, false), store, "user", false)
		assert.Equal(t, "https://es.internal:9200", resp.VectorStore.ConnectionConfig.Addr)
	})

	t.Run("user store, contributor — connection stripped", func(t *testing.T) {
		resp := vectorStoreResponseForCaller(roleCtx(types.TenantRoleContributor, false), store, "user", false)
		assert.Empty(t, resp.VectorStore.ConnectionConfig.Addr)
	})
}

func TestStorageBackendResponseForCallerStripsEndpoint(t *testing.T) {
	backend := &types.StorageBackend{
		ID:       "sb-1",
		Name:     "System MINIO",
		Provider: "minio",
		Source:   types.StorageBackendSourceEnv,
		Config: types.StorageBackendConfig{
			Endpoint:        "minio:9000",
			AccessKeyID:     "ak",
			SecretAccessKey: "sk",
			BucketName:      "weknora",
		},
	}

	t.Run("env row, workspace owner (non-sysadmin) — endpoint masked", func(t *testing.T) {
		resp := storageBackendResponseForCaller(roleCtx(types.TenantRoleOwner, false), backend)
		assert.Equal(t, types.RedactedSecretPlaceholder, resp.Config.Endpoint)
		assert.Equal(t, "weknora", resp.Config.BucketName)
	})

	t.Run("env row, sysadmin — endpoint visible", func(t *testing.T) {
		resp := storageBackendResponseForCaller(roleCtx(types.TenantRoleOwner, true), backend)
		assert.Equal(t, "minio:9000", resp.Config.Endpoint)
	})

	userBackend := &types.StorageBackend{
		ID:       "sb-2",
		Name:     "team-s3",
		Provider: "s3",
		Source:   types.StorageBackendSourceUser,
		Config: types.StorageBackendConfig{
			Endpoint: "https://s3.example.com",
		},
	}

	t.Run("user row, workspace admin — config visible", func(t *testing.T) {
		resp := storageBackendResponseForCaller(roleCtx(types.TenantRoleAdmin, false), userBackend)
		assert.Equal(t, "https://s3.example.com", resp.Config.Endpoint)
	})

	t.Run("user row, contributor — config stripped", func(t *testing.T) {
		resp := storageBackendResponseForCaller(roleCtx(types.TenantRoleContributor, false), userBackend)
		assert.Empty(t, resp.Config.Endpoint)
	})
}

func TestSandboxConfigResponseForCallerStripsHostTopology(t *testing.T) {
	dockerHost := "unix:///var/run/docker.sock"
	entity := &types.TenantSandboxConfigEntity{
		ID:          "sc-1",
		Name:        "Default Sandbox",
		SandboxType: "docker",
		Config: &types.TenantSandboxConfig{
			SandboxType:       "docker",
			DesktopEnabled:    true,
			DefaultTimeoutSec: 300,
			Docker: &types.DockerSandboxConfig{
				Host: dockerHost,
			},
			EnvVars: map[string]string{"SECRET_TOKEN": "abc"},
		},
	}

	t.Run("non-sysadmin viewer — docker/env stripped, flags kept", func(t *testing.T) {
		resp := toSandboxConfigResponseForCaller(roleCtx(types.TenantRoleViewer, false), entity)
		require.NotNil(t, resp.Config)
		assert.True(t, resp.Config.DesktopEnabled)
		assert.Equal(t, 300, resp.Config.DefaultTimeoutSec)
		assert.Nil(t, resp.Config.Docker)
		assert.Nil(t, resp.Config.EnvVars)
	})

	t.Run("sysadmin — docker config visible", func(t *testing.T) {
		resp := toSandboxConfigResponseForCaller(roleCtx(types.TenantRoleViewer, true), entity)
		require.NotNil(t, resp.Config)
		require.NotNil(t, resp.Config.Docker)
		assert.Equal(t, dockerHost, resp.Config.Docker.Host)
	})
}

func TestEmbedChannelResponseGatesCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ch := &types.EmbedChannel{
		ID:           "ec-1",
		Name:         "site",
		PublishToken: "em_secret",
		WebhookURL:   "https://hook.example.com/cb",
	}

	t.Run("viewer — no publish_token, no webhook_url", func(t *testing.T) {
		row := embedChannelResponse(roleCtx(types.TenantRoleViewer, false), ch, ch.PublishToken)
		assert.NotContains(t, row, "publish_token")
		assert.NotContains(t, row, "webhook_url")
	})

	t.Run("workspace admin — publish_token and webhook_url included", func(t *testing.T) {
		row := embedChannelResponse(roleCtx(types.TenantRoleAdmin, false), ch, ch.PublishToken)
		assert.Equal(t, "em_secret", row["publish_token"])
		assert.Equal(t, "https://hook.example.com/cb", row["webhook_url"])
	})
}

// TestGetTenantKVStorageEngineConfigSysAdminOnly pins the KV gate: the
// legacy storage-engine-config is system-admin only on GET.
func TestGetTenantKVStorageEngineConfigSysAdminOnly(t *testing.T) {
	tenant := &types.Tenant{
		ID:   42,
		Name: "t",
		StorageEngineConfig: &types.StorageEngineConfig{
			DefaultProvider: "minio",
			MinIO:           &types.MinIOEngineConfig{Endpoint: "minio:9000"},
		},
	}
	engine := newTenantHandlerTestEngineWithSysAdmin(t, types.TenantRoleOwner, tenant, false)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/tenants/kv/storage-engine-config", nil)
	engine.ServeHTTP(rec, req)
	assert.Equal(t, 403, rec.Code)

	engineSys := newTenantHandlerTestEngineWithSysAdmin(t, types.TenantRoleOwner, tenant, true)
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/tenants/kv/storage-engine-config", nil)
	engineSys.ServeHTTP(rec2, req2)
	assert.Equal(t, 200, rec2.Code)
}
