package domain_test

import (
	"testing"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestSource_ConfirmReject(t *testing.T) {
	s := &domain.Source{Status: domain.SourceStatusUnconfirmed}
	assert.NoError(t, s.Confirm())
	assert.Equal(t, domain.SourceStatusConfirmed, s.Status)
	assert.ErrorIs(t, s.Confirm(), domain.ErrConflict)
	assert.NoError(t, s.Reject())
	assert.ErrorIs(t, s.Reject(), domain.ErrConflict)
}

func TestSource_IsExpiredAt(t *testing.T) {
	exp := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	s := &domain.Source{Authorization: domain.AuthorizationScope{ExpiresAt: &exp}}
	assert.False(t, s.IsExpiredAt(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)))
	assert.True(t, s.IsExpiredAt(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)))
	s.Authorization.ExpiresAt = nil
	assert.False(t, s.IsExpiredAt(time.Now().Add(72*time.Hour)))
}

func TestAsset_DeprecateMerge(t *testing.T) {
	a := &domain.Asset{ID: "a1", Status: domain.AssetStatusActive}
	target := "target-id"
	assert.ErrorIs(t, a.MergeInto("a1"), domain.ErrInvalidArgument)
	assert.NoError(t, a.MergeInto(target))
	assert.Equal(t, domain.AssetStatusMerged, a.Status)
	assert.NotNil(t, a.MergedInto)
	assert.ErrorIs(t, a.MergeInto(target), domain.ErrConflict)

	b := &domain.Asset{ID: "b1", Status: domain.AssetStatusActive}
	assert.NoError(t, b.Deprecate())
	assert.ErrorIs(t, b.Deprecate(), domain.ErrConflict)
}

func TestAsset_EffectiveColors(t *testing.T) {
	a := &domain.Asset{DominantColors: []string{"#000", "#fff"}}
	assert.Equal(t, []string{"#000", "#fff"}, a.EffectiveColors())
	a.OverrideColors([]string{"#abc"})
	assert.Equal(t, []string{"#abc"}, a.EffectiveColors())
}

func TestScheme_StateTransitions(t *testing.T) {
	s := &domain.Scheme{Status: domain.SchemeStatusDraft}
	assert.ErrorIs(t, s.Approve(), domain.ErrInvalidTransition)
	assert.NoError(t, s.Submit())
	assert.Equal(t, domain.SchemeStatusSubmitted, s.Status)
	assert.ErrorIs(t, s.Submit(), domain.ErrInvalidTransition)
	assert.NoError(t, s.Approve())
	assert.Equal(t, domain.SchemeStatusApproved, s.Status)
	assert.NoError(t, s.Archive())
	assert.ErrorIs(t, s.Archive(), domain.ErrConflict)

	r := &domain.Scheme{Status: domain.SchemeStatusSubmitted}
	assert.NoError(t, r.Reject())
	assert.ErrorIs(t, r.Reject(), domain.ErrInvalidTransition)
}

func TestScheme_CanIncludeAsset_Boundaries(t *testing.T) {
	now := time.Now().UTC()
	exp := now.Add(-1 * time.Hour)
	scheme := &domain.Scheme{}

	// 1. Deprecated asset rejected
	a := &domain.Asset{Status: domain.AssetStatusDeprecated}
	src := &domain.Source{Status: domain.SourceStatusConfirmed}
	assert.ErrorIs(t, scheme.CanIncludeAsset(a, src, now), domain.ErrInvalidArgument)

	// 2. Merged asset rejected
	a = &domain.Asset{Status: domain.AssetStatusMerged}
	assert.ErrorIs(t, scheme.CanIncludeAsset(a, src, now), domain.ErrInvalidArgument)

	// 3. Unconfirmed source rejected
	a = &domain.Asset{Status: domain.AssetStatusActive}
	src = &domain.Source{Status: domain.SourceStatusUnconfirmed}
	assert.ErrorIs(t, scheme.CanIncludeAsset(a, src, now), domain.ErrUnconfirmedSource)

	// 4. Expired authorization rejected
	src = &domain.Source{Status: domain.SourceStatusConfirmed, Authorization: domain.AuthorizationScope{ExpiresAt: &exp}}
	assert.ErrorIs(t, scheme.CanIncludeAsset(a, src, now), domain.ErrExpiredAuthorization)

	// 5. Active asset + confirmed + non-expired = OK
	src = &domain.Source{Status: domain.SourceStatusConfirmed}
	assert.NoError(t, scheme.CanIncludeAsset(a, src, now))
}

func TestExport_StateTransitions(t *testing.T) {
	now := time.Now().UTC()
	later := now.Add(24 * time.Hour)
	e := &domain.ExportApplication{
		Status:     domain.ExportStatusPending,
		ValidFrom:  now,
		ValidUntil: later,
	}
	assert.ErrorIs(t, e.Issue("package", now), domain.ErrInvalidTransition)
	assert.NoError(t, e.Approve("reviewer-1", now))
	assert.ErrorIs(t, e.Approve("reviewer-2", now), domain.ErrInvalidTransition)
	assert.NoError(t, e.Issue("package-key", now))
	assert.NoError(t, e.Revoke())
	assert.ErrorIs(t, e.Revoke(), domain.ErrInvalidTransition)

	expired := now.Add(-1 * time.Hour)
	e2 := &domain.ExportApplication{
		Status:     domain.ExportStatusPending,
		ValidFrom:  now.Add(-2 * time.Hour),
		ValidUntil: expired,
	}
	assert.ErrorIs(t, e2.Approve("reviewer", now), domain.ErrExpiredAuthorization)
}

func TestUser_RolePermissions(t *testing.T) {
	admin := &domain.User{Role: domain.RoleAdmin}
	assert.True(t, admin.CanApproveExport())
	assert.True(t, admin.CanMergeAsset())
	assert.True(t, admin.CanDeprecateAsset())

	designer := &domain.User{Role: domain.RoleDesigner}
	assert.True(t, designer.CanSubmitScheme())
	assert.False(t, designer.CanApproveScheme())
	assert.False(t, designer.CanApproveExport())
	assert.False(t, designer.CanMergeAsset())

	reviewer := &domain.User{Role: domain.RoleReviewer}
	assert.True(t, reviewer.CanApproveScheme())
	assert.True(t, reviewer.CanReviewExport())
	assert.False(t, reviewer.CanApproveExport())

	visitor := &domain.User{Role: domain.RoleVisitor}
	assert.False(t, visitor.CanSubmitScheme())
	assert.False(t, visitor.CanCreateAsset())
	assert.False(t, visitor.CanManageColorCard())
}
