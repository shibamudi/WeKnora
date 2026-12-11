package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

// Owner-role rejection for invitation endpoints: no caller — not even
// the workspace owner — may grant the owner role through a direct
// invitation or a share link. Ownership changes only via member
// promotion. Non-owner roles stay open to the Admin-relaxed routes.

type hierarchyUserSvc struct {
	interfaces.UserService
	user *types.User
}

func (s *hierarchyUserSvc) GetUserByUsername(_ context.Context, _ string) (*types.User, error) {
	return s.user, nil
}

func (s *hierarchyUserSvc) GetUserByID(_ context.Context, _ string) (*types.User, error) {
	return nil, nil
}

type hierarchyInvitationSvc struct {
	interfaces.TenantInvitationService
	created bool
}

func (s *hierarchyInvitationSvc) Create(
	_ context.Context, tenantID uint64, userID string, role types.TenantRole, _ *string, _ string,
) (*types.TenantInvitation, error) {
	s.created = true
	return &types.TenantInvitation{
		ID:            2,
		TenantID:      tenantID,
		InviteeUserID: userID,
		Role:          role,
		Status:        types.TenantInvitationStatusPending,
	}, nil
}

func (s *hierarchyInvitationSvc) CreateShareLink(
	_ context.Context, tenantID uint64, role types.TenantRole, _ *string, _ string,
) (*types.TenantInvitation, string, error) {
	s.created = true
	return &types.TenantInvitation{
		ID:       3,
		TenantID: tenantID,
		Role:     role,
		Status:   types.TenantInvitationStatusPending,
	}, "tok", nil
}

func newHierarchyTestRouter(h *TenantInvitationHandler, role types.TenantRole) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		ctx := types.WithCaller(c.Request.Context(), types.Caller{
			TenantID: 7,
			UserID:   "u-caller",
			Role:     role,
		})
		c.Request = c.Request.WithContext(ctx)
	}, errorCapture())
	r.POST("/tenants/:id/invitations", h.CreateInvitation)
	r.POST("/tenants/:id/invite-links", h.CreateInviteLink)
	return r
}

func postHierarchy(t *testing.T, r *gin.Engine, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestCreateInvitation_AdminCannotGrantOwnerRole(t *testing.T) {
	invites := &hierarchyInvitationSvc{}
	h := &TenantInvitationHandler{
		invitationService: invites,
		userService: &hierarchyUserSvc{
			user: &types.User{ID: "u-bob", Email: "bob@x.com", Username: "bob"},
		},
	}
	r := newHierarchyTestRouter(h, types.TenantRoleAdmin)

	w := postHierarchy(t, r, "/tenants/7/invitations", `{"user_id":"bob","role":"owner"}`)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s, want 403", w.Code, w.Body.String())
	}
	if invites.created {
		t.Fatal("owner-role invite from an admin must not reach the service layer")
	}
}

func TestCreateInvitation_OwnerRoleRejectedEvenForOwner(t *testing.T) {
	invites := &hierarchyInvitationSvc{}
	h := &TenantInvitationHandler{
		invitationService: invites,
		userService: &hierarchyUserSvc{
			user: &types.User{ID: "u-bob", Email: "bob@x.com", Username: "bob"},
		},
	}
	r := newHierarchyTestRouter(h, types.TenantRoleOwner)

	w := postHierarchy(t, r, "/tenants/7/invitations", `{"user_id":"bob","role":"owner"}`)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s, want 403", w.Code, w.Body.String())
	}
	if invites.created {
		t.Fatal("owner-role invite must not reach the service layer, even from the workspace owner")
	}
}

func TestCreateInvitation_AdminCanGrantSubOwnerRoles(t *testing.T) {
	invites := &hierarchyInvitationSvc{}
	h := &TenantInvitationHandler{
		invitationService: invites,
		userService: &hierarchyUserSvc{
			user: &types.User{ID: "u-bob", Email: "bob@x.com", Username: "bob"},
		},
	}
	r := newHierarchyTestRouter(h, types.TenantRoleAdmin)

	w := postHierarchy(t, r, "/tenants/7/invitations", `{"user_id":"bob","role":"admin"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s, want 201", w.Code, w.Body.String())
	}
}

func TestCreateInviteLink_AdminCannotGrantOwnerRole(t *testing.T) {
	invites := &hierarchyInvitationSvc{}
	h := &TenantInvitationHandler{
		invitationService: invites,
		userService:       &hierarchyUserSvc{},
	}
	r := newHierarchyTestRouter(h, types.TenantRoleAdmin)

	w := postHierarchy(t, r, "/tenants/7/invite-links", `{"role":"owner"}`)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s, want 403", w.Code, w.Body.String())
	}
	if invites.created {
		t.Fatal("owner-granting share link from an admin must not reach the service layer")
	}
}

func TestCreateInviteLink_OwnerRoleRejectedEvenForOwner(t *testing.T) {
	invites := &hierarchyInvitationSvc{}
	h := &TenantInvitationHandler{
		invitationService: invites,
		userService:       &hierarchyUserSvc{},
	}
	r := newHierarchyTestRouter(h, types.TenantRoleOwner)

	w := postHierarchy(t, r, "/tenants/7/invite-links", `{"role":"owner"}`)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s, want 403", w.Code, w.Body.String())
	}
	if invites.created {
		t.Fatal("owner-granting share link must not reach the service layer, even from the workspace owner")
	}
}
