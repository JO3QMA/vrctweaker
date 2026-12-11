package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	"vrchat-tweaker/internal/domain/activity"
	"vrchat-tweaker/internal/domain/identity"
	"vrchat-tweaker/internal/infrastructure/vrchatapi"
)

// WorldMetadataStatus tells the UI how world API metadata was resolved.
type WorldMetadataStatus string

const (
	WorldMetadataStatusOK               WorldMetadataStatus = "ok"
	WorldMetadataStatusCached           WorldMetadataStatus = "cached"
	WorldMetadataStatusNotAuthenticated WorldMetadataStatus = "not_authenticated"
	WorldMetadataStatusSessionExpired   WorldMetadataStatus = "session_expired"
	WorldMetadataStatusUnavailable      WorldMetadataStatus = "unavailable"
)

// WorldMetadataBundle is local + optional VRChat API world metadata for the detail screen.
type WorldMetadataBundle struct {
	DisplayName   string
	Description   string
	Tags          []string
	ThumbnailURL  string
	LastVisitedAt *time.Time
	Status        WorldMetadataStatus
}

// SetWorldInfoRepo attaches persisted world_info for API metadata caching.
func (uc *IdentityUseCase) SetWorldInfoRepo(r worldInfoRepo) {
	uc.worldInfoRepo = r
}

// ResolveWorldMetadata returns cached or freshly fetched world metadata when logged in.
func (uc *IdentityUseCase) ResolveWorldMetadata(ctx context.Context, worldID string) (WorldMetadataBundle, error) {
	worldID = strings.TrimSpace(worldID)
	out := WorldMetadataBundle{Status: WorldMetadataStatusUnavailable}
	if worldID == "" {
		return out, nil
	}
	var local *activity.WorldInfo
	if uc.worldInfoRepo != nil {
		wi, err := uc.worldInfoRepo.GetByWorldID(ctx, worldID)
		if err != nil {
			return out, err
		}
		local = wi
	}
	out = bundleFromWorldInfo(local, WorldMetadataStatusUnavailable)
	if local != nil && worldInfoCacheFresh(local) {
		out.Status = WorldMetadataStatusCached
		return out, nil
	}
	if uc.apiClient.GetAuthToken() == "" {
		out.Status = WorldMetadataStatusNotAuthenticated
		return out, nil
	}
	w, err := uc.apiClient.GetWorld(ctx, worldID)
	if err != nil {
		switch {
		case errors.Is(err, vrchatapi.ErrNotAuthenticated):
			out.Status = WorldMetadataStatusNotAuthenticated
		case errors.Is(err, vrchatapi.ErrSessionExpired):
			out.Status = WorldMetadataStatusSessionExpired
		default:
			out.Status = WorldMetadataStatusUnavailable
			log.Printf("identity: GetWorld %s: %v", worldID, err)
		}
		return out, nil
	}
	now := time.Now().UTC()
	tagsJSON := ""
	if len(w.Tags) > 0 {
		b, marshalErr := json.Marshal(w.Tags)
		if marshalErr != nil {
			return out, marshalErr
		}
		tagsJSON = string(b)
	}
	thumb := strings.TrimSpace(w.ThumbnailImageURL)
	if thumb == "" {
		thumb = strings.TrimSpace(w.ImageURL)
	}
	apiBundle := bundleFromAPIWorld(w, thumb, local)
	if uc.worldInfoRepo != nil {
		if upsertErr := uc.worldInfoRepo.UpsertAPIMetadata(ctx, worldID, w.Name, w.Description, tagsJSON, thumb, now); upsertErr != nil {
			log.Printf("identity: UpsertAPIMetadata %s: %v", worldID, upsertErr)
			return apiBundle, nil
		}
		refreshed, getErr := uc.worldInfoRepo.GetByWorldID(ctx, worldID)
		if getErr != nil {
			log.Printf("identity: GetByWorldID after upsert %s: %v", worldID, getErr)
			return apiBundle, nil
		}
		local = refreshed
	}
	out = bundleFromWorldInfo(local, WorldMetadataStatusOK)
	mergeAPIMetadataIntoBundle(&out, w, thumb)
	out.Status = WorldMetadataStatusOK
	return out, nil
}

func bundleFromAPIWorld(w *vrchatapi.World, thumb string, local *activity.WorldInfo) WorldMetadataBundle {
	out := bundleFromWorldInfo(local, WorldMetadataStatusOK)
	if w != nil {
		mergeAPIMetadataIntoBundle(&out, w, thumb)
	}
	out.Status = WorldMetadataStatusOK
	return out
}

func mergeAPIMetadataIntoBundle(out *WorldMetadataBundle, w *vrchatapi.World, thumb string) {
	if out == nil || w == nil {
		return
	}
	if name := strings.TrimSpace(w.Name); name != "" {
		out.DisplayName = name
	}
	if desc := strings.TrimSpace(w.Description); desc != "" {
		out.Description = desc
	}
	if len(w.Tags) > 0 {
		out.Tags = append(out.Tags[:0], w.Tags...)
	}
	if thumb = strings.TrimSpace(thumb); thumb != "" {
		out.ThumbnailURL = thumb
	}
}

func bundleFromWorldInfo(wi *activity.WorldInfo, fallback WorldMetadataStatus) WorldMetadataBundle {
	out := WorldMetadataBundle{Status: fallback}
	if wi == nil {
		return out
	}
	out.DisplayName = strings.TrimSpace(wi.DisplayName)
	out.Description = strings.TrimSpace(wi.APIDescription)
	out.ThumbnailURL = strings.TrimSpace(wi.ThumbnailURL)
	out.Tags = parseWorldTagsJSON(wi.APITagsJSON)
	if !wi.LastVisitedAt.IsZero() {
		t := wi.LastVisitedAt
		out.LastVisitedAt = &t
	}
	return out
}

func parseWorldTagsJSON(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var tags []string
	if err := json.Unmarshal([]byte(raw), &tags); err != nil {
		return nil
	}
	return tags
}

func worldInfoCacheFresh(wi *activity.WorldInfo) bool {
	if wi == nil || wi.APIFetchedAt == nil {
		return false
	}
	return time.Since(*wi.APIFetchedAt) < identity.WorldMetadataCacheTTL
}
