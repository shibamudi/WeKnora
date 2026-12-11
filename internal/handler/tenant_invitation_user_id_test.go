package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	apprepo "github.com/Tencent/WeKnora/internal/application/repository"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

// user_id (trusted identity) invitation paths: an unknown id yields a
// deferred invitation (no account provisioning), a known id falls
// through to the stock direct flow, and the email field no longer
// exists on the request.

type userIDUserSvc struct {
	interfaces.UserService
	byUsername map[string]*types.User
}

func (s *userIDUserSvc) GetUserByUsername(_ context.Context, username string) (*types.User, error) {
	if u, ok := s.byUsername[username]; ok {
		return u, nil
	}
	return nil, apprepo.ErrUserNotFound
}

func (s *userIDUserSvc) GetUserByID(_ context.Context, _ string) (*types.User, error) {
	return nil, nil
}

type userIDInvitationSvc struct {
	interfaces.TenantInvitationService
	createCalls   int
	deferredCalls int
	lastDeferred  *types.TenantInvitation
	listRows      []*types.TenantInvitation
}

func (s *userIDInvitationSvc) Create(
	_ context.Context, tenantID uint64, userID string, role types.TenantRole, _ *string, _ string,
) (*types.TenantInvitation, error) {
	s.createCalls++
	return &types.TenantInvitation{
		ID:            10,
		TenantID:      tenantID,
		InviteeUserID: userID,
		Role:          role,
		Status:        types.TenantInvitationStatusPending,
	}, nil
}

func (s *userIDInvitationSvc) CreateDeferred(
	_ context.Context, tenantID uint64, trustedID string, role types.TenantRole, _ *string, _ string,
) (*types.TenantInvitation, error) {
	s.deferredCalls++
	s.lastDeferred = &types.TenantInvitation{
		ID:               11,
		TenantID:         tenantID,
		InviteeTrustedID: trustedID,
		Role:             role,
		Status:           types.TenantInvitationStatusPending,
	}
	return s.lastDeferred, nil
}

func (s *userIDInvitationSvc) ListTenantInvitationsPage(
	_ context.Context, _ uint64, _ bool, _, _ int,
) ([]*types.TenantInvitation, int64, error) {
	return s.listRows, int64(len(s.listRows)), nil
}

func (s *userIDUserSvc) GetUsersByIDs(_ context.Context, _ []string) (map[string]*types.User, error) {
	return map[string]*types.User{}, nil
}

func newUserIDTestRouter(h *TenantInvitationHandler, callerRole types.TenantRole) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		ctx := types.WithCaller(c.Request.Context(), types.Caller{
			TenantID: 7,
			UserID:   "u-caller",
			Role:     callerRole,
		})
		// TenantRoleFromContext reads this key, not the Caller struct;
		// the production auth middleware sets both.
		ctx = context.WithValue(ctx, types.TenantRoleContextKey, callerRole)
		c.Request = c.Request.WithContext(ctx)
	}, errorCapture())
	r.POST("/tenants/:id/invitations", h.CreateInvitation)
	r.GET("/tenants/:id/invitations", h.ListTenantInvitations)
	return r
}

func postUserIDInvite(t *testing.T, r *gin.Engine, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/tenants/7/invitations", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestCreateInvitation_UnknownUserIDCreatesDeferredInvitation(t *testing.T) {
	invites := &userIDInvitationSvc{}
	h := &TenantInvitationHandler{
		invitationService: invites,
		userService: &userIDUserSvc{
			byUsername: map[string]*types.User{},
		},
	}
	r := newUserIDTestRouter(h, types.TenantRoleOwner)

	w := postUserIDInvite(t, r, `{"user_id":"202184000428","role":"contributor"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s, want 201", w.Code, w.Body.String())
	}
	if invites.deferredCalls != 1 {
		t.Fatalf("want one deferred create, got %d", invites.deferredCalls)
	}
	if invites.createCalls != 0 {
		t.Fatalf("unknown user_id must not reach the direct-invite flow")
	}
	if invites.lastDeferred == nil || invites.lastDeferred.InviteeTrustedID != "202184000428" {
		t.Fatalf("deferred row must carry the trusted id, got %+v", invites.lastDeferred)
	}
	if !bytes.Contains(w.Body.Bytes(), []byte(`"invitee_trusted_id":"202184000428"`)) {
		t.Fatalf("response must expose invitee_trusted_id, body=%s", w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte(`"is_share_link":true`)) {
		t.Fatalf("deferred row must not be flagged as a share link, body=%s", w.Body.String())
	}
}

func TestCreateInvitation_UnknownUserIDSkipsAutoAccept(t *testing.T) {
	// Auto-accept requires a user row; a deferred invitee has none, so
	// the row must stay pending regardless of the tenant switch.
	invites := &userIDInvitationSvc{}
	members := &autoAcceptMemberSvc{}
	setting := &autoAcceptSettingSvc{enabled: true}
	h := &TenantInvitationHandler{
		invitationService: invites,
		userService: &userIDUserSvc{
			byUsername: map[string]*types.User{},
		},
		memberService:    members,
		systemSettingSvc: setting,
	}
	r := newUserIDTestRouter(h, types.TenantRoleOwner)

	w := postUserIDInvite(t, r, `{"user_id":"202184000428","role":"contributor"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s, want 201", w.Code, w.Body.String())
	}
	if members.addCalled {
		t.Fatal("auto-accept must not add a member for a deferred invitee")
	}
	if invites.deferredCalls != 1 {
		t.Fatalf("want the deferred path, got %d calls", invites.deferredCalls)
	}
}

func TestCreateInvitation_KnownUserIDUsesDirectFlow(t *testing.T) {
	invites := &userIDInvitationSvc{}
	alice := &types.User{ID: "u-alice", Email: "alice@x.com", Username: "202184000428"}
	h := &TenantInvitationHandler{
		invitationService: invites,
		userService: &userIDUserSvc{
			byUsername: map[string]*types.User{"202184000428": alice},
		},
	}
	r := newUserIDTestRouter(h, types.TenantRoleOwner)

	w := postUserIDInvite(t, r, `{"user_id":"202184000428","role":"viewer"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s, want 201", w.Code, w.Body.String())
	}
	if invites.createCalls != 1 {
		t.Fatalf("known user_id must use the direct-invite flow")
	}
	if invites.deferredCalls != 0 {
		t.Fatalf("known user_id must not create a deferred row")
	}
}

func TestCreateInvitation_UserIDRequired_EmailFieldGone(t *testing.T) {
	invites := &userIDInvitationSvc{}
	alice := &types.User{ID: "u-alice", Email: "alice@x.com", Username: "202184000428"}
	h := &TenantInvitationHandler{
		invitationService: invites,
		userService: &userIDUserSvc{
			byUsername: map[string]*types.User{"202184000428": alice},
		},
	}
	r := newUserIDTestRouter(h, types.TenantRoleOwner)

	// The fork dropped email addressing; an email-only body must not
	// silently resolve anyone — user_id is required.
	if w := postUserIDInvite(t, r, `{"email":"alice@x.com","role":"viewer"}`); w.Code != http.StatusBadRequest {
		t.Fatalf("email-only: status=%d body=%s, want 400", w.Code, w.Body.String())
	}
	if w := postUserIDInvite(t, r, `{"role":"viewer"}`); w.Code != http.StatusBadRequest {
		t.Fatalf("no identifier: status=%d body=%s, want 400", w.Code, w.Body.String())
	}
	if invites.createCalls != 0 || invites.deferredCalls != 0 {
		t.Fatalf("invalid requests must not create invitations")
	}
}

func TestListTenantInvitations_AdminSeesNonOwnerLinkTokensOnly(t *testing.T) {
	rows := []*types.TenantInvitation{
		{ID: 1, TenantID: 7, Role: types.TenantRoleContributor, Status: types.TenantInvitationStatusPending, Token: "tok-contrib"},
		{ID: 2, TenantID: 7, Role: types.TenantRoleOwner, Status: types.TenantInvitationStatusPending, Token: "tok-owner"},
	}
	invites := &userIDInvitationSvc{listRows: rows}
	h := &TenantInvitationHandler{
		invitationService: invites,
		userService:       &userIDUserSvc{},
		configInfo:        nil,
	}

	// Admin caller: may re-copy links they could mint themselves
	// (non-owner roles) but must NOT see owner-granting link tokens.
	r := newUserIDTestRouter(h, types.TenantRoleAdmin)
	req := httptest.NewRequest(http.MethodGet, "/tenants/7/invitations", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !bytes.Contains([]byte(body), []byte("tok-contrib")) {
		t.Fatalf("admin must see the non-owner share-link token, body=%s", body)
	}
	if bytes.Contains([]byte(body), []byte("tok-owner")) {
		t.Fatalf("admin must NOT see the owner-granting link token, body=%s", body)
	}

	// Owner caller: sees every link token.
	r = newUserIDTestRouter(h, types.TenantRoleOwner)
	req = httptest.NewRequest(http.MethodGet, "/tenants/7/invitations", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	body = w.Body.String()
	if !bytes.Contains([]byte(body), []byte("tok-contrib")) || !bytes.Contains([]byte(body), []byte("tok-owner")) {
		t.Fatalf("owner must see all link tokens, body=%s", body)
	}
}
