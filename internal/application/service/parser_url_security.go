package service

import (
	"context"
	"fmt"
	"strings"

	secutils "github.com/Tencent/WeKnora/internal/utils"

	"github.com/Tencent/WeKnora/internal/types"
)

var parserOutboundURLKeys = []string{
	"mineru_endpoint",
	"mineru_vlm_server_url",
	"odl_hybrid_url",
	"paddleocr_vl_endpoint",
	"paddleocr_vl_cloud_base_url",
}

// parserBYOOutboundURLKeys are the parser override keys a workspace admin may
// legitimately set. Deployment-locked keys (MinerU connection, self-hosted
// PaddleOCR endpoint) are excluded: they are preserved from the stored
// config for non-system-admin callers.
var parserBYOOutboundURLKeys = []string{
	"odl_hybrid_url",
	"paddleocr_vl_cloud_base_url",
}

// validateParserEngineOverrideURLs validates every parser override that can
// cause this process or the trusted DocReader service to make an outbound
// request. Per-upload overrides are included because API callers can provide
// the generic parser_engine_overrides map directly.
func validateParserEngineOverrideURLs(overrides map[string]string) error {
	for _, key := range parserOutboundURLKeys {
		rawURL := strings.TrimSpace(overrides[key])
		if rawURL == "" {
			continue
		}
		if err := secutils.ValidateURLForSSRF(rawURL); err != nil {
			return fmt.Errorf("%s failed SSRF validation: %w", key, err)
		}
	}
	return nil
}

// ValidateUploadParserBYOOutboundURLs applies the fork cloud-only policy to
// the BYO parser URL keys a caller supplied per-upload (paddleocr_vl_endpoint,
// paddleocr_vl_cloud_base_url, odl_hybrid_url). Only the user-supplied map is
// checked — tenant-level values may legitimately hold internal endpoints set
// by a system administrator. No-op for system-admin callers.
func ValidateUploadParserBYOOutboundURLs(ctx context.Context, uploadOverrides map[string]string) error {
	if types.IsSystemAdminFromContext(ctx) {
		return nil
	}
	for _, key := range parserBYOOutboundURLKeys {
		rawURL := strings.TrimSpace(uploadOverrides[key])
		if rawURL == "" {
			continue
		}
		if err := ValidateUserConfiguredOutboundURL(ctx, rawURL); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
	}
	return nil
}
