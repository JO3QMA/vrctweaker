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
	names := r.LookupDisplayNames(ctx, []string{vrcUserID})
	return names[strings.TrimSpace(vrcUserID)]
}

// LookupDisplayNames returns cached display names for the given user ids in one round trip.
func (r *IdentityDisplayNameResolver) LookupDisplayNames(ctx context.Context, vrcUserIDs []string) map[string]string {
	out := make(map[string]string)
	if r == nil || r.identity == nil {
		return out
	}
	m, err := r.identity.CachedDisplayNamesByVRCUserIDs(ctx, vrcUserIDs)
	if err != nil {
		return out
	}
	return m
}
