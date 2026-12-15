package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateUserConfiguredOutboundURL(t *testing.T) {
	withSSRFWhitelist(t, "vector.allowed.test,minio")

	tests := []struct {
		name    string
		ctx     context.Context
		rawURL  string
		wantErr bool
	}{
		{
			name:    "empty URL is a no-op",
			ctx:     context.Background(),
			rawURL:  "",
			wantErr: false,
		},
		{
			name:    "whitespace-only URL is a no-op",
			ctx:     context.Background(),
			rawURL:  "   ",
			wantErr: false,
		},
		{
			name:    "public cloud domain allowed for workspace caller",
			ctx:     context.Background(),
			rawURL:  "https://cos.ap-guangzhou.myqcloud.com",
			wantErr: false,
		},
		{
			name:    "private IP rejected for workspace caller",
			ctx:     context.Background(),
			rawURL:  "http://192.168.1.100:9000",
			wantErr: true,
		},
		{
			name:    "localhost rejected for workspace caller",
			ctx:     context.Background(),
			rawURL:  "http://localhost:8080",
			wantErr: true,
		},
		{
			name:    "whitelisted host rejected for workspace caller",
			ctx:     context.Background(),
			rawURL:  "http://minio:9000",
			wantErr: true,
		},
		{
			name:    "whitelisted host allowed for system admin",
			ctx:     sysAdminContext(),
			rawURL:  "http://minio:9000",
			wantErr: false,
		},
		{
			name:    "private IP allowed for system admin via whitelist",
			ctx:     sysAdminContext(),
			rawURL:  "http://vector.allowed.test:9200",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUserConfiguredOutboundURL(tt.ctx, tt.rawURL)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateUploadParserBYOOutboundURLs(t *testing.T) {
	withSSRFWhitelist(t, "minio")

	tests := []struct {
		name    string
		ctx     context.Context
		upload  map[string]string
		wantErr bool
	}{
		{
			name: "nil upload map",
			ctx:  context.Background(),
		},
		{
			name:    "behavior knobs pass through",
			ctx:     context.Background(),
			upload:  map[string]string{"pdf_force_scanned": "true", "mineru_tier": "advanced"},
			wantErr: false,
		},
		{
			name:    "BYO cloud key passes through",
			ctx:     context.Background(),
			upload:  map[string]string{"mineru_api_key": "byo-key"},
			wantErr: false,
		},
		{
			name: "locked deployment keys already stripped upstream, no-op here",
			ctx:  context.Background(),
			upload: map[string]string{
				"mineru_endpoint":       "https://example.com",
				"paddleocr_vl_endpoint": "http://minio:8080",
			},
			wantErr: false,
		},
		{
			name:    "paddle cloud base url at whitelisted host rejected for workspace caller",
			ctx:     context.Background(),
			upload:  map[string]string{"paddleocr_vl_cloud_base_url": "http://minio"},
			wantErr: true,
		},
		{
			name:    "paddle cloud base url at whitelisted host allowed for system admin",
			ctx:     sysAdminContext(),
			upload:  map[string]string{"paddleocr_vl_cloud_base_url": "http://minio"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUploadParserBYOOutboundURLs(tt.ctx, tt.upload)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidateUserConfiguredOutboundURLRejectsWhitelistByHostname(t *testing.T) {
	withSSRFWhitelist(t, "minio")
	err := ValidateUserConfiguredOutboundURL(context.Background(), "https://minio:9000/path")
	require.ErrorContains(t, err, "deployment-internal")
	require.ErrorContains(t, err, "minio")
}
