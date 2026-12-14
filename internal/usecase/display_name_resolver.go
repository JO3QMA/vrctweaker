package usecase

import (
	"context"
	"strings"
)

// IdentityDisplayNameResolver uses users_cache display names.
type IdentityDisplayNameResolver struct {
	identity *IdentityUseCase
}

// NewIdentityDisplayNameResolver wires identity cache lookup.
func NewIdentityDisplayNameResolver(identity *IdentityUseCase) *IdentityDisplayNameResolver {
	return &IdentityDisplayNameResolver{identity: identity}
}

// LookupDisplayName returns cached display name or empty string.
func (r *IdentityDisplayNameResolver) LookupDisplayName(ctx context.Context, vrcUserID string) string {
	if r == nil || r.identity == nil {
		return ""
	}
	row, err := r.identity.CachedUserByVRCUserID(ctx, strings.TrimSpace(vrcUserID))
	if err != nil || row == nil {
		return ""
	}
	return strings.TrimSpace(row.DisplayName)
}
