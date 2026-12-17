package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strconv"

	_ "modernc.org/sqlite"
)

// Vacuum runs SQLite VACUUM to reclaim space and optimize the database.
// Note: VACUUM cannot run inside a transaction; it runs in autocommit mode.
func Vacuum(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `VACUUM`)
	return err
}

const defaultLogRetentionDays = 30

// defaultBusyTimeoutMs is how long SQLite waits for a write lock before returning SQLITE_BUSY.
// Mitigates bursts (e.g. Pipeline + REST reconcile) after sleep resume.
const defaultBusyTimeoutMs = 5000

// OpenOptions configures optional behavior when opening the database.
type OpenOptions struct {
	// OnSchemaPhase is called before potentially slow schema steps (e.g. dedupe).
	OnSchemaPhase func(phase string)
}

// Open opens or creates the SQLite database and applies the canonical schema.
func Open(dataDir string, opts *OpenOptions) (*sql.DB, error) {
	dbPath := filepath.Join(dataDir, "vrchat-tweaker.db")
	// Foreign keys are per-connection; database/sql pools connections, so a one-off
	// PRAGMA after Open only affects one handle. _pragma runs on every new connection.
	dsn := dbPath + "?_pragma=foreign_keys(1)" +
		"&_pragma=busy_timeout(" + strconv.Itoa(defaultBusyTimeoutMs) + ")" +
		"&_pragma=journal_mode(WAL)"
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err := conn.Ping(); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}

	if err := applySchema(conn, schemaProgress(opts)); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	// Serialize DB access through one pooled connection to avoid SQLITE_BUSY from
	// concurrent writers. WAL still helps durability and write patterns vs rollback journal;
	// SQLite's concurrent-reader behavior with WAL is not leveraged while MaxOpenConns(1).
	conn.SetMaxOpenConns(1)
	conn.SetMaxIdleConns(1)

	return conn, nil
}

func schemaProgress(opts *OpenOptions) func(string) {
	if opts == nil || opts.OnSchemaPhase == nil {
		return nil
	}
	return opts.OnSchemaPhase
}

func applySchema(db *sql.DB, onPhase func(string)) error {
	for _, stmt := range schemaStatements() {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("schema: %w", err)
		}
	}

	// Insert default log_retention_days if not present
	if _, err := db.Exec(`INSERT OR IGNORE INTO app_settings (key, value, updated_at) VALUES ('log_retention_days', ?, datetime('now'))`, fmt.Sprintf("%d", defaultLogRetentionDays)); err != nil {
		return err
	}
	if _, err := db.Exec(`INSERT OR IGNORE INTO app_settings (key, value, updated_at) VALUES ('gallery_auto_enrich_metadata', '1', datetime('now'))`); err != nil {
		return err
	}

	// Seed Desktop + VR launch profiles when none exist (no backfill for existing DBs).
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM launch_profiles`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		_, err := db.Exec(`INSERT INTO launch_profiles (id, name, arguments, is_default, created_at, updated_at) VALUES
			('default-desktop', 'Desktop', '--no-vr', 1, datetime('now'), datetime('now')),
			('default-vr', 'VR', '', 0, datetime('now'), datetime('now'))`)
		if err != nil {
			return err
		}
	}

	if err := ensureActivityLogSourceColumns(db); err != nil {
		return err
	}

	if err := ensureScreenshotEnrichmentTable(db); err != nil {
		return err
	}

	if err := ensureFriendAvatarObservationDedupIndex(db, onPhase); err != nil {
		return err
	}

	if err := ensureUsersCacheColumns(db); err != nil {
		return err
	}

	if err := ensureWorldInfoColumns(db); err != nil {
		return err
	}

	if err := MigrateAutomationRules(context.Background(), db); err != nil {
		return fmt.Errorf("migrate automation rules: %w", err)
	}

	return applyDataMigrations(db)
}

func ensureUsersCacheColumns(db *sql.DB) error {
	if err := addColumnIfMissing(db, "users_cache", "current_avatar_id", "TEXT"); err != nil {
		return err
	}
	return addColumnIfMissing(db, "users_cache", "pronouns", "TEXT")
}

func ensureWorldInfoColumns(db *sql.DB) error {
	for _, c := range []struct {
		name string
		decl string
	}{
		{"api_description", "TEXT"},
		{"api_tags_json", "TEXT"},
		{"thumbnail_url", "TEXT"},
		{"api_fetched_at", "TEXT"},
	} {
		if err := addColumnIfMissing(db, "world_info", c.name, c.decl); err != nil {
			return fmt.Errorf("world_info.%s: %w", c.name, err)
		}
	}
	return nil
}

func ensureActivityLogSourceColumns(db *sql.DB) error {
	type col struct {
		table string
		name  string
		decl  string
	}
	for _, c := range []col{
		{"play_sessions", "instance_id", "TEXT"},
		{"play_sessions", "log_source_path", "TEXT"},
		{"user_encounters", "log_source_path", "TEXT"},
	} {
		if err := addColumnIfMissing(db, c.table, c.name, c.decl); err != nil {
			return fmt.Errorf("%s.%s: %w", c.table, c.name, err)
		}
	}
	return nil
}

func ensureFriendAvatarObservationDedupIndex(db *sql.DB, onPhase func(string)) error {
	const indexName = "idx_friend_avatar_obs_natural"
	indexMissing, err := friendAvatarDedupIndexMissing(db, indexName)
	if err != nil {
		return err
	}
	// Once the UNIQUE index exists, duplicates cannot remain; skip the GROUP BY
	// duplicate probe on every startup. Only run DELETE dedupe when the index is
	// still missing (first migration or after a forced DROP).
	needDedupe := indexMissing
	if needDedupe {
		if onPhase != nil {
			onPhase("dedupe")
		}
		if _, dedupeErr := db.Exec(`DELETE FROM friend_avatar_observations
			WHERE id NOT IN (
				SELECT MIN(id) FROM friend_avatar_observations
				GROUP BY log_source_path, display_name, avatar_name, observed_at
			)`); dedupeErr != nil {
			return fmt.Errorf("friend avatar observations dedupe: %w", dedupeErr)
		}
	}
	_, err = db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS ` + indexName + ` ON friend_avatar_observations(log_source_path, display_name, avatar_name, observed_at)`)
	if err != nil {
		return fmt.Errorf("friend avatar observations unique index: %w", err)
	}
	return nil
}

func friendAvatarDedupIndexMissing(db *sql.DB, indexName string) (bool, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = ?`, indexName).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("friend avatar observations index check: %w", err)
	}
	return n == 0, nil
}

func ensureScreenshotEnrichmentTable(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS screenshot_enrichment (
		screenshot_id TEXT PRIMARY KEY,
		status TEXT NOT NULL,
		instance_id TEXT,
		world_id TEXT,
		participants_json TEXT,
		skip_reason TEXT,
		enriched_at TEXT,
		FOREIGN KEY (screenshot_id) REFERENCES screenshots(id) ON DELETE CASCADE
	)`)
	return err
}

func addColumnIfMissing(db *sql.DB, table, column, decl string) error {
	rows, err := db.Query(fmt.Sprintf(`SELECT name FROM pragma_table_info('%s')`, table))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var name string
		if scanErr := rows.Scan(&name); scanErr != nil {
			return scanErr
		}
		if name == column {
			return rows.Err()
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	_, err = db.Exec(fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s %s`, table, column, decl))
	return err
}

func applyDataMigrations(db *sql.DB) error {
	// ADR 0004: unnamed friend rows are not Listable friends; demote to contact.
	if _, err := db.Exec(`UPDATE users_cache
		SET user_kind = 'contact', is_favorite = 0
		WHERE user_kind = 'friend' AND (display_name IS NULL OR TRIM(display_name) = '')`); err != nil {
		return fmt.Errorf("data migration unnamed friends: %w", err)
	}
	return nil
}

func schemaStatements() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS launch_profiles (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			arguments TEXT,
			is_default INTEGER DEFAULT 0,
			created_at TEXT,
			updated_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS screenshots (
			id TEXT PRIMARY KEY,
			file_path TEXT UNIQUE NOT NULL,
			world_id TEXT,
			taken_at TEXT,
			file_size_bytes INTEGER,
			author_vrc_user_id TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS play_sessions (
			id TEXT PRIMARY KEY,
			start_time TEXT NOT NULL,
			end_time TEXT,
			duration_sec INTEGER,
			instance_id TEXT,
			log_source_path TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS user_encounters (
			id TEXT PRIMARY KEY,
			vrc_user_id TEXT NOT NULL,
			display_name TEXT NOT NULL,
			instance_id TEXT,
			world_id TEXT,
			log_source_path TEXT,
			joined_at TEXT NOT NULL,
			left_at TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_user_encounters_vrc_user_id ON user_encounters(vrc_user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_user_encounters_left_at ON user_encounters(left_at)`,
		`CREATE INDEX IF NOT EXISTS idx_user_encounters_joined_at ON user_encounters(joined_at)`,
		`CREATE TABLE IF NOT EXISTS friend_avatar_observations (
			id TEXT PRIMARY KEY,
			vrc_user_id TEXT NOT NULL DEFAULT '',
			display_name TEXT NOT NULL,
			avatar_name TEXT NOT NULL,
			instance_id TEXT,
			world_id TEXT,
			log_source_path TEXT,
			observed_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_friend_avatar_obs_vrc_user_id ON friend_avatar_observations(vrc_user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_friend_avatar_obs_observed_at ON friend_avatar_observations(observed_at)`,
		`CREATE INDEX IF NOT EXISTS idx_play_sessions_start_time ON play_sessions(start_time)`,
		`CREATE TABLE IF NOT EXISTS users_cache (
			vrc_user_id TEXT PRIMARY KEY,
			display_name TEXT NOT NULL,
			status TEXT,
			is_favorite INTEGER DEFAULT 0,
			last_updated TEXT NOT NULL,
			first_seen_at TEXT,
			last_contact_at TEXT,
			user_kind TEXT NOT NULL DEFAULT 'contact',
			session_fingerprint TEXT,
			username TEXT,
			status_description TEXT,
			user_state TEXT,
			avatar_thumbnail_url TEXT,
			user_icon_url TEXT,
			profile_pic_override_thumbnail TEXT,
			bio TEXT,
			bio_links_json TEXT,
			pronouns TEXT,
			current_avatar_id TEXT,
			current_avatar_image_url TEXT,
			current_avatar_tags_json TEXT,
			developer_type TEXT,
			friend_key TEXT,
			image_url TEXT,
			last_platform TEXT,
			location TEXT,
			last_login TEXT,
			last_activity TEXT,
			last_mobile TEXT,
			platform TEXT,
			profile_pic_override TEXT,
			tags_json TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS world_info (
			world_id TEXT PRIMARY KEY,
			display_name TEXT,
			last_visited_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS video_playback_history (
			id TEXT PRIMARY KEY,
			attempted_at TEXT NOT NULL,
			url TEXT NOT NULL,
			outcome TEXT NOT NULL DEFAULT '',
			failure_reason TEXT,
			resolved_url TEXT,
			world_id TEXT,
			log_source_path TEXT,
			completed_at TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_video_playback_attempted_at ON video_playback_history(attempted_at)`,
		`CREATE TABLE IF NOT EXISTS automation_rules (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			trigger_type TEXT NOT NULL,
			condition_json TEXT,
			action_type TEXT NOT NULL,
			action_payload TEXT,
			is_enabled INTEGER DEFAULT 1
		)`,
		`CREATE TABLE IF NOT EXISTS automation_items (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			kind TEXT NOT NULL,
			is_enabled INTEGER DEFAULT 1,
			trigger_type TEXT,
			schedule_json TEXT,
			conditions_json TEXT,
			actions_json TEXT,
			script_source TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS app_settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			updated_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS screenshot_thumbnails (
			screenshot_id TEXT PRIMARY KEY,
			jpeg_blob BLOB NOT NULL,
			source_size INTEGER NOT NULL,
			source_mod_unix INTEGER NOT NULL,
			FOREIGN KEY (screenshot_id) REFERENCES screenshots(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS avatar_cache (
			avatar_id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			fetched_at TEXT NOT NULL
		)`,
	}
}
