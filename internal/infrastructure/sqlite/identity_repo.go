package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"vrchat-tweaker/internal/domain/identity"
)

// UserCacheRepository persists users_cache rows.
type UserCacheRepository struct {
	db *sql.DB
}

// NewUserCacheRepository creates a UserCacheRepository.
func NewUserCacheRepository(db *sql.DB) *UserCacheRepository {
	return &UserCacheRepository{db: db}
}

const userCacheSelectCols = `vrc_user_id, display_name, status, is_favorite, last_updated, first_seen_at, last_contact_at,
	user_kind, session_fingerprint, username, status_description, user_state, avatar_thumbnail_url, user_icon_url, profile_pic_override_thumbnail,
	bio, bio_links_json, pronouns, current_avatar_id, current_avatar_image_url, current_avatar_tags_json, developer_type, friend_key, image_url, last_platform, location,
	last_login, last_activity, last_mobile, platform, profile_pic_override, tags_json`

const userCacheUpsertExcluded = `display_name = excluded.display_name,
		status = excluded.status,
		is_favorite = excluded.is_favorite,
		last_updated = excluded.last_updated,
		first_seen_at = excluded.first_seen_at,
		last_contact_at = excluded.last_contact_at,
		user_kind = excluded.user_kind,
		session_fingerprint = excluded.session_fingerprint,
		username = excluded.username,
		status_description = excluded.status_description,
		user_state = excluded.user_state,
		avatar_thumbnail_url = excluded.avatar_thumbnail_url,
		user_icon_url = excluded.user_icon_url,
		profile_pic_override_thumbnail = excluded.profile_pic_override_thumbnail,
		bio = excluded.bio,
		bio_links_json = excluded.bio_links_json,
		pronouns = excluded.pronouns,
		current_avatar_id = excluded.current_avatar_id,
		current_avatar_image_url = excluded.current_avatar_image_url,
		current_avatar_tags_json = excluded.current_avatar_tags_json,
		developer_type = excluded.developer_type,
		friend_key = excluded.friend_key,
		image_url = excluded.image_url,
		last_platform = excluded.last_platform,
		location = excluded.location,
		last_login = excluded.last_login,
		last_activity = excluded.last_activity,
		last_mobile = excluded.last_mobile,
		platform = excluded.platform,
		profile_pic_override = excluded.profile_pic_override,
		tags_json = excluded.tags_json`

func userCacheRowArgs(u *identity.UserCache, uk identity.UserKind, fs, lc interface{}) []any {
	isFav := 0
	if u.IsFavorite {
		isFav = 1
	}
	if uk == "" {
		uk = identity.UserKindContact
	}
	return []any{
		u.VRCUserID, u.DisplayName, nullString(u.Status), isFav, u.LastUpdated.Format(time.RFC3339), fs, lc, string(uk), nullString(u.SessionFingerprint),
		nullString(u.Username), nullString(u.StatusDescription), nullString(u.UserState),
		nullString(u.AvatarThumbnailURL), nullString(u.UserIconURL), nullString(u.ProfilePicOverrideThumbnail),
		nullString(u.Bio), nullString(u.BioLinksJSON), nullString(u.Pronouns), nullString(u.CurrentAvatarID), nullString(u.CurrentAvatarImageURL), nullString(u.CurrentAvatarTagsJSON),
		nullString(u.DeveloperType), nullString(u.FriendKey), nullString(u.ImageURL), nullString(u.LastPlatform), nullString(u.Location),
		nullString(u.LastLogin), nullString(u.LastActivity), nullString(u.LastMobile), nullString(u.Platform),
		nullString(u.ProfilePicOverride), nullString(u.TagsJSON),
	}
}

// List returns cached VRChat friends (user_kind=friend with API status).
func (r *UserCacheRepository) List(ctx context.Context) ([]*identity.UserCache, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+userCacheSelectCols+` FROM users_cache WHERE user_kind = 'friend' AND status IS NOT NULL AND TRIM(status) != '' AND display_name IS NOT NULL AND TRIM(display_name) != '' ORDER BY display_name`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanUserCacheRows(rows)
}

// GetByVRCUserID returns a row by id (any user_kind).
func (r *UserCacheRepository) GetByVRCUserID(ctx context.Context, vrcUserID string) (*identity.UserCache, error) {
	row := r.db.QueryRowContext(ctx, `SELECT `+userCacheSelectCols+` FROM users_cache WHERE vrc_user_id = ?`, vrcUserID)
	return scanUserCacheRow(row)
}

// GetDisplayNamesByVRCUserIDs returns display names for the given ids.
func (r *UserCacheRepository) GetDisplayNamesByVRCUserIDs(ctx context.Context, vrcUserIDs []string) (map[string]string, error) {
	out := make(map[string]string)
	if len(vrcUserIDs) == 0 {
		return out, nil
	}
	seen := make(map[string]struct{}, len(vrcUserIDs))
	var args []interface{}
	var placeholders []string
	for _, id := range vrcUserIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		placeholders = append(placeholders, "?")
		args = append(args, id)
	}
	if len(args) == 0 {
		return out, nil
	}
	const sqliteInChunkSize = 500
	for start := 0; start < len(args); start += sqliteInChunkSize {
		end := start + sqliteInChunkSize
		if end > len(args) {
			end = len(args)
		}
		chunkArgs := args[start:end]
		chunkPlaceholders := placeholders[start:end]
		q := `SELECT vrc_user_id, display_name FROM users_cache WHERE vrc_user_id IN (` + strings.Join(chunkPlaceholders, ",") + `)`
		rows, err := r.db.QueryContext(ctx, q, chunkArgs...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var id, name sql.NullString
			if err := rows.Scan(&id, &name); err != nil {
				_ = rows.Close()
				return nil, err
			}
			if id.Valid && name.Valid {
				out[strings.TrimSpace(id.String)] = strings.TrimSpace(name.String)
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
	}
	return out, nil
}

// ListFavorites returns favorites among API friends.
func (r *UserCacheRepository) ListFavorites(ctx context.Context) ([]*identity.UserCache, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+userCacheSelectCols+` FROM users_cache WHERE user_kind = 'friend' AND is_favorite = 1 AND status IS NOT NULL AND TRIM(status) != '' AND display_name IS NOT NULL AND TRIM(display_name) != '' ORDER BY display_name`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanUserCacheRows(rows)
}

// ListContactsNeedingProfileResolution returns contact rows with pipeline presence but no display name.
func (r *UserCacheRepository) ListContactsNeedingProfileResolution(ctx context.Context) ([]*identity.UserCache, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+userCacheSelectCols+` FROM users_cache
		WHERE user_kind = 'contact'
		AND (display_name IS NULL OR TRIM(display_name) = '')
		AND (
			(status IS NOT NULL AND TRIM(status) != '')
			OR (platform IS NOT NULL AND TRIM(platform) != '')
			OR (last_platform IS NOT NULL AND TRIM(last_platform) != '')
		)`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanUserCacheRows(rows)
}

// Save persists a user cache row (favorite toggle, etc.).
func (r *UserCacheRepository) Save(ctx context.Context, u *identity.UserCache) error {
	uk := u.UserKind
	if uk == "" {
		uk = identity.UserKindContact
	}
	var fs, lc interface{}
	if u.FirstSeenAt != nil {
		fs = u.FirstSeenAt.Format(time.RFC3339)
	}
	if u.LastContactAt != nil {
		lc = u.LastContactAt.Format(time.RFC3339)
	}
	args := userCacheRowArgs(u, uk, fs, lc)
	q := `INSERT INTO users_cache (` + userCacheSelectCols + `)
		VALUES (` + userCachePlaceholders(32) + `) ON CONFLICT(vrc_user_id) DO UPDATE SET ` + userCacheUpsertExcluded
	_, err := r.db.ExecContext(ctx, q, args...)
	return err
}

func userCachePlaceholders(n int) string {
	// e.g. ?, ?, ? for n=3
	if n <= 0 {
		return ""
	}
	s := "?"
	for i := 1; i < n; i++ {
		s += ", ?"
	}
	return s
}

func nullString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// SaveBatch persists multiple users from the friends API sync.
func (r *UserCacheRepository) SaveBatch(ctx context.Context, users []*identity.UserCache) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	q := `INSERT INTO users_cache (` + userCacheSelectCols + `)
		VALUES (` + userCachePlaceholders(32) + `) ON CONFLICT(vrc_user_id) DO UPDATE SET ` + userCacheUpsertExcluded
	stmt, err := tx.PrepareContext(ctx, q)
	if err != nil {
		return err
	}
	defer func() { _ = stmt.Close() }()

	for _, u := range users {
		var fs, lc interface{}
		if u.FirstSeenAt != nil {
			fs = u.FirstSeenAt.Format(time.RFC3339)
		}
		if u.LastContactAt != nil {
			lc = u.LastContactAt.Format(time.RFC3339)
		}
		uk := u.UserKind
		if uk == "" {
			uk = identity.UserKindContact
		}
		args := userCacheRowArgs(u, uk, fs, lc)
		if _, err = stmt.ExecContext(ctx, args...); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Delete removes a row by VRChat user ID.
func (r *UserCacheRepository) Delete(ctx context.Context, vrcUserID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM users_cache WHERE vrc_user_id = ?`, vrcUserID)
	return err
}

// DeleteAll removes all rows.
func (r *UserCacheRepository) DeleteAll(ctx context.Context) (int64, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM users_cache`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// GetSelfBySessionFingerprint returns the self row for the given auth token fingerprint.
func (r *UserCacheRepository) GetSelfBySessionFingerprint(ctx context.Context, sessionFingerprint string) (*identity.UserCache, error) {
	if sessionFingerprint == "" {
		return nil, nil
	}
	row := r.db.QueryRowContext(ctx, `SELECT `+userCacheSelectCols+` FROM users_cache WHERE user_kind = 'self' AND session_fingerprint = ? LIMIT 1`, sessionFingerprint)
	return scanUserCacheRow(row)
}

// UpsertSelf removes self rows for other VRChat accounts, then replaces this user's row with user_kind=self.
// It uses DELETE-by-primary-key + INSERT inside a transaction so we never rely on INSERT...ON CONFLICT
// (avoids UNIQUE failures if upsert is unsupported or mis-resolved) and handles existing friend/contact rows.
func (r *UserCacheRepository) UpsertSelf(ctx context.Context, u *identity.UserCache) error {
	if u.VRCUserID == "" {
		return fmt.Errorf("upsert self: empty vrc_user_id")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM users_cache WHERE user_kind = 'self' AND vrc_user_id != ?`, u.VRCUserID); err != nil {
		return err
	}

	var existingFS, existingLC sql.NullString
	if scanErr := tx.QueryRowContext(ctx,
		`SELECT first_seen_at, last_contact_at FROM users_cache WHERE vrc_user_id = ?`, u.VRCUserID,
	).Scan(&existingFS, &existingLC); scanErr != nil && !errors.Is(scanErr, sql.ErrNoRows) {
		return scanErr
	}

	var fs, lc interface{}
	if u.FirstSeenAt != nil {
		fs = u.FirstSeenAt.Format(time.RFC3339)
	} else if existingFS.Valid {
		fs = existingFS.String
	}
	if u.LastContactAt != nil {
		lc = u.LastContactAt.Format(time.RFC3339)
	} else if existingLC.Valid {
		lc = existingLC.String
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM users_cache WHERE vrc_user_id = ?`, u.VRCUserID); err != nil {
		return err
	}

	args := userCacheRowArgs(u, identity.UserKindSelf, fs, lc)
	q := `INSERT INTO users_cache (` + userCacheSelectCols + `) VALUES (` + userCachePlaceholders(32) + `)`
	if _, err := tx.ExecContext(ctx, q, args...); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteSelfRows removes all self profile rows.
func (r *UserCacheRepository) DeleteSelfRows(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM users_cache WHERE user_kind = 'self'`)
	return err
}

func scanUserCacheRows(rows *sql.Rows) ([]*identity.UserCache, error) {
	var list []*identity.UserCache
	for rows.Next() {
		u, err := scanUserCacheScanner(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	return list, rows.Err()
}

func scanUserCacheScanner(sc interface {
	Scan(dest ...interface{}) error
}) (*identity.UserCache, error) {
	var vrcUserID, displayName, lastUpdated, userKindStr string
	var status, sessionFP, username, statusDesc, userState, avatarURL, iconURL, profilePic sql.NullString
	var bio, bioLinks, pronouns, curAvID, curAvImg, curAvTags, devType, friendKey, imageURL, lastPlat, location sql.NullString
	var lastLogin, lastAct, lastMob, platform, profilePicOv, tagsJSON sql.NullString
	var isFav int
	var firstSeen, lastContact sql.NullString
	if err := sc.Scan(&vrcUserID, &displayName, &status, &isFav, &lastUpdated, &firstSeen, &lastContact,
		&userKindStr, &sessionFP, &username, &statusDesc, &userState, &avatarURL, &iconURL, &profilePic,
		&bio, &bioLinks, &pronouns, &curAvID, &curAvImg, &curAvTags, &devType, &friendKey, &imageURL, &lastPlat, &location,
		&lastLogin, &lastAct, &lastMob, &platform, &profilePicOv, &tagsJSON); err != nil {
		return nil, err
	}
	t, _ := time.Parse(time.RFC3339, lastUpdated)
	st := ""
	if status.Valid {
		st = status.String
	}
	uk := identity.UserKind(userKindStr)
	if uk == "" {
		uk = identity.UserKindContact
	}
	u := &identity.UserCache{
		VRCUserID:                   vrcUserID,
		DisplayName:                 displayName,
		Status:                      st,
		IsFavorite:                  isFav == 1,
		LastUpdated:                 t,
		UserKind:                    uk,
		SessionFingerprint:          sessionStr(sessionFP),
		Username:                    sessionStr(username),
		StatusDescription:           sessionStr(statusDesc),
		UserState:                   sessionStr(userState),
		AvatarThumbnailURL:          sessionStr(avatarURL),
		UserIconURL:                 sessionStr(iconURL),
		ProfilePicOverrideThumbnail: sessionStr(profilePic),
		Bio:                         sessionStr(bio),
		BioLinksJSON:                sessionStr(bioLinks),
		Pronouns:                    sessionStr(pronouns),
		CurrentAvatarID:             sessionStr(curAvID),
		CurrentAvatarImageURL:       sessionStr(curAvImg),
		CurrentAvatarTagsJSON:       sessionStr(curAvTags),
		DeveloperType:               sessionStr(devType),
		FriendKey:                   sessionStr(friendKey),
		ImageURL:                    sessionStr(imageURL),
		LastPlatform:                sessionStr(lastPlat),
		Location:                    sessionStr(location),
		LastLogin:                   sessionStr(lastLogin),
		LastActivity:                sessionStr(lastAct),
		LastMobile:                  sessionStr(lastMob),
		Platform:                    sessionStr(platform),
		ProfilePicOverride:          sessionStr(profilePicOv),
		TagsJSON:                    sessionStr(tagsJSON),
	}
	if firstSeen.Valid {
		if ft, err := time.Parse(time.RFC3339, firstSeen.String); err == nil {
			u.FirstSeenAt = &ft
		}
	}
	if lastContact.Valid {
		if lt, err := time.Parse(time.RFC3339, lastContact.String); err == nil {
			u.LastContactAt = &lt
		}
	}
	return u, nil
}

func sessionStr(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

func scanUserCacheRow(row *sql.Row) (*identity.UserCache, error) {
	u, err := scanUserCacheScanner(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}
