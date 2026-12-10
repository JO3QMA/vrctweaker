package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"vrchat-tweaker/internal/domain/activity"
)

// WorldInfoRepository persists world_info rows in SQLite.
type WorldInfoRepository struct {
	db *sql.DB
}

// NewWorldInfoRepository creates a WorldInfoRepository.
func NewWorldInfoRepository(db *sql.DB) *WorldInfoRepository {
	return &WorldInfoRepository{db: db}
}

// UpsertVisit sets or updates last_visited_at for a world.
func (r *WorldInfoRepository) UpsertVisit(ctx context.Context, worldID string, at time.Time) error {
	if worldID == "" {
		return nil
	}
	ts := at.Format(time.RFC3339)
	_, err := r.db.ExecContext(ctx, `INSERT INTO world_info (world_id, display_name, last_visited_at) VALUES (?, NULL, ?)
		ON CONFLICT(world_id) DO UPDATE SET last_visited_at = excluded.last_visited_at`,
		worldID, ts)
	return err
}

// UpsertDisplayName updates display name and last_visited_at.
func (r *WorldInfoRepository) UpsertDisplayName(ctx context.Context, worldID, displayName string, at time.Time) error {
	if worldID == "" {
		return nil
	}
	ts := at.Format(time.RFC3339)
	_, err := r.db.ExecContext(ctx, `INSERT INTO world_info (world_id, display_name, last_visited_at) VALUES (?, ?, ?)
		ON CONFLICT(world_id) DO UPDATE SET
			display_name = excluded.display_name,
			last_visited_at = excluded.last_visited_at`,
		worldID, displayName, ts)
	return err
}

// UpsertAPIMetadata stores VRChat API world fields without changing last_visited_at.
func (r *WorldInfoRepository) UpsertAPIMetadata(ctx context.Context, worldID, displayName, description, tagsJSON, thumbnailURL string, fetchedAt time.Time) error {
	worldID = strings.TrimSpace(worldID)
	if worldID == "" {
		return fmt.Errorf("world info: empty world id")
	}
	if strings.ContainsAny(thumbnailURL, "\n\r") {
		return fmt.Errorf("world info: invalid api metadata")
	}
	if tagsJSON != "" {
		var tags []string
		if err := json.Unmarshal([]byte(tagsJSON), &tags); err != nil {
			return fmt.Errorf("world info: invalid tags json: %w", err)
		}
		for _, t := range tags {
			if strings.ContainsAny(t, "\n\r") {
				return fmt.Errorf("world info: invalid tag")
			}
		}
	}
	fetched := fetchedAt.UTC().Format(time.RFC3339)
	_, err := r.db.ExecContext(ctx, `INSERT INTO world_info (
			world_id, display_name, last_visited_at, api_description, api_tags_json, thumbnail_url, api_fetched_at
		) VALUES (?, ?, '', ?, ?, ?, ?)
		ON CONFLICT(world_id) DO UPDATE SET
			display_name = CASE WHEN excluded.display_name IS NOT NULL AND TRIM(excluded.display_name) != ''
				THEN excluded.display_name ELSE world_info.display_name END,
			api_description = CASE WHEN excluded.api_description IS NOT NULL
				THEN excluded.api_description ELSE world_info.api_description END,
			api_tags_json = CASE WHEN excluded.api_tags_json IS NOT NULL
				THEN excluded.api_tags_json ELSE world_info.api_tags_json END,
			thumbnail_url = CASE WHEN excluded.thumbnail_url IS NOT NULL
				THEN excluded.thumbnail_url ELSE world_info.thumbnail_url END,
			api_fetched_at = excluded.api_fetched_at`,
		worldID, sqlNullString(displayName), sqlNullString(description), sqlNullString(tagsJSON), sqlNullString(thumbnailURL), fetched)
	return err
}

func sqlNullString(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

// GetByWorldID returns world info or nil.
func (r *WorldInfoRepository) GetByWorldID(ctx context.Context, worldID string) (*activity.WorldInfo, error) {
	row := r.db.QueryRowContext(ctx, `SELECT world_id, display_name, last_visited_at,
		IFNULL(api_description, ''), IFNULL(api_tags_json, ''), IFNULL(thumbnail_url, ''), api_fetched_at
		FROM world_info WHERE world_id = ?`, worldID)
	var wid, lva string
	var dn, desc, tagsJSON, thumb sql.NullString
	var apiFetched sql.NullString
	if err := row.Scan(&wid, &dn, &lva, &desc, &tagsJSON, &thumb, &apiFetched); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	var t time.Time
	if strings.TrimSpace(lva) != "" {
		if parsed, parseErr := time.Parse(time.RFC3339, lva); parseErr == nil {
			t = parsed
		}
	}
	name := ""
	if dn.Valid {
		name = dn.String
	}
	info := &activity.WorldInfo{
		WorldID:       wid,
		DisplayName:   name,
		LastVisitedAt: t,
	}
	if desc.Valid {
		info.APIDescription = desc.String
	}
	if tagsJSON.Valid {
		info.APITagsJSON = tagsJSON.String
	}
	if thumb.Valid {
		info.ThumbnailURL = thumb.String
	}
	if apiFetched.Valid && strings.TrimSpace(apiFetched.String) != "" {
		if ft, err := time.Parse(time.RFC3339, apiFetched.String); err == nil {
			ft = ft.UTC()
			info.APIFetchedAt = &ft
		}
	}
	return info, nil
}
