package wailsapp

import (
	"log"
	"strings"

	"vrchat-tweaker/internal/domain/activity"
	"vrchat-tweaker/internal/usecase"
)

func applyWorldDetailMetadata(dto *WorldDetailDTO, meta usecase.WorldMetadataBundle, metaErr error) {
	if metaErr != nil {
		log.Printf("wailsapp: GetWorldDetail metadata %s: %v", dto.WorldID, metaErr)
		dto.MetadataStatus = string(usecase.WorldMetadataStatusUnavailable)
		return
	}
	dto.DisplayName = strings.TrimSpace(meta.DisplayName)
	dto.Description = strings.TrimSpace(meta.Description)
	dto.ThumbnailURL = strings.TrimSpace(meta.ThumbnailURL)
	dto.MetadataStatus = string(meta.Status)
	if len(meta.Tags) > 0 {
		dto.Tags = append([]string(nil), meta.Tags...)
	}
	if meta.LastVisitedAt != nil {
		dto.LastVisitedAt = formatRFC3339(*meta.LastVisitedAt)
	}
}

func worldDetailLastVisitedAt(apiLast string, sessions []*activity.PlaySession) string {
	if strings.TrimSpace(apiLast) != "" {
		return apiLast
	}
	if len(sessions) == 0 || sessions[0].StartTime.IsZero() {
		return ""
	}
	return formatRFC3339(sessions[0].StartTime)
}

// GetWorldDetail returns local visit history and cached or live VRChat API world metadata.
func (a *App) GetWorldDetail(worldID string) (WorldDetailDTO, error) {
	if err := a.requireReady(); err != nil {
		return WorldDetailDTO{}, err
	}
	worldID = strings.TrimSpace(worldID)
	dto := WorldDetailDTO{
		WorldID: worldID,
		Tags:    []string{},
		Visits:  []WorldVisitDTO{},
	}
	if worldID == "" {
		dto.MetadataStatus = string(usecase.WorldMetadataStatusUnavailable)
		return dto, nil
	}
	if a.identity != nil {
		meta, err := a.identity.ResolveWorldMetadata(a.ctx, worldID)
		applyWorldDetailMetadata(&dto, meta, err)
	}
	if dto.MetadataStatus == "" {
		dto.MetadataStatus = string(usecase.WorldMetadataStatusUnavailable)
	}
	if a.activity != nil {
		sessions, err := a.activity.ListWorldVisits(a.ctx, worldID)
		if err != nil {
			return WorldDetailDTO{}, err
		}
		dto.Visits = toWorldVisitDTOs(sessions)
		dto.LastVisitedAt = worldDetailLastVisitedAt(dto.LastVisitedAt, sessions)
	}
	if dto.DisplayName == "" {
		dto.DisplayName = worldID
	}
	return dto, nil
}
