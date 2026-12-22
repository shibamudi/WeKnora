package access

import (
	"context"

	"github.com/Tencent/WeKnora/internal/config"
	"github.com/Tencent/WeKnora/internal/types"
)

// IsCrossTenantSuperuser reports whether the caller's user attribute and the
// cluster-wide flag both allow bypassing workspace role gates. API-key and
// resource-scope authorization remain separate checks.
//
// Local fork: a system administrator (is_system_admin) is authorised
// unconditionally. The EnableCrossTenantAccess flag was built to gate the
// CanAccessAllTenants attribute, not the platform-admin role, and campus
// deployments need SystemAdmin to manage every workspace from the UI and the
// API without also flipping attribute rows in the database.
func IsCrossTenantSuperuser(ctx context.Context, cfg *config.Config) bool {
	if types.IsSystemAdminFromContext(ctx) {
		return true
	}
	if cfg == nil || cfg.Tenant == nil || !cfg.Tenant.EnableCrossTenantAccess {
		return false
	}
	u, ok := ctx.Value(types.UserContextKey).(*types.User)
	return ok && u != nil && u.CanAccessAllTenants
}
