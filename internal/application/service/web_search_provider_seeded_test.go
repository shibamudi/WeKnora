package service

import (
	"context"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"

	"github.com/stretchr/testify/require"
)

type stubWebSearchProviderRepo struct {
	existing *types.WebSearchProviderEntity
	deleted  bool
	updated  bool
}

func (r *stubWebSearchProviderRepo) Create(context.Context, *types.WebSearchProviderEntity) error {
	return nil
}

func (r *stubWebSearchProviderRepo) GetByID(_ context.Context, _ uint64, id string) (*types.WebSearchProviderEntity, error) {
	if r.existing != nil && r.existing.ID == id {
		return r.existing, nil
	}
	return nil, nil
}

func (r *stubWebSearchProviderRepo) GetDefault(context.Context, uint64) (*types.WebSearchProviderEntity, error) {
	return nil, nil
}

func (r *stubWebSearchProviderRepo) List(context.Context, uint64) ([]*types.WebSearchProviderEntity, error) {
	return nil, nil
}

func (r *stubWebSearchProviderRepo) Update(_ context.Context, _ *types.WebSearchProviderEntity) error {
	r.updated = true
	return nil
}

func (r *stubWebSearchProviderRepo) PatchSettings(_ context.Context, _ *types.WebSearchProviderEntity, _ []string) error {
	return nil
}

func (r *stubWebSearchProviderRepo) Delete(_ context.Context, _ uint64, _ string) error {
	r.deleted = true
	return nil
}

var _ interfaces.WebSearchProviderRepository = (*stubWebSearchProviderRepo)(nil)

func seededProviderFixture(seeded bool) *types.WebSearchProviderEntity {
	return &types.WebSearchProviderEntity{
		ID:       "provider-1",
		TenantID: 42,
		Name:     "bocha",
		Provider: types.WebSearchProviderTypeBocha,
		Seeded:   seeded,
	}
}

func TestSeededProviderMutationRejectedForNonAdmin(t *testing.T) {
	repo := &stubWebSearchProviderRepo{existing: seededProviderFixture(true)}
	svc := NewWebSearchProviderService(repo)
	ctx := context.Background()

	err := svc.UpdateProvider(ctx, &types.WebSearchProviderEntity{
		ID: "provider-1", TenantID: 42, Name: "bocha", Provider: types.WebSearchProviderTypeBocha,
		Parameters: types.WebSearchProviderParameters{APIKey: "fixture-key"},
	})
	require.Error(t, err)
	require.False(t, repo.updated)

	_, err = svc.UpdateProviderCredentials(ctx, 42, "provider-1", strPtr("rotated"))
	require.Error(t, err)

	err = svc.ClearProviderCredential(ctx, 42, "provider-1", "api_key")
	require.Error(t, err)

	err = svc.DeleteProvider(ctx, 42, "provider-1")
	require.Error(t, err)
	require.False(t, repo.deleted)
}

func TestSeededProviderMutationAllowedForSystemAdmin(t *testing.T) {
	repo := &stubWebSearchProviderRepo{existing: seededProviderFixture(true)}
	svc := NewWebSearchProviderService(repo)
	ctx := sysAdminContext()

	err := svc.UpdateProvider(ctx, &types.WebSearchProviderEntity{
		ID: "provider-1", TenantID: 42, Name: "bocha", Provider: types.WebSearchProviderTypeBocha,
		Parameters: types.WebSearchProviderParameters{APIKey: "fixture-key"},
	})
	require.NoError(t, err)
	require.True(t, repo.updated)

	err = svc.DeleteProvider(ctx, 42, "provider-1")
	require.NoError(t, err)
	require.True(t, repo.deleted)
}

func TestUserCreatedProviderUnaffectedBySeededGuard(t *testing.T) {
	repo := &stubWebSearchProviderRepo{existing: seededProviderFixture(false)}
	svc := NewWebSearchProviderService(repo)
	ctx := context.Background()

	err := svc.UpdateProvider(ctx, &types.WebSearchProviderEntity{
		ID: "provider-1", TenantID: 42, Name: "bocha", Provider: types.WebSearchProviderTypeBocha,
		Parameters: types.WebSearchProviderParameters{APIKey: "fixture-key"},
	})
	require.NoError(t, err)
	require.True(t, repo.updated)
}

func TestProviderBYOURLsCloudOnlyPolicy(t *testing.T) {
	withSSRFWhitelist(t, "minio")
	svc := NewWebSearchProviderService(&stubWebSearchProviderRepo{})
	ctx := context.Background()

	// Self-hosted engine base URL at a whitelisted internal host: rejected.
	err := svc.CreateProvider(ctx, &types.WebSearchProviderEntity{
		TenantID: 42, Name: "internal-searxng", Provider: types.WebSearchProviderTypeSearxng,
		Parameters: types.WebSearchProviderParameters{BaseURL: "http://minio:8888"},
	})
	require.Error(t, err)

	// Proxy URL at a whitelisted internal host: rejected.
	err = svc.CreateProvider(ctx, &types.WebSearchProviderEntity{
		TenantID: 42, Name: "tavish", Provider: types.WebSearchProviderTypeTavily,
		Parameters: types.WebSearchProviderParameters{APIKey: "k", ProxyURL: "http://minio:3128"},
	})
	require.Error(t, err)

	// System admin may register internal endpoints on purpose.
	err = svc.CreateProvider(sysAdminContext(), &types.WebSearchProviderEntity{
		TenantID: 42, Name: "internal-searxng", Provider: types.WebSearchProviderTypeSearxng,
		Parameters: types.WebSearchProviderParameters{BaseURL: "http://minio:8888"},
	})
	require.NoError(t, err)
}

func strPtr(s string) *string { return &s }
