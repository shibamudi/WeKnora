package types

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebSearchConfigForResponse_MasksSecrets(t *testing.T) {
	cfg := &WebSearchConfig{
		APIKey:   "search-secret",
		ProxyURL: "http://proxy.internal:8080",
	}
	resp := WebSearchConfigForResponse(cfg, true)
	require.NotNil(t, resp)
	assert.Empty(t, resp.APIKey)
	assert.Equal(t, RedactedSecretPlaceholder, resp.ProxyURL)
}

func TestWebSearchConfigForResponse_Unmasked(t *testing.T) {
	cfg := &WebSearchConfig{APIKey: "search-secret", ProxyURL: "http://proxy"}
	resp := WebSearchConfigForResponse(cfg, false)
	require.NotNil(t, resp)
	assert.Equal(t, "search-secret", resp.APIKey)
	assert.Equal(t, "http://proxy", resp.ProxyURL)
}

func TestMergeWebSearchConfigForUpdate_PreservesRedactedSecrets(t *testing.T) {
	existing := &WebSearchConfig{APIKey: "stored-key", ProxyURL: "http://stored"}
	incoming := &WebSearchConfig{
		APIKey:     "",
		ProxyURL:   RedactedSecretPlaceholder,
		MaxResults: 10,
	}
	merged := MergeWebSearchConfigForUpdate(incoming, existing)
	require.NotNil(t, merged)
	assert.Equal(t, "stored-key", merged.APIKey)
	assert.Equal(t, "http://stored", merged.ProxyURL)
	assert.Equal(t, 10, merged.MaxResults)
}

func TestMergeParserEngineConfigForUpdate_PreservesRedactedSecrets(t *testing.T) {
	existing := &ParserEngineConfig{
		MinerUAPIKey:          "mineru-secret",
		MinerUServerAPIKey:    "mineru-server-secret",
		PaddleOCRVLCloudToken: "paddle-secret",
		MinerUEndpoint:        "http://mineru",
	}
	incoming := &ParserEngineConfig{
		MinerUAPIKey:          RedactedSecretPlaceholder,
		MinerUServerAPIKey:    RedactedSecretPlaceholder,
		PaddleOCRVLCloudToken: RedactedSecretPlaceholder,
		MinerUEndpoint:        "http://mineru-new",
	}
	merged := MergeParserEngineConfigForUpdate(incoming, existing, false)
	require.NotNil(t, merged)
	assert.Equal(t, "mineru-secret", merged.MinerUAPIKey)
	assert.Equal(t, "mineru-server-secret", merged.MinerUServerAPIKey)
	assert.Equal(t, "paddle-secret", merged.PaddleOCRVLCloudToken)
	assert.Equal(t, "http://mineru-new", merged.MinerUEndpoint)
}

func TestParserEngineConfigForResponse_MasksMinerUSecrets(t *testing.T) {
	cfg := &ParserEngineConfig{
		MinerUAPIKey:       "mineru-secret",
		MinerUServerAPIKey: "mineru-server-secret",
		MinerUEndpoint:     "http://mineru",
	}
	resp := ParserEngineConfigForResponse(cfg, true, false)
	require.NotNil(t, resp)
	assert.Equal(t, RedactedSecretPlaceholder, resp.MinerUAPIKey)
	assert.Equal(t, RedactedSecretPlaceholder, resp.MinerUServerAPIKey)
	assert.Equal(t, "http://mineru", resp.MinerUEndpoint)
}

func TestParserEngineConfigForResponse_LocksDeploymentFields(t *testing.T) {
	cfg := &ParserEngineConfig{
		MinerUEndpoint:      "http://10.1.7.101:12100",
		MinerUServerAPIKey:  "deployment-key",
		MinerUVLMServerURL:  "http://vlm.internal:8000",
		MinerUAPIKey:        "cloud-byo-key",
		MinerUTier:          "advanced",
		MinerUParseMethod:   "auto",
		PaddleOCRVLEndpoint: "http://paddle-self-hosted:8080",
	}
	resp := ParserEngineConfigForResponse(cfg, true, true)
	require.NotNil(t, resp)
	assert.Equal(t, RedactedSecretPlaceholder, resp.MinerUEndpoint)
	assert.Equal(t, RedactedSecretPlaceholder, resp.MinerUServerAPIKey)
	assert.Equal(t, RedactedSecretPlaceholder, resp.MinerUVLMServerURL)
	assert.Equal(t, RedactedSecretPlaceholder, resp.MinerUAPIKey)
	assert.Equal(t, "advanced", resp.MinerUTier)
	assert.Equal(t, "auto", resp.MinerUParseMethod)
	assert.Equal(t, "http://paddle-self-hosted:8080", resp.PaddleOCRVLEndpoint)
}

func TestParserEngineConfigForResponse_LockedFieldsStayEmptyWhenUnset(t *testing.T) {
	cfg := &ParserEngineConfig{MinerUAPIKey: "cloud-byo-key"}
	resp := ParserEngineConfigForResponse(cfg, true, true)
	require.NotNil(t, resp)
	assert.Empty(t, resp.MinerUEndpoint)
	assert.Empty(t, resp.MinerUServerAPIKey)
	assert.Empty(t, resp.MinerUVLMServerURL)
}

func TestMergeParserEngineConfigForUpdate_PreservesDeploymentFieldsForNonAdmin(t *testing.T) {
	existing := &ParserEngineConfig{
		MinerUEndpoint:     "http://10.1.7.101:12100",
		MinerUServerAPIKey: "deployment-key",
		MinerUVLMServerURL: "http://vlm.internal:8000",
		MinerUAPIKey:       "cloud-byo-key",
		MinerUTier:         "basic",
	}
	incoming := &ParserEngineConfig{
		MinerUEndpoint:     "https://evil.example.com",
		MinerUServerAPIKey: "attacker-key",
		MinerUVLMServerURL: "https://evil-vlm.example.com",
		MinerUAPIKey:       "new-cloud-key",
		MinerUTier:         "advanced",
	}
	merged := MergeParserEngineConfigForUpdate(incoming, existing, true)
	require.NotNil(t, merged)
	assert.Equal(t, "http://10.1.7.101:12100", merged.MinerUEndpoint)
	assert.Equal(t, "deployment-key", merged.MinerUServerAPIKey)
	assert.Equal(t, "http://vlm.internal:8000", merged.MinerUVLMServerURL)
	assert.Equal(t, "new-cloud-key", merged.MinerUAPIKey)
	assert.Equal(t, "advanced", merged.MinerUTier)
}

func TestMergeParserEngineConfigForUpdate_AdminCanChangeDeploymentFields(t *testing.T) {
	existing := &ParserEngineConfig{
		MinerUEndpoint:     "http://old-endpoint",
		MinerUServerAPIKey: "old-key",
	}
	incoming := &ParserEngineConfig{
		MinerUEndpoint:     "http://new-endpoint",
		MinerUServerAPIKey: "new-server-key",
	}
	merged := MergeParserEngineConfigForUpdate(incoming, existing, false)
	require.NotNil(t, merged)
	assert.Equal(t, "http://new-endpoint", merged.MinerUEndpoint)
	assert.Equal(t, "new-server-key", merged.MinerUServerAPIKey)
}

func TestIsParserDeploymentLockedOverrideKey(t *testing.T) {
	for _, key := range ParserDeploymentLockedOverrideKeys {
		assert.True(t, IsParserDeploymentLockedOverrideKey(key), key)
	}
	for _, key := range []string{"mineru_api_key", "mineru_tier", "pdf_force_scanned", "paddleocr_vl_endpoint", "xlsx_first_row_as_header"} {
		assert.False(t, IsParserDeploymentLockedOverrideKey(key), key)
	}
}

func TestMergeParserEngineConfigForUpdate_PreservesLegacyChatParserRules(t *testing.T) {
	existing := &ParserEngineConfig{
		ChatParserEngineRules: []ParserEngineRule{
			{FileTypes: []string{"pdf"}, Engine: "mineru"},
		},
	}
	incoming := &ParserEngineConfig{
		MinerUEndpoint: "http://mineru-new",
	}
	merged := MergeParserEngineConfigForUpdate(incoming, existing, false)
	require.NotNil(t, merged)
	require.Len(t, merged.ChatParserEngineRules, 1)
	assert.Equal(t, "mineru", merged.ChatParserEngineRules[0].Engine)
}

func TestMergeStorageEngineConfigForUpdate_PreservesRedactedSecrets(t *testing.T) {
	existing := &StorageEngineConfig{
		DefaultProvider: "minio",
		MinIO: &MinIOEngineConfig{
			AccessKeyID:     "access-id",
			SecretAccessKey: "secret-key",
			BucketName:      "bucket",
		},
	}
	incoming := &StorageEngineConfig{
		DefaultProvider: "minio",
		MinIO: &MinIOEngineConfig{
			AccessKeyID:     RedactedSecretPlaceholder,
			SecretAccessKey: RedactedSecretPlaceholder,
			BucketName:      "bucket-new",
		},
	}
	merged := MergeStorageEngineConfigForUpdate(incoming, existing)
	require.NotNil(t, merged)
	require.NotNil(t, merged.MinIO)
	assert.Equal(t, "access-id", merged.MinIO.AccessKeyID)
	assert.Equal(t, "secret-key", merged.MinIO.SecretAccessKey)
	assert.Equal(t, "bucket-new", merged.MinIO.BucketName)
}

func TestMergeStorageEngineConfigForUpdate_ClearsS3Credentials(t *testing.T) {
	existing := &StorageEngineConfig{
		DefaultProvider: "s3",
		S3: &S3EngineConfig{
			AccessKey:  "stored-access-key",
			SecretKey:  "stored-secret-key",
			Region:     "us-east-1",
			BucketName: "bucket",
		},
	}

	t.Run("empty credentials enable the default credential chain", func(t *testing.T) {
		incoming := &StorageEngineConfig{
			DefaultProvider: "s3",
			S3: &S3EngineConfig{
				AccessKey:  "",
				SecretKey:  "",
				Region:     "us-east-1",
				BucketName: "bucket",
			},
		}
		merged := MergeStorageEngineConfigForUpdate(incoming, existing)
		require.NotNil(t, merged)
		require.NotNil(t, merged.S3)
		assert.Empty(t, merged.S3.AccessKey)
		assert.Empty(t, merged.S3.SecretKey)
	})

	t.Run("redacted placeholders preserve stored credentials", func(t *testing.T) {
		incoming := &StorageEngineConfig{
			DefaultProvider: "s3",
			S3: &S3EngineConfig{
				AccessKey:  RedactedSecretPlaceholder,
				SecretKey:  RedactedSecretPlaceholder,
				Region:     "us-east-1",
				BucketName: "bucket",
			},
		}
		merged := MergeStorageEngineConfigForUpdate(incoming, existing)
		require.NotNil(t, merged)
		require.NotNil(t, merged.S3)
		assert.Equal(t, "stored-access-key", merged.S3.AccessKey)
		assert.Equal(t, "stored-secret-key", merged.S3.SecretKey)
	})
}

func TestParserEngineConfigForResponse_NilSafe(t *testing.T) {
	assert.Nil(t, ParserEngineConfigForResponse(nil, true, true))
}

func TestStorageEngineConfigForResponse_NilSafe(t *testing.T) {
	assert.Nil(t, StorageEngineConfigForResponse(nil, true))
}
