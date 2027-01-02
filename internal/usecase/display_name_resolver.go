package usecase

import "context"

// LookupCachedDisplayNames returns a best-effort users_cache lookup.
// Cache misses, a nil identity, or repository errors yield an empty map.
// Display names are not refreshed from the API.
func LookupCachedDisplayNames(identity *IdentityUseCase) LookupDisplayNamesFunc {
	return func(ctx context.Context, vrcUserIDs []string) map[string]string {
		out := make(map[string]string)
		if identity == nil {
			return out
		}
		m, err := identity.CachedDisplayNamesByVRCUserIDs(ctx, vrcUserIDs)
		if err != nil || m == nil {
			return out
		}
		return m
	}
}
