package handler

import (
	"context"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"

	"github.com/stretchr/testify/require"
)

func withHandlerSSRFWhitelist(t *testing.T, whitelist string) {
	t.Helper()
	utils.ResetSSRFWhitelistForTest()
	t.Setenv("SSRF_WHITELIST", whitelist)
	t.Cleanup(func() {
		t.Setenv("SSRF_WHITELIST", "")
		utils.ResetSSRFWhitelistForTest()
	})
}

func handlerSysAdminContext() context.Context {
	return context.WithValue(context.Background(), types.SystemAdminContextKey, true)
}

func TestValidateParserBYOOutboundURLs(t *testing.T) {
	withHandlerSSRFWhitelist(t, "minio")
	ctx := context.Background()

	t.Run("empty config is a no-op", func(t *testing.T) {
		require.NoError(t, validateParserBYOOutboundURLs(ctx, &types.ParserEngineConfig{}))
	})

	t.Run("nil config is a no-op", func(t *testing.T) {
		require.NoError(t, validateParserBYOOutboundURLs(ctx, nil))
	})

	t.Run("locked deployment fields are not checked here", func(t *testing.T) {
		require.NoError(t, validateParserBYOOutboundURLs(ctx, &types.ParserEngineConfig{
			MinerUEndpoint:      "http://minio:12100",
			PaddleOCRVLEndpoint: "http://minio:8080",
		}))
	})

	t.Run("odl hybrid url at whitelisted host rejected for workspace admin", func(t *testing.T) {
		err := validateParserBYOOutboundURLs(ctx, &types.ParserEngineConfig{
			ODLHybridURL: "http://minio:5002",
		})
		require.ErrorContains(t, err, "odl_hybrid_url")
	})

	t.Run("system admin bypasses the cloud-only policy", func(t *testing.T) {
		require.NoError(t, validateParserBYOOutboundURLs(handlerSysAdminContext(), &types.ParserEngineConfig{
			ODLHybridURL: "http://minio:5002",
		}))
	})
}

func TestValidateStorageBackendOutboundURL(t *testing.T) {
	withHandlerSSRFWhitelist(t, "minio")
	ctx := context.Background()

	t.Run("empty endpoint is a no-op", func(t *testing.T) {
		require.NoError(t, validateStorageBackendOutboundURL(ctx, types.StorageBackendConfig{}))
	})

	t.Run("whitelisted host rejected for workspace admin", func(t *testing.T) {
		err := validateStorageBackendOutboundURL(ctx, types.StorageBackendConfig{Endpoint: "http://minio:9000"})
		require.ErrorContains(t, err, "deployment-internal")
	})

	t.Run("localhost rejected for workspace admin", func(t *testing.T) {
		err := validateStorageBackendOutboundURL(ctx, types.StorageBackendConfig{Endpoint: "http://localhost:9000"})
		require.Error(t, err)
	})

	t.Run("system admin may register internal endpoints", func(t *testing.T) {
		require.NoError(t, validateStorageBackendOutboundURL(handlerSysAdminContext(), types.StorageBackendConfig{Endpoint: "http://minio:9000"}))
	})
}
