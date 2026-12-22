package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/config"
	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

func tenantPolicyErrorCapture() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		if appErr, ok := c.Errors.Last().Err.(*apperrors.AppError); ok {
			c.JSON(appErr.HTTPCode, gin.H{"error": appErr})
		}
	}
}

type tenantPolicySettingService struct {
	interfaces.SystemSettingService
	enabled bool
}

func (s *tenantPolicySettingService) GetBool(context.Context, string, string, bool) bool {
	return s.enabled
}

func (s *tenantPolicySettingService) GetString(_ context.Context, _ string, _ string, def string) string {
	return def
}

func (s *tenantPolicySettingService) GetInt(_ context.Context, _ string, _ string, def int64) int64 {
	return def
}

type tenantPolicyUserService struct {
	interfaces.UserService
	user *types.User
}

func (s *tenantPolicyUserService) GetCurrentUser(context.Context) (*types.User, error) {
	return s.user, nil
}

func (s *tenantPolicyUserService) BuildLoginMemberships(context.Context, *types.User, *types.Tenant) []types.Membership {
	return []types.Membership{}
}

type tenantPolicyTenantService struct {
	interfaces.TenantService
	createCalls  int
	created      *types.Tenant
	existing     *types.Tenant
	updated      *types.Tenant
	profileCalls int
}

func (s *tenantPolicyTenantService) CreateTenant(_ context.Context, tenant *types.Tenant) (*types.Tenant, error) {
	s.createCalls++
	tenant.ID = 99
	s.created = tenant
	return tenant, nil
}

func (s *tenantPolicyTenantService) GetTenantByID(_ context.Context, id uint64) (*types.Tenant, error) {
	if s.existing != nil {
		return s.existing, nil
	}
	return &types.Tenant{ID: id, Name: "tenant", StorageQuota: 1024}, nil
}

func (s *tenantPolicyTenantService) UpdateTenant(_ context.Context, tenant *types.Tenant) (*types.Tenant, error) {
	s.updated = tenant
	return tenant, nil
}

func (s *tenantPolicyTenantService) UpdateTenantProfile(_ context.Context, id uint64, name, description *string) (*types.Tenant, error) {
	s.profileCalls++
	if s.existing != nil {
		if name != nil {
			s.existing.Name = *name
		}
		if description != nil {
			s.existing.Description = *description
		}
		return s.existing, nil
	}
	return &types.Tenant{ID: id}, nil
}

func TestCreateTenantRejectsRegularUserWhenSelfServiceDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tenants := &tenantPolicyTenantService{}
	h := &TenantHandler{
		service:          tenants,
		userService:      &tenantPolicyUserService{user: &types.User{ID: "regular-user"}},
		config:           &config.Config{Tenant: &config.TenantConfig{}},
		systemSettingSvc: &tenantPolicySettingService{enabled: false},
	}
	r := gin.New()
	r.Use(tenantPolicyErrorCapture())
	r.POST("/tenants", h.CreateTenant)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/tenants", bytes.NewBufferString(`{"name":"blocked"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if tenants.createCalls != 0 {
		t.Fatalf("CreateTenant called %d times, want 0", tenants.createCalls)
	}
	if !strings.Contains(w.Body.String(), `"code":2005`) {
		t.Fatalf("response missing typed disabled code: %s", w.Body.String())
	}
}

func TestCreateTenantAllowsCrossTenantSuperuserWhenSelfServiceDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tenants := &tenantPolicyTenantService{}
	h := &TenantHandler{
		service: tenants,
		userService: &tenantPolicyUserService{user: &types.User{
			ID:                  "super-user",
			TenantID:            1,
			CanAccessAllTenants: true,
		}},
		config:           &config.Config{Tenant: &config.TenantConfig{}},
		systemSettingSvc: &tenantPolicySettingService{enabled: false},
	}
	r := gin.New()
	r.Use(errorCapture())
	r.POST("/tenants", h.CreateTenant)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/tenants", bytes.NewBufferString(`{"name":"admin-created"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if tenants.createCalls != 1 {
		t.Fatalf("CreateTenant called %d times, want 1", tenants.createCalls)
	}
}

func TestAuthMeProjectsTenantCreationCapability(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &AuthHandler{
		userService: &tenantPolicyUserService{user: &types.User{
			ID:       "tenantless-user",
			Username: "tenantless",
			Email:    "tenantless@example.com",
		}},
		configInfo:       &config.Config{Tenant: &config.TenantConfig{}},
		systemSettingSvc: &tenantPolicySettingService{enabled: false},
	}
	r := gin.New()
	r.GET("/auth/me", h.GetCurrentUser)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/auth/me", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"can_create_tenant":false`) {
		t.Fatalf("response missing capability: %s", w.Body.String())
	}
}

// Local fork: SystemAdmin is a catalog manager, so the manual-creation
// channel stays open for them when self-service is off — with the full
// payload (storage_quota included) the attribute-based superuser path uses.
func TestCreateTenantAllowsSystemAdminWhenSelfServiceDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tenants := &tenantPolicyTenantService{}
	h := &TenantHandler{
		service:          tenants,
		userService:      &tenantPolicyUserService{user: &types.User{ID: "sys-admin", TenantID: 1, IsSystemAdmin: true}},
		config:           &config.Config{Tenant: &config.TenantConfig{}},
		systemSettingSvc: &tenantPolicySettingService{enabled: false},
	}
	r := gin.New()
	r.Use(errorCapture())
	r.POST("/tenants", h.CreateTenant)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/tenants",
		bytes.NewBufferString(`{"name":"admin-created","storage_quota":536870912}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if tenants.createCalls != 1 {
		t.Fatalf("CreateTenant called %d times, want 1", tenants.createCalls)
	}
	if tenants.created.StorageQuota != 536870912 {
		t.Fatalf("quota = %d, want 536870912 (admin full payload honored)", tenants.created.StorageQuota)
	}
}

func TestUpdateTenantQuotaResizeBySystemAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tenants := &tenantPolicyTenantService{
		existing: &types.Tenant{ID: 7, Name: "old", StorageQuota: 1024},
	}
	h := &TenantHandler{
		service:     tenants,
		userService: &tenantPolicyUserService{user: &types.User{ID: "sys-admin", IsSystemAdmin: true}},
		config:      &config.Config{Tenant: &config.TenantConfig{}},
	}
	r := gin.New()
	r.Use(errorCapture())
	r.PUT("/tenants/:id", h.UpdateTenant)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/tenants/7",
		bytes.NewBufferString(`{"storage_quota":2147483648}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if tenants.updated == nil {
		t.Fatal("full-column UpdateTenant was not called")
	}
	if tenants.updated.StorageQuota != 2147483648 {
		t.Fatalf("quota = %d, want 2147483648", tenants.updated.StorageQuota)
	}
	if tenants.updated.Name != "old" {
		t.Fatalf("name = %q, want preserved %q", tenants.updated.Name, "old")
	}
	if tenants.profileCalls != 0 {
		t.Fatalf("profile path used %d times, want 0", tenants.profileCalls)
	}
	if !strings.Contains(w.Body.String(), `"storage_quota":2147483648`) {
		t.Fatalf("response missing new quota: %s", w.Body.String())
	}
}

func TestUpdateTenantQuotaWithProfileFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tenants := &tenantPolicyTenantService{
		existing: &types.Tenant{ID: 7, Name: "old", StorageQuota: 1024},
	}
	h := &TenantHandler{
		service:     tenants,
		userService: &tenantPolicyUserService{user: &types.User{ID: "sys-admin", IsSystemAdmin: true}},
		config:      &config.Config{Tenant: &config.TenantConfig{}},
	}
	r := gin.New()
	r.Use(errorCapture())
	r.PUT("/tenants/:id", h.UpdateTenant)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/tenants/7",
		bytes.NewBufferString(`{"name":"renamed","storage_quota":4096}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if tenants.updated == nil || tenants.updated.Name != "renamed" || tenants.updated.StorageQuota != 4096 {
		t.Fatalf("combined update lost fields: %+v", tenants.updated)
	}
}

func TestUpdateTenantQuotaDeniedForRegularOwner(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tenants := &tenantPolicyTenantService{
		existing: &types.Tenant{ID: 7, Name: "t", StorageQuota: 1024},
	}
	h := &TenantHandler{
		service:     tenants,
		userService: &tenantPolicyUserService{user: &types.User{ID: "plain-owner"}},
		config:      &config.Config{Tenant: &config.TenantConfig{}},
	}
	r := gin.New()
	r.Use(errorCapture())
	r.PUT("/tenants/:id", h.UpdateTenant)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/tenants/7",
		bytes.NewBufferString(`{"storage_quota":536870912}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if tenants.updated != nil {
		t.Fatalf("regular owner must not reach UpdateTenant, got %+v", tenants.updated)
	}
}

func TestUpdateTenantQuotaNegativeRejected(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tenants := &tenantPolicyTenantService{existing: &types.Tenant{ID: 7, Name: "t"}}
	h := &TenantHandler{
		service:     tenants,
		userService: &tenantPolicyUserService{user: &types.User{ID: "sys-admin", IsSystemAdmin: true}},
		config:      &config.Config{Tenant: &config.TenantConfig{}},
	}
	r := gin.New()
	r.Use(errorCapture())
	r.PUT("/tenants/:id", h.UpdateTenant)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/tenants/7",
		bytes.NewBufferString(`{"storage_quota":-1}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("negative quota must 400, got %d body=%s", w.Code, w.Body.String())
	}
	if tenants.updated != nil {
		t.Fatalf("negative quota must not persist, got %+v", tenants.updated)
	}
}
