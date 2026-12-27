package sqlite

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
	"vrchat-tweaker/internal/domain/media"
)

func TestScreenshotRepository_ThumbnailRoundTrip(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	db, openErr := sql.Open("sqlite", dbPath)
	if openErr != nil {
		t.Fatal(openErr)
	}
	t.Cleanup(func() { _ = db.Close() })

	if migErr := applySchema(db, nil); migErr != nil {
		t.Fatal(migErr)
	}

	repo := NewScreenshotRepository(db)
	ctx := context.Background()
	now := time.Now().UTC()
	s := &media.Screenshot{
		ID:       "s1",
		FilePath: "/tmp/a.png",
		WorldID:  "w",
		TakenAt:  &now,
	}
	sz := int64(42)
	s.FileSizeBytes = &sz
	if err := repo.Save(ctx, s); err != nil {
		t.Fatal(err)
	}

	jpegHdr := []byte{0xff, 0xd8, 0xff, 0xe0} // minimal JPEG SOI + marker
	th := &media.ScreenshotThumbnail{
		JpegBlob:      jpegHdr,
		SourceSize:    100,
		SourceModUnix: 1700000000,
	}
	if err := repo.UpsertThumbnail(ctx, "s1", th); err != nil {
		t.Fatal(err)
	}

	got, err := repo.GetThumbnail(ctx, "s1")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("expected thumbnail")
		return
	}
	if string(got.JpegBlob) != string(jpegHdr) {
		t.Fatalf("thumbnail blob mismatch")
	}
	if got.SourceSize != 100 || got.SourceModUnix != 1700000000 {
		t.Fatalf("meta mismatch: %+v", got)
	}

	if delErr := repo.DeleteThumbnail(ctx, "s1"); delErr != nil {
		t.Fatal(delErr)
	}
	got2, err := repo.GetThumbnail(ctx, "s1")
	if err != nil {
		t.Fatal(err)
	}
	if got2 != nil {
		t.Fatal("expected no thumbnail after delete")
	}
}

func TestScreenshotRepository_ListJoinsWorldAndAuthorDisplayNames(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if mErr := applySchema(db, nil); mErr != nil {
		t.Fatal(mErr)
	}
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	_, err = db.ExecContext(ctx, `INSERT INTO world_info (world_id, display_name, last_visited_at) VALUES (?, ?, ?)`,
		"wrld_join", "Joined World", now.Format(time.RFC3339))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO users_cache (vrc_user_id, display_name, status, is_favorite, last_updated, user_kind) VALUES (?, ?, '', 0, ?, 'contact')`,
		"usr_join", "Author Joined", now.Format(time.RFC3339))
	if err != nil {
		t.Fatal(err)
	}

	repo := NewScreenshotRepository(db)
	sz := int64(10)
	s := &media.Screenshot{
		ID:              "sj",
		FilePath:        "/tmp/join.png",
		WorldID:         "wrld_join",
		AuthorVRCUserID: "usr_join",
		TakenAt:         &now,
		FileSizeBytes:   &sz,
	}
	if saveErr := repo.Save(ctx, s); saveErr != nil {
		t.Fatal(saveErr)
	}

	list, err := repo.List(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("len(list)=%d", len(list))
	}
	got := list[0]
	if got.WorldName != "Joined World" {
		t.Errorf("WorldName = %q, want Joined World", got.WorldName)
	}
	if got.AuthorDisplayName != "Author Joined" {
		t.Errorf("AuthorDisplayName = %q", got.AuthorDisplayName)
	}

	list2, err := repo.List(ctx, &media.ScreenshotFilter{WorldName: "Joined"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list2) != 1 {
		t.Fatalf("WorldName filter: len=%d", len(list2))
	}
}

func TestScreenshotRepository_List_WorldName_escapesLikeWildcards(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	worlds := []struct {
		id, name, shotID string
	}{
		{"wrld_under", "Has_Underscore", "s_under"},
		{"wrld_plain", "PlainWorld", "s_plain"},
		{"wrld_pct", "100% Fun", "s_pct"},
		{"wrld_slash", `Path\Name`, "s_slash"},
		{"wrld_beta_room", "Beta_Room", "s_beta_room"},
		{"wrld_beta_x", "BetaXRoom", "s_beta_x"},
	}
	repo := NewScreenshotRepository(db)
	for _, w := range worlds {
		if _, insErr := db.ExecContext(ctx, `INSERT INTO world_info (world_id, display_name, last_visited_at) VALUES (?, ?, ?)`,
			w.id, w.name, now.Format(time.RFC3339)); insErr != nil {
			t.Fatal(insErr)
		}
		if saveErr := repo.Save(ctx, &media.Screenshot{ID: w.shotID, FilePath: "/tmp/" + w.shotID + ".png", WorldID: w.id, TakenAt: &now}); saveErr != nil {
			t.Fatal(saveErr)
		}
	}

	assertIDs := func(t *testing.T, query string, want ...string) {
		t.Helper()
		list, listErr := repo.List(ctx, &media.ScreenshotFilter{WorldName: query})
		if listErr != nil {
			t.Fatal(listErr)
		}
		got := make(map[string]struct{}, len(list))
		for _, s := range list {
			got[s.ID] = struct{}{}
		}
		if len(got) != len(want) {
			t.Fatalf("WorldName %q: got %d rows %#v, want %v", query, len(list), idsOf(list), want)
		}
		for _, id := range want {
			if _, ok := got[id]; !ok {
				t.Fatalf("WorldName %q: missing %s in %#v", query, id, idsOf(list))
			}
		}
	}

	assertIDs(t, "_", "s_under", "s_beta_room")
	assertIDs(t, "%", "s_pct")
	assertIDs(t, `\`, "s_slash")
	assertIDs(t, "Beta_", "s_beta_room")
	assertIDs(t, "Plain", "s_plain")
}

func idsOf(list []*media.Screenshot) []string {
	ids := make([]string, 0, len(list))
	for _, s := range list {
		ids = append(ids, s.ID)
	}
	return ids
}

func TestScreenshotRepository_GetByID_GetByFilePath_ListFilters(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if mErr := applySchema(db, nil); mErr != nil {
		t.Fatal(mErr)
	}
	ctx := context.Background()
	repo := NewScreenshotRepository(db)

	tEarly := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	tLate := time.Date(2024, 1, 2, 10, 0, 0, 0, time.UTC)
	sz := int64(99)
	shots := []*media.Screenshot{
		{ID: "s_a", FilePath: "/pics/a.png", WorldID: "wrld_a", TakenAt: &tEarly, FileSizeBytes: &sz},
		{ID: "s_b", FilePath: "/pics/b.png", WorldID: "wrld_b", TakenAt: &tLate, FileSizeBytes: &sz},
	}
	for _, s := range shots {
		if saveErr := repo.Save(ctx, s); saveErr != nil {
			t.Fatal(saveErr)
		}
	}

	byID, err := repo.GetByID(ctx, "s_a")
	if err != nil || byID == nil || byID.FilePath != "/pics/a.png" {
		t.Fatalf("GetByID: %#v err=%v", byID, err)
	}
	miss, err := repo.GetByID(ctx, "missing")
	if err != nil || miss != nil {
		t.Fatalf("GetByID missing: %#v err=%v", miss, err)
	}

	byPath, err := repo.GetByFilePath(ctx, "/pics/b.png")
	if err != nil || byPath == nil || byPath.ID != "s_b" {
		t.Fatalf("GetByFilePath: %#v err=%v", byPath, err)
	}

	from := tEarly.Add(-time.Minute)
	to := tEarly.Add(time.Minute)
	list, err := repo.List(ctx, &media.ScreenshotFilter{
		WorldID:        "wrld_a",
		FromDate:       &from,
		ToDate:         &to,
		FilePathPrefix: "/pics/a",
	})
	if err != nil || len(list) != 1 || list[0].ID != "s_a" {
		t.Fatalf("List filters: err=%v %#v", err, list)
	}

	if nilErr := repo.UpsertThumbnail(ctx, "s_a", nil); nilErr != nil {
		t.Fatal(nilErr)
	}

	missThumb, err := repo.GetThumbnail(ctx, "s_b")
	if err != nil || missThumb != nil {
		t.Fatalf("GetThumbnail missing: %#v err=%v", missThumb, err)
	}
}

func TestScreenshotRepository_List_FilePathPrefix_excludesSiblingFolder(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}
	ctx := context.Background()
	repo := NewScreenshotRepository(db)

	inRoot := filepath.Join(dir, "VRChat", "in.png")
	outRoot := filepath.Join(dir, "VRChat_old", "out.png")
	for _, p := range []string{inRoot, outRoot} {
		if mkdirErr := os.MkdirAll(filepath.Dir(p), 0o755); mkdirErr != nil {
			t.Fatal(mkdirErr)
		}
	}
	_ = repo.Save(ctx, &media.Screenshot{ID: "in", FilePath: inRoot})
	_ = repo.Save(ctx, &media.Screenshot{ID: "out", FilePath: outRoot})

	prefix := media.PictureFolderPathPrefix(filepath.Join(dir, "VRChat"))
	list, err := repo.List(ctx, &media.ScreenshotFilter{FilePathPrefix: prefix})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != "in" {
		t.Fatalf("List with prefix %q: %#v", prefix, list)
	}
}

func TestScreenshotRepository_List_FilePathPrefix_escapesLikeWildcards(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}
	ctx := context.Background()
	repo := NewScreenshotRepository(db)

	inRoot := filepath.Join(dir, "VRChat_Pics", "in.png")
	sibling := filepath.Join(dir, "VRChatXPics", "out.png")
	for _, p := range []string{inRoot, sibling} {
		if mkdirErr := os.MkdirAll(filepath.Dir(p), 0o755); mkdirErr != nil {
			t.Fatal(mkdirErr)
		}
	}
	_ = repo.Save(ctx, &media.Screenshot{ID: "in", FilePath: inRoot})
	_ = repo.Save(ctx, &media.Screenshot{ID: "out", FilePath: sibling})

	prefix := media.PictureFolderPathPrefix(filepath.Join(dir, "VRChat_Pics"))
	list, err := repo.List(ctx, &media.ScreenshotFilter{FilePathPrefix: prefix})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != "in" {
		t.Fatalf("List with prefix %q: %#v", prefix, list)
	}
}
