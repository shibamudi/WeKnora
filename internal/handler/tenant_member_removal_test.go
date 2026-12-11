package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

// Remove-own-invitee gate: removal is Admin+ at the route, but an Admin
// may only remove members whose membership records them as the inviter
// and who are not (promoted to) Owner. Owners are unrestricted.

type removalMemberSvc struct {
	interfaces.TenantMemberService
	membership    *types.TenantMember
	removeCalled  bool
	removedUserID string
}

func (s *removalMemberSvc) GetMembership(
	_ context.Context, _ string, _ uint64,
) (*types.TenantMember, error) {
	return s.membership, nil
}

func (s *removalMemberSvc) RemoveMember(_ context.Context, userID string, _ uint64) error {
	s.removeCalled = true
	s.removedUserID = userID
	return nil
}

func newRemovalTestRouter(h *TenantMemberHandler, callerRole types.TenantRole) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		ctx := types.WithCaller(c.Request.Context(), types.Caller{
			TenantID: 7,
			UserID:   "u-admin",
			Role:     callerRole,
		})
		// The handler gate reads the legacy UserID key for the caller
		// id and TenantRoleContextKey for the role; the production
		// auth middleware sets all of them.
		ctx = context.WithValue(ctx, types.UserIDContextKey, "u-admin")
		ctx = context.WithValue(ctx, types.TenantRoleContextKey, callerRole)
		c.Request = c.Request.WithContext(ctx)
	}, errorCapture())
	r.DELETE("/tenants/:id/members/:user_id", h.RemoveMember)
	return r
}

func deleteRemoval(t *testing.T, r *gin.Engine, userID string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodDelete, "/tenants/7/members/"+userID, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRemoveMember_AdminRemovesOwnInvitee(t *testing.T) {
	svc := &removalMemberSvc{membership: &types.TenantMember{
		UserID: "u-invited", Role: types.TenantRoleContributor,
		InvitedBy: strPtr("u-admin"),
	}}
	h := &TenantMemberHandler{memberService: svc}
	r := newRemovalTestRouter(h, types.TenantRoleAdmin)

	w := deleteRemoval(t, r, "u-invited")
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s, want 200", w.Code, w.Body.String())
	}
	if !svc.removeCalled || svc.removedUserID != "u-invited" {
		t.Fatalf("expected removal of u-invited, removeCalled=%v", svc.removeCalled)
	}
}

func TestRemoveMember_AdminCannotRemoveSomeoneElsesInvitee(t *testing.T) {
	svc := &removalMemberSvc{membership: &types.TenantMember{
		UserID: "u-other", Role: types.TenantRoleContributor,
		InvitedBy: strPtr("u-owner"),
	}}
	h := &TenantMemberHandler{memberService: svc}
	r := newRemovalTestRouter(h, types.TenantRoleAdmin)

	w := deleteRemoval(t, r, "u-other")
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s, want 403", w.Code, w.Body.String())
	}
	if svc.removeCalled {
		t.Fatal("must not reach the service layer")
	}
}

func TestRemoveMember_AdminCannotRemoveSyntheticInviterRows(t *testing.T) {
	// invited_by NULL (service/synthetic actors) — only Owners touch those.
	svc := &removalMemberSvc{membership: &types.TenantMember{
		UserID: "u-sys", Role: types.TenantRoleContributor, InvitedBy: nil,
	}}
	h := &TenantMemberHandler{memberService: svc}
	r := newRemovalTestRouter(h, types.TenantRoleAdmin)

	w := deleteRemoval(t, r, "u-sys")
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s, want 403", w.Code, w.Body.String())
	}
	if svc.removeCalled {
		t.Fatal("must not reach the service layer")
	}
}

func TestRemoveMember_AdminCannotRemovePromotedOwner(t *testing.T) {
	// Invited by the admin, but promoted to Owner afterwards —
	// ownership outranks the inviter chain.
	svc := &removalMemberSvc{membership: &types.TenantMember{
		UserID: "u-promoted", Role: types.TenantRoleOwner,
		InvitedBy: strPtr("u-admin"),
	}}
	h := &TenantMemberHandler{memberService: svc}
	r := newRemovalTestRouter(h, types.TenantRoleAdmin)

	w := deleteRemoval(t, r, "u-promoted")
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s, want 403", w.Code, w.Body.String())
	}
	if svc.removeCalled {
		t.Fatal("must not reach the service layer")
	}
}

func TestRemoveMember_OwnerRemovesAnyone(t *testing.T) {
	svc := &removalMemberSvc{membership: &types.TenantMember{
		UserID: "u-anyone", Role: types.TenantRoleContributor,
		InvitedBy: strPtr("u-someone-else"),
	}}
	h := &TenantMemberHandler{memberService: svc}
	r := newRemovalTestRouter(h, types.TenantRoleOwner)

	w := deleteRemoval(t, r, "u-anyone")
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s, want 200", w.Code, w.Body.String())
	}
	if !svc.removeCalled {
		t.Fatal("owner removal must reach the service layer")
	}
}

func strPtr(s string) *string { return &s }
