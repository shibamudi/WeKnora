package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/config"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

// trustedUserService resolves a fixed user for trusted-header lookups and
// fails the test if the request falls through to JWT validation instead.
type trustedUserService struct {
	interfaces.UserService
	t    *testing.T
	user *types.User
}

func (s *trustedUserService) FindOrCreateTrustedHeaderUser(
	_ context.Context, userID, _ string,
) (*types.User, error) {
	if s.user == nil || s.user.ID != userID {
		s.t.Fatalf("FindOrCreateTrustedHeaderUser called for %q", userID)
	}
	return s.user, nil
}

func (s *trustedUserService) ValidateToken(context.Context, string) (*types.User, uint64, error) {
	s.t.Fatalf("a trusted-header request must not fall through to JWT validation")
	return nil, 0, nil
}

func cfgWithTrustedHeaders() *config.Config {
	cfg := cfgWithRBAC(true)
	cfg.Auth = &config.AuthConfig{TrustedHeaderAuth: &config.TrustedHeaderAuthConfig{
		Enabled:        true,
		UserIDHeader:   "X-External-User-ID",
		AutoCreateUser: true,
	}}
	return cfg
}

func runTrustedHeaderRequest(t *testing.T, header http.Header) (*gin.Context, int) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	var captured *gin.Context
	members := newFakeMemberService()
	members.seedActive("u1", 7, types.TenantRoleContributor)
	r.Use(Auth(
		&fakeTenantService{tenant: &types.Tenant{ID: 7}},
		&trustedUserService{t: t, user: &types.User{ID: "u1", TenantID: 7, IsActive: true}},
		members, nil, cfgWithTrustedHeaders(),
	))
	r.POST("/api/v1/sessions/:session_id/sandbox/terminal-ticket", func(c *gin.Context) {
		captured = c
		c.Status(http.StatusNoContent)
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions/s1/sandbox/terminal-ticket", nil)
	for k, v := range header {
		// Set canonicalizes the key; raw map assignment would leave
		// "X-External-User-ID" unfindable by Header.Get.
		for _, value := range v {
			req.Header.Add(k, value)
		}
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return captured, w.Code
}

func TestTrustedHeadersStripStashesPresentedAuthorization(t *testing.T) {
	captured, code := runTrustedHeaderRequest(t, http.Header{
		"X-External-User-ID": {"u1"},
		"Authorization":      {"Bearer jwt-from-trusted-session"},
	})
	if code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", code)
	}
	if got := captured.Request.Header.Get("Authorization"); got != "" {
		t.Fatalf("Authorization header must be stripped, got %q", got)
	}
	stashed, ok := captured.Get(ContextKeyPresentedAuthorization)
	if !ok {
		t.Fatalf("presented Authorization must be stashed on the gin context")
	}
	if s, isStr := stashed.(string); !isStr || s != "Bearer jwt-from-trusted-session" {
		t.Fatalf("stashed Authorization = %#v, want %q", stashed, "Bearer jwt-from-trusted-session")
	}
}

func TestTrustedHeadersNoStashWithoutAuthorization(t *testing.T) {
	captured, code := runTrustedHeaderRequest(t, http.Header{
		"X-External-User-ID": {"u1"},
	})
	if code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", code)
	}
	if _, ok := captured.Get(ContextKeyPresentedAuthorization); ok {
		t.Fatalf("no Authorization was presented, so nothing must be stashed")
	}
}
