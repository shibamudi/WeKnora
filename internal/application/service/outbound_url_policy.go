package service

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	secutils "github.com/Tencent/WeKnora/internal/utils"

	"github.com/Tencent/WeKnora/internal/types"
)

// ValidateUserConfiguredOutboundURL enforces the fork policy that URLs
// submitted by non-system-admin callers must point at public cloud services.
//
// It runs the standard SSRF validation (which rejects loopback, private
// ranges, bare IPs and hostnames resolving to private addresses) and then,
// for non-system-admin callers, additionally rejects hosts that are exempted
// via the SSRF whitelist: whitelisted entries exist so the deployment itself
// can reach internal services, and a workspace admin must not be able to
// point user-configured resources (storage backends, vector stores, web
// search providers, parser BYO endpoints) at deployment-internal addresses
// such as docker service names. System administrators are exempt from the
// second check — they manage the deployment and may register internal
// resources on purpose.
func ValidateUserConfiguredOutboundURL(ctx context.Context, rawURL string) error {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return nil
	}
	if err := secutils.ValidateURLForSSRF(trimmed); err != nil {
		return fmt.Errorf("%w", err)
	}
	if types.IsSystemAdminFromContext(ctx) {
		return nil
	}
	normalized := trimmed
	if !strings.Contains(normalized, "://") {
		normalized = "https://" + normalized
	}
	parsed, err := url.Parse(normalized)
	if err != nil || parsed.Hostname() == "" {
		// ValidateURLForSSRF already accepted it; a parse failure here is
		// unreachable, but fail closed anyway.
		return fmt.Errorf("invalid URL: no hostname")
	}
	if secutils.IsSSRFWhitelisted(parsed.Hostname()) {
		return fmt.Errorf(
			"address %q is a deployment-internal (whitelisted) host and can only be configured by a system administrator",
			parsed.Hostname())
	}
	return nil
}
