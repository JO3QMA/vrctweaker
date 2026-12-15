package usecase

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"vrchat-tweaker/internal/domain/activity"
	"vrchat-tweaker/internal/domain/identity"
	"vrchat-tweaker/internal/domain/media"
)

// mockScreenshotRepo is a minimal screenshot store for tests.
type mockScreenshotRepo struct {
	screenshots    map[string]*media.Screenshot
	byPath         map[string]*media.Screenshot
	thumbs         map[string]*media.ScreenshotThumbnail
	listFilter     *media.ScreenshotFilter
	thumbUpsertCnt int
}

func newMockScreenshotRepo() *mockScreenshotRepo {
	return &mockScreenshotRepo{
		screenshots: make(map[string]*media.Screenshot),
		byPath:      make(map[string]*media.Screenshot),
		thumbs:      make(map[string]*media.ScreenshotThumbnail),
	}
}

func (m *mockScreenshotRepo) GetThumbnail(_ context.Context, screenshotID string) (*media.ScreenshotThumbnail, error) {
	t := m.thumbs[screenshotID]
	if t == nil {
		return nil, nil
	}
	cp := *t
	cp.JpegBlob = append([]byte(nil), t.JpegBlob...)
	return &cp, nil
}

func (m *mockScreenshotRepo) UpsertThumbnail(_ context.Context, screenshotID string, thumb *media.ScreenshotThumbnail) error {
	if thumb == nil {
		return nil
	}
	m.thumbUpsertCnt++
	cp := *thumb
	cp.JpegBlob = append([]byte(nil), thumb.JpegBlob...)
	m.thumbs[screenshotID] = &cp
	return nil
}

func (m *mockScreenshotRepo) DeleteThumbnail(_ context.Context, screenshotID string) error {
	delete(m.thumbs, screenshotID)
	return nil
}

func (m *mockScreenshotRepo) List(ctx context.Context, filter *media.ScreenshotFilter) ([]*media.Screenshot, error) {
	m.listFilter = filter
	var result []*media.Screenshot
	for _, s := range m.screenshots {
		if filter != nil && filter.FilePathPrefix != "" {
			if !hasPathPrefix(s.FilePath, filter.FilePathPrefix) {
				continue
			}
		}
		result = append(result, s)
	}
	return result, nil
}

func hasPathPrefix(path, prefix string) bool {
	if prefix == "" {
		return true
	}
	normPath := filepath.ToSlash(path)
	normPrefix := filepath.ToSlash(prefix)
	likePrefix := normPrefix
	if !strings.HasSuffix(likePrefix, "/") {
		likePrefix += "/"
	}
	return normPath == strings.TrimSuffix(normPrefix, "/") || strings.HasPrefix(normPath, likePrefix)
}

func (m *mockScreenshotRepo) GetByID(ctx context.Context, id string) (*media.Screenshot, error) {
	return m.screenshots[id], nil
}

func (m *mockScreenshotRepo) GetByFilePath(ctx context.Context, filePath string) (*media.Screenshot, error) {
	return m.byPath[filePath], nil
}

func (m *mockScreenshotRepo) Save(ctx context.Context, s *media.Screenshot) error {
	m.screenshots[s.ID] = s
	m.byPath[s.FilePath] = s
	return nil
}

func (m *mockScreenshotRepo) Delete(ctx context.Context, id string) error {
	if s, ok := m.screenshots[id]; ok {
		delete(m.byPath, s.FilePath)
		delete(m.screenshots, id)
	}
	delete(m.thumbs, id)
	return nil
}

func (m *mockScreenshotRepo) DeleteAll(ctx context.Context) (int64, error) {
	n := int64(len(m.screenshots))
	m.screenshots = make(map[string]*media.Screenshot)
	m.byPath = make(map[string]*media.Screenshot)
	m.thumbs = make(map[string]*media.ScreenshotThumbnail)
	return n, nil
}

func stubScreenshotMetadata(worldID, worldName, authorVRCUserID, authorDisplayName string) func(string) (media.ScreenshotMetadata, error) {
	return func(string) (media.ScreenshotMetadata, error) {
		return media.ScreenshotMetadata{
			WorldID:           worldID,
			WorldDisplayName:  worldName,
			AuthorVRCUserID:   authorVRCUserID,
			AuthorDisplayName: authorDisplayName,
		}, nil
	}
}

func withScreenshotMetadataExtract(t *testing.T, fn func(string) (media.ScreenshotMetadata, error)) {
	t.Helper()
	old := extractScreenshotMetadata
	extractScreenshotMetadata = fn
	t.Cleanup(func() { extractScreenshotMetadata = old })
}

type extractCallCounter struct {
	inner func(string) (media.ScreenshotMetadata, error)
	paths []string
}

func (c *extractCallCounter) call(path string) (media.ScreenshotMetadata, error) {
	c.paths = append(c.paths, path)
	if c.inner != nil {
		return c.inner(path)
	}
	return media.ScreenshotMetadata{}, nil
}

// mockWorldInfoRepo records world info repo calls for tests.
type mockWorldInfoRepo struct {
	upsertDisplayCalls []struct {
		worldID, displayName string
		at                   time.Time
	}
	upsertVisitCalls []struct {
		worldID string
		at      time.Time
	}
}

func (m *mockWorldInfoRepo) UpsertVisit(_ context.Context, worldID string, at time.Time) error {
	m.upsertVisitCalls = append(m.upsertVisitCalls, struct {
		worldID string
		at      time.Time
	}{worldID, at})
	return nil
}

func (m *mockWorldInfoRepo) UpsertAPIMetadata(context.Context, string, string, string, string, string, time.Time) error {
	return nil
}

func (m *mockWorldInfoRepo) UpsertDisplayName(_ context.Context, worldID, displayName string, at time.Time) error {
	m.upsertDisplayCalls = append(m.upsertDisplayCalls, struct {
		worldID, displayName string
		at                   time.Time
	}{worldID, displayName, at})
	return nil
}

func (m *mockWorldInfoRepo) GetByWorldID(_ context.Context, _ string) (*activity.WorldInfo, error) {
	return nil, nil
}

type screenshotAuthorUserCacheMock struct {
	saved []*identity.UserCache
}

func (m *screenshotAuthorUserCacheMock) List(_ context.Context) ([]*identity.UserCache, error) {
	return nil, nil
}

func (m *screenshotAuthorUserCacheMock) GetByVRCUserID(_ context.Context, vrcUserID string) (*identity.UserCache, error) {
	for _, u := range m.saved {
		if u.VRCUserID == vrcUserID {
			cp := *u
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *screenshotAuthorUserCacheMock) GetDisplayNamesByVRCUserIDs(_ context.Context, _ []string) (map[string]string, error) {
	return map[string]string{}, nil
}

func (m *screenshotAuthorUserCacheMock) ListFavorites(_ context.Context) ([]*identity.UserCache, error) {
	return nil, nil
}

func (m *screenshotAuthorUserCacheMock) Save(_ context.Context, u *identity.UserCache) error {
	if u == nil {
		return nil
	}
	cp := *u
	m.saved = append(m.saved, &cp)
	return nil
}

func (m *screenshotAuthorUserCacheMock) SaveBatch(_ context.Context, _ []*identity.UserCache) error {
	return nil
}
func (m *screenshotAuthorUserCacheMock) Delete(_ context.Context, _ string) error { return nil }
func (m *screenshotAuthorUserCacheMock) DeleteAll(_ context.Context) (int64, error) {
	return 0, nil
}
func (m *screenshotAuthorUserCacheMock) GetSelfBySessionFingerprint(_ context.Context, _ string) (*identity.UserCache, error) {
	return nil, nil
}
func (m *screenshotAuthorUserCacheMock) UpsertSelf(_ context.Context, _ *identity.UserCache) error {
	return nil
}
func (m *screenshotAuthorUserCacheMock) DeleteSelfRows(_ context.Context) error { return nil }

func (m *screenshotAuthorUserCacheMock) ListContactsNeedingProfileResolution(_ context.Context) ([]*identity.UserCache, error) {
	return nil, nil
}

func TestMediaUseCase_IngestScreenshotFile_UpsertsAuthorInUserCache(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ingest_author.png")
	if err := writeTestPNG(path, 16, 16); err != nil {
		t.Fatalf("writeTestPNG: %v", err)
	}
	repo := newMockScreenshotRepo()
	userRepo := &screenshotAuthorUserCacheMock{}
	withScreenshotMetadataExtract(t, stubScreenshotMetadata("wrld_a", "W", "usr_testauthor", "Test Author"))
	uc := NewMediaUseCase(repo, nil, userRepo)
	ctx := context.Background()
	_, _, err := uc.IngestScreenshotFile(ctx, path)
	if err != nil {
		t.Fatalf("IngestScreenshotFile: %v", err)
	}
	if len(userRepo.saved) != 1 {
		t.Fatalf("saved users = %d, want 1", len(userRepo.saved))
	}
	u := userRepo.saved[0]
	if u.VRCUserID != "usr_testauthor" || u.DisplayName != "Test Author" {
		t.Errorf("user = %+v", u)
	}
	if u.UserKind != identity.UserKindContact {
		t.Errorf("UserKind = %q", u.UserKind)
	}
}

func TestMediaUseCase_ScanDirectory_WithExtractor(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "VRChat_wrld_test123.png")
	_ = os.WriteFile(path, []byte("fake"), 0644)

	repo := newMockScreenshotRepo()
	withScreenshotMetadataExtract(t, stubScreenshotMetadata("wrld_test123", "Test World", "", ""))
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	count, err := uc.ScanDirectory(ctx, dir, nil)
	if err != nil {
		t.Fatalf("ScanDirectory: %v", err)
	}
	if count != 1 {
		t.Errorf("ScanDirectory: count = %d, want 1", count)
	}
	got, _ := repo.GetByFilePath(ctx, path)
	if got == nil {
		t.Fatal("screenshot not saved")
		return
	}
	if got.WorldID != "wrld_test123" {
		t.Errorf("WorldID = %q, want wrld_test123", got.WorldID)
	}
	if got.WorldName != "Test World" {
		t.Errorf("WorldName = %q, want Test World", got.WorldName)
	}
	if got.FileSizeBytes == nil || *got.FileSizeBytes != 4 {
		t.Errorf("FileSizeBytes = %v, want 4", got.FileSizeBytes)
	}
}

func TestMediaUseCase_ScanDirectory_ExtractorErrorContinues(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "plain.png")
	_ = os.WriteFile(path, []byte("fake"), 0644)

	repo := newMockScreenshotRepo()
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	count, err := uc.ScanDirectory(ctx, dir, nil)
	if err != nil {
		t.Fatalf("ScanDirectory: %v", err)
	}
	if count != 1 {
		t.Errorf("ScanDirectory: count = %d, want 1", count)
	}
	got, _ := repo.GetByFilePath(ctx, path)
	if got == nil {
		t.Fatal("screenshot not saved")
		return
	}
	if got.WorldID != "" || got.WorldName != "" {
		t.Errorf("extraction failure should yield empty metadata, got worldID=%q worldName=%q", got.WorldID, got.WorldName)
	}
}

func TestMediaUseCase_IngestScreenshotFile_NewThenSkip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ingest.png")
	if err := writeTestPNG(path, 32, 24); err != nil {
		t.Fatalf("writeTestPNG: %v", err)
	}
	repo := newMockScreenshotRepo()
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	s, created, err := uc.IngestScreenshotFile(ctx, path)
	if err != nil {
		t.Fatalf("IngestScreenshotFile: %v", err)
	}
	if !created || s == nil {
		t.Fatalf("want new row, got created=%v s=%v", created, s)
	}
	if repo.thumbUpsertCnt != 1 {
		t.Fatalf("thumbUpsertCnt = %d, want 1", repo.thumbUpsertCnt)
	}

	s2, created2, err2 := uc.IngestScreenshotFile(ctx, path)
	if err2 != nil {
		t.Fatalf("second IngestScreenshotFile: %v", err2)
	}
	if created2 || s2 == nil || s2.ID != s.ID {
		t.Fatalf("second ingest: want skip same id, got created=%v id=%v", created2, s2)
	}
	if repo.thumbUpsertCnt != 1 {
		t.Fatalf("after second ingest thumbUpsertCnt = %d, want 1", repo.thumbUpsertCnt)
	}
}

func TestMediaUseCase_IngestScreenshotFile_SkipsNonImage(t *testing.T) {
	dir := t.TempDir()
	txt := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(txt, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	repo := newMockScreenshotRepo()
	uc := NewMediaUseCase(repo, nil, nil)
	s, created, err := uc.IngestScreenshotFile(context.Background(), txt)
	if err != nil {
		t.Fatalf("IngestScreenshotFile: %v", err)
	}
	if created || s != nil {
		t.Fatalf("want skip non-image, got s=%v created=%v", s, created)
	}
}

func TestMediaUseCase_IngestUnderPictureRootSince_onlyNewerMtime(t *testing.T) {
	dir := t.TempDir()
	oldPath := filepath.Join(dir, "old.png")
	newPath := filepath.Join(dir, "new.png")
	_ = os.WriteFile(oldPath, []byte("a"), 0o644)
	_ = os.WriteFile(newPath, []byte("b"), 0o644)
	oldM := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	newM := time.Date(2030, 6, 7, 8, 9, 10, 0, time.UTC)
	if err := os.Chtimes(oldPath, oldM, oldM); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(newPath, newM, newM); err != nil {
		t.Fatal(err)
	}

	since := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	repo := newMockScreenshotRepo()
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	count, err := uc.IngestUnderPictureRootSince(ctx, dir, since)
	if err != nil {
		t.Fatalf("IngestUnderPictureRootSince: %v", err)
	}
	if count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}
	if repo.byPath[oldPath] != nil {
		t.Error("old.png should not be ingested")
	}
	if repo.byPath[newPath] == nil {
		t.Fatal("new.png should be ingested")
	}
}

func TestMediaUseCase_IngestUnderPictureRootSince_notADir(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "file.png")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	uc := NewMediaUseCase(newMockScreenshotRepo(), nil, nil)
	count, err := uc.IngestUnderPictureRootSince(context.Background(), f, time.Time{})
	if err != nil {
		t.Fatalf("IngestUnderPictureRootSince: %v", err)
	}
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
}

func TestMediaUseCase_IngestUnderPictureRootSince_missingPath(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	uc := NewMediaUseCase(newMockScreenshotRepo(), nil, nil)
	count, err := uc.IngestUnderPictureRootSince(context.Background(), missing, time.Time{})
	if err == nil {
		t.Fatal("expected error for missing root")
	}
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
}

func TestMediaUseCase_IngestUnderPictureRootSince_contextCancelDuringWalk(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "n.png")
	_ = os.WriteFile(p, []byte("x"), 0o644)
	future := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	_ = os.Chtimes(p, future, future)

	repo := newMockScreenshotRepo()
	uc := NewMediaUseCase(repo, nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := uc.IngestUnderPictureRootSince(ctx, dir, time.Time{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestMediaUseCase_ReindexScreenshots(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "screenshots")
	_ = os.MkdirAll(basePath, 0755)
	path := filepath.Join(basePath, "shot.png")
	_ = os.WriteFile(path, []byte("fake"), 0644)

	repo := newMockScreenshotRepo()
	s := &media.Screenshot{
		ID:        "id-1",
		FilePath:  path,
		WorldID:   "",
		WorldName: "",
		TakenAt:   nil,
	}
	_ = repo.Save(context.Background(), s)

	withScreenshotMetadataExtract(t, stubScreenshotMetadata("wrld_reindexed", "Reindexed World", "", ""))
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	updated, err := uc.ReindexScreenshots(ctx, basePath)
	if err != nil {
		t.Fatalf("ReindexScreenshots: %v", err)
	}
	if updated != 1 {
		t.Errorf("ReindexScreenshots: updated = %d, want 1", updated)
	}

	got, _ := repo.GetByID(ctx, "id-1")
	if got.WorldID != "wrld_reindexed" {
		t.Errorf("WorldID = %q, want wrld_reindexed", got.WorldID)
	}
	if got.WorldName != "Reindexed World" {
		t.Errorf("WorldName = %q, want Reindexed World", got.WorldName)
	}
}

func TestMediaUseCase_IngestScreenshotFile_UpsertsWorldInfo(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ingest_world.png")
	if err := writeTestPNG(path, 32, 24); err != nil {
		t.Fatalf("writeTestPNG: %v", err)
	}
	repo := newMockScreenshotRepo()
	worldRepo := &mockWorldInfoRepo{}
	withScreenshotMetadataExtract(t, stubScreenshotMetadata("wrld_ingest", "Ingest World", "", ""))
	uc := NewMediaUseCase(repo, worldRepo, nil)
	ctx := context.Background()

	s, created, err := uc.IngestScreenshotFile(ctx, path)
	if err != nil {
		t.Fatalf("IngestScreenshotFile: %v", err)
	}
	if !created || s == nil {
		t.Fatalf("want new row")
	}
	if len(worldRepo.upsertDisplayCalls) != 1 {
		t.Fatalf("UpsertDisplayName calls = %d, want 1", len(worldRepo.upsertDisplayCalls))
	}
	if len(worldRepo.upsertVisitCalls) != 0 {
		t.Fatalf("UpsertVisit calls = %d, want 0", len(worldRepo.upsertVisitCalls))
	}
	c := worldRepo.upsertDisplayCalls[0]
	if c.worldID != "wrld_ingest" || c.displayName != "Ingest World" {
		t.Errorf("UpsertDisplayName args = (%q, %q), want (wrld_ingest, Ingest World)", c.worldID, c.displayName)
	}
	if s.TakenAt != nil && !c.at.Equal(*s.TakenAt) {
		t.Errorf("UpsertDisplayName at = %v, want screenshot TakenAt %v", c.at, *s.TakenAt)
	}
}

func TestMediaUseCase_IngestScreenshotFile_UpsertsWorldVisitWhenNameEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ingest_visit.png")
	if err := writeTestPNG(path, 16, 16); err != nil {
		t.Fatalf("writeTestPNG: %v", err)
	}
	repo := newMockScreenshotRepo()
	worldRepo := &mockWorldInfoRepo{}
	withScreenshotMetadataExtract(t, stubScreenshotMetadata("wrld_noidname", "", "", ""))
	uc := NewMediaUseCase(repo, worldRepo, nil)
	ctx := context.Background()

	_, created, err := uc.IngestScreenshotFile(ctx, path)
	if err != nil {
		t.Fatalf("IngestScreenshotFile: %v", err)
	}
	if !created {
		t.Fatal("want new row")
	}
	if len(worldRepo.upsertVisitCalls) != 1 {
		t.Fatalf("UpsertVisit calls = %d, want 1", len(worldRepo.upsertVisitCalls))
	}
	if len(worldRepo.upsertDisplayCalls) != 0 {
		t.Fatalf("UpsertDisplayName calls = %d, want 0", len(worldRepo.upsertDisplayCalls))
	}
	if worldRepo.upsertVisitCalls[0].worldID != "wrld_noidname" {
		t.Errorf("worldID = %q", worldRepo.upsertVisitCalls[0].worldID)
	}
}

func TestMediaUseCase_ReindexScreenshots_UpsertsWorldInfo(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "screenshots")
	_ = os.MkdirAll(basePath, 0755)
	path := filepath.Join(basePath, "reindex_world.png")
	_ = os.WriteFile(path, []byte("fake"), 0644)

	repo := newMockScreenshotRepo()
	s := &media.Screenshot{
		ID:        "id-rw",
		FilePath:  path,
		WorldID:   "",
		WorldName: "",
		TakenAt:   nil,
	}
	_ = repo.Save(context.Background(), s)

	worldRepo := &mockWorldInfoRepo{}
	withScreenshotMetadataExtract(t, stubScreenshotMetadata("wrld_reidx", "Reidx World", "", ""))
	uc := NewMediaUseCase(repo, worldRepo, nil)
	ctx := context.Background()

	updated, err := uc.ReindexScreenshots(ctx, basePath)
	if err != nil {
		t.Fatalf("ReindexScreenshots: %v", err)
	}
	if updated != 1 {
		t.Fatalf("updated = %d, want 1", updated)
	}
	if len(worldRepo.upsertDisplayCalls) != 1 {
		t.Fatalf("UpsertDisplayName calls = %d, want 1", len(worldRepo.upsertDisplayCalls))
	}
	c := worldRepo.upsertDisplayCalls[0]
	if c.worldID != "wrld_reidx" || c.displayName != "Reidx World" {
		t.Errorf("UpsertDisplayName = (%q, %q)", c.worldID, c.displayName)
	}
}

func TestMediaUseCase_ScanDirectory_ProgressCallbacks(t *testing.T) {
	dir := t.TempDir()
	p1 := filepath.Join(dir, "a.png")
	p2 := filepath.Join(dir, "b.png")
	_ = os.WriteFile(p1, []byte("fake1"), 0644)
	_ = os.WriteFile(p2, []byte("fake2"), 0644)

	repo := newMockScreenshotRepo()
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	var got []ScanProgress
	count, err := uc.ScanDirectory(ctx, dir, func(p ScanProgress) {
		got = append(got, p)
	})
	if err != nil {
		t.Fatalf("ScanDirectory: %v", err)
	}
	if count != 2 {
		t.Errorf("count = %d, want 2", count)
	}

	// listing (final 2/0) + importing 0/2 + two per-file steps
	if len(got) != 4 {
		t.Fatalf("len(progress) = %d, want 4: %#v", len(got), got)
	}
	if got[0].Phase != "listing" || got[0].Current != 2 || got[0].Total != 0 {
		t.Errorf("got[0] = %#v, want listing 2/0", got[0])
	}
	if got[1].Phase != "importing" || got[1].Current != 0 || got[1].Total != 2 || got[1].Item != "" {
		t.Errorf("got[1] = %#v, want importing 0/2", got[1])
	}
	var importItems []string
	for i := 2; i < 4; i++ {
		if got[i].Phase != "importing" || got[i].Total != 2 {
			t.Errorf("got[%d] = %#v, want importing n/2", i, got[i])
		}
		if got[i].Item != "" {
			importItems = append(importItems, got[i].Item)
		}
	}
	if got[2].Current != 1 || got[3].Current != 2 {
		t.Errorf("want Current 1 then 2, got %#v and %#v", got[2], got[3])
	}
	slices.Sort(importItems)
	if !slices.Equal(importItems, []string{"a.png", "b.png"}) {
		t.Errorf("import basenames = %v, want [a.png b.png]", importItems)
	}
}

func TestMediaUseCase_ScanDirectory_ContextCancelDuringWalk(t *testing.T) {
	dir := t.TempDir()
	p1 := filepath.Join(dir, "a.png")
	_ = os.WriteFile(p1, []byte("fake1"), 0o644)

	repo := newMockScreenshotRepo()
	uc := NewMediaUseCase(repo, nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := uc.ScanDirectory(ctx, dir, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ScanDirectory: err = %v, want context.Canceled", err)
	}
}

func TestMediaUseCase_ScanDirectory_ContextCancelDuringImport(t *testing.T) {
	dir := t.TempDir()
	for i := range 5 {
		p := filepath.Join(dir, fmt.Sprintf("f%d.png", i))
		_ = os.WriteFile(p, []byte("x"), 0o644)
	}

	repo := newMockScreenshotRepo()
	uc := NewMediaUseCase(repo, nil, nil)
	ctx, cancel := context.WithCancel(context.Background())

	_, err := uc.ScanDirectory(ctx, dir, func(p ScanProgress) {
		if p.Phase == ScanPhaseImporting && p.Current >= 2 {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ScanDirectory: err = %v, want context.Canceled", err)
	}
}

func TestMediaUseCase_ListScreenshotsInGalleryScope_emptyRoot(t *testing.T) {
	repo := newMockScreenshotRepo()
	_ = repo.Save(context.Background(), &media.Screenshot{ID: "s1", FilePath: "/any.png"})
	uc := NewMediaUseCase(repo, nil, nil)

	list, err := uc.ListScreenshotsInGalleryScope(context.Background(), "", nil)
	if err != nil {
		t.Fatalf("ListScreenshotsInGalleryScope: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("want empty list, got %d", len(list))
	}
}

func TestMediaUseCase_ListScreenshotsInGalleryScope_excludesOutOfScopePaths(t *testing.T) {
	base := t.TempDir()
	inScope := filepath.Join(base, "shot.png")
	if err := os.WriteFile(inScope, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	outScope := filepath.Join(filepath.Dir(base), "other-root", "other.png")

	repo := newMockScreenshotRepo()
	_ = repo.Save(context.Background(), &media.Screenshot{ID: "in", FilePath: inScope})
	_ = repo.Save(context.Background(), &media.Screenshot{ID: "out", FilePath: outScope})

	uc := NewMediaUseCase(repo, nil, nil)
	list, err := uc.ListScreenshotsInGalleryScope(context.Background(), base, nil)
	if err != nil {
		t.Fatalf("ListScreenshotsInGalleryScope: %v", err)
	}
	if len(list) != 1 || list[0].ID != "in" {
		t.Fatalf("list = %#v, want only in-scope row", list)
	}
	if repo.listFilter == nil || repo.listFilter.FilePathPrefix != media.PictureFolderPathPrefix(base) {
		t.Fatalf("FilePathPrefix = %q, want %q", repo.listFilter.FilePathPrefix, media.PictureFolderPathPrefix(base))
	}
}

func TestMediaUseCase_ListScreenshotsInGalleryScope_excludesMissingFiles(t *testing.T) {
	base := t.TempDir()
	existing := filepath.Join(base, "here.png")
	if err := os.WriteFile(existing, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(base, "gone.png")

	repo := newMockScreenshotRepo()
	_ = repo.Save(context.Background(), &media.Screenshot{ID: "here", FilePath: existing})
	_ = repo.Save(context.Background(), &media.Screenshot{ID: "gone", FilePath: missing})

	uc := NewMediaUseCase(repo, nil, nil)
	list, err := uc.ListScreenshotsInGalleryScope(context.Background(), base, nil)
	if err != nil {
		t.Fatalf("ListScreenshotsInGalleryScope: %v", err)
	}
	if len(list) != 1 || list[0].ID != "here" {
		t.Fatalf("list = %#v, want only existing file", list)
	}
	if repo.screenshots["gone"] == nil {
		t.Fatal("missing-file row should remain in DB")
	}
}

func TestMediaUseCase_ListScreenshotsInGalleryScope_preservesWorldFilter(t *testing.T) {
	base := t.TempDir()
	path := filepath.Join(base, "a.png")
	_ = os.WriteFile(path, []byte("x"), 0o644)

	repo := newMockScreenshotRepo()
	_ = repo.Save(context.Background(), &media.Screenshot{ID: "a", FilePath: path, WorldID: "wrld_a"})
	uc := NewMediaUseCase(repo, nil, nil)

	_, err := uc.ListScreenshotsInGalleryScope(context.Background(), base, &media.ScreenshotFilter{WorldID: "wrld_a"})
	if err != nil {
		t.Fatal(err)
	}
	if repo.listFilter == nil || repo.listFilter.WorldID != "wrld_a" {
		t.Fatalf("WorldID filter not passed: %#v", repo.listFilter)
	}
}

func TestMediaUseCase_ListScreenshotsInGalleryScope_cachesStatWithinTTL(t *testing.T) {
	base := t.TempDir()
	const n = 40
	repo := newMockScreenshotRepo()
	for i := 0; i < n; i++ {
		path := filepath.Join(base, fmt.Sprintf("shot-%02d.png", i))
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		_ = repo.Save(context.Background(), &media.Screenshot{ID: fmt.Sprintf("s%02d", i), FilePath: path})
	}
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	calls := 0
	uc.fileExists.stat = func(string) (bool, bool) { calls++; return true, true }

	if _, err := uc.ListScreenshotsInGalleryScope(ctx, base, nil); err != nil {
		t.Fatal(err)
	}
	if calls != n {
		t.Fatalf("first list: stat calls = %d, want %d (one per row)", calls, n)
	}
	if _, err := uc.ListScreenshotsInGalleryScope(ctx, base, nil); err != nil {
		t.Fatal(err)
	}
	if calls != n {
		t.Fatalf("second list within TTL: stat calls = %d, want %d (cache hit)", calls, n)
	}
}

func TestMediaUseCase_ListScreenshotsInGalleryScope_reStatsAfterTTLExpiry(t *testing.T) {
	base := t.TempDir()
	here := filepath.Join(base, "here.png")
	gone := filepath.Join(base, "gone.png")
	if err := os.WriteFile(here, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	repo := newMockScreenshotRepo()
	_ = repo.Save(context.Background(), &media.Screenshot{ID: "here", FilePath: here})
	_ = repo.Save(context.Background(), &media.Screenshot{ID: "gone", FilePath: gone})
	uc := NewMediaUseCase(repo, nil, nil)
	uc.fileExists.ttl = time.Hour
	now := time.Unix(1_000_000, 0)
	uc.fileExists.now = func() time.Time { return now }
	ctx := context.Background()

	assertIDs := func(want ...string) {
		t.Helper()
		list, err := uc.ListScreenshotsInGalleryScope(ctx, base, nil)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, s := range list {
			got = append(got, s.ID)
		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Fatalf("list = %v, want %v", got, want)
		}
	}

	assertIDs("here") // warms cache: here=exists, gone=missing
	if err := os.Remove(here); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(gone, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	assertIDs("here") // stale within TTL: cache still reports here exists, gone missing

	now = now.Add(time.Hour) // expire the cache
	assertIDs("gone")        // re-stat reflects the swap
}

func TestMediaUseCase_ListScreenshotsInGalleryScope_syncInvalidatesCache(t *testing.T) {
	base := t.TempDir()
	a := filepath.Join(base, "a.png")
	b := filepath.Join(base, "b.png")
	for _, p := range []string{a, b} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	repo := newMockScreenshotRepo()
	_ = repo.Save(context.Background(), &media.Screenshot{ID: "a", FilePath: a})
	_ = repo.Save(context.Background(), &media.Screenshot{ID: "b", FilePath: b})
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	list, err := uc.ListScreenshotsInGalleryScope(ctx, base, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("warmup list = %d, want 2", len(list))
	}

	if err = os.Remove(a); err != nil {
		t.Fatal(err)
	}
	list, err = uc.ListScreenshotsInGalleryScope(ctx, base, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("list within TTL = %d, want 2 (cached)", len(list))
	}

	if _, err = uc.SyncPictureFolder(ctx, base, nil); err != nil {
		t.Fatal(err)
	}
	list, err = uc.ListScreenshotsInGalleryScope(ctx, base, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != "b" {
		t.Fatalf("list after sync = %v, want only b", list)
	}
}

func TestMediaUseCase_ListScreenshotsInGalleryScope_ingestInvalidatesCache(t *testing.T) {
	base := t.TempDir()
	path := filepath.Join(base, "restored.png")

	repo := newMockScreenshotRepo()
	_ = repo.Save(context.Background(), &media.Screenshot{ID: "restored", FilePath: path})
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	list, err := uc.ListScreenshotsInGalleryScope(ctx, base, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("warmup list = %d, want 0 (missing)", len(list))
	}

	// Restore the file; within TTL the cached "missing" hides it.
	if err = os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	list, err = uc.ListScreenshotsInGalleryScope(ctx, base, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("list within TTL = %d, want 0 (cached missing)", len(list))
	}

	// Ingest (picture folder watcher hook) drops the cached entry for the path.
	s, created, err := uc.IngestScreenshotFile(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if created || s == nil || s.ID != "restored" {
		t.Fatalf("ingest = %+v created=%v, want existing row restored", s, created)
	}

	list, err = uc.ListScreenshotsInGalleryScope(ctx, base, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != "restored" {
		t.Fatalf("list after ingest = %v, want restored", list)
	}
}

func TestMediaUseCase_ingestScreenshotFile_bulkModeKeepsCache(t *testing.T) {
	base := t.TempDir()
	path := filepath.Join(base, "shot.png")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := newMockScreenshotRepo()
	_ = repo.Save(context.Background(), &media.Screenshot{ID: "s1", FilePath: path})
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	calls := 0
	uc.fileExists.stat = func(string) (bool, bool) { calls++; return true, true }

	if _, err := uc.ListScreenshotsInGalleryScope(ctx, base, nil); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("warmup list: stat calls = %d, want 1", calls)
	}

	// Bulk flows pass invalidateCache=false: no per-path generation bump, so the
	// cache populated by a concurrent listing is not discarded mid-sync.
	if _, _, err := uc.ingestScreenshotFile(ctx, path, false); err != nil {
		t.Fatal(err)
	}
	if _, err := uc.ListScreenshotsInGalleryScope(ctx, base, nil); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("list after bulk-style ingest: stat calls = %d, want 1 (cache kept)", calls)
	}
}

func TestMediaUseCase_ListScreenshotsInGalleryScope_ingestUnderRootInvalidatesCache(t *testing.T) {
	base := t.TempDir()
	path := filepath.Join(base, "later.png")

	repo := newMockScreenshotRepo()
	_ = repo.Save(context.Background(), &media.Screenshot{ID: "later", FilePath: path})
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	if _, err := uc.ListScreenshotsInGalleryScope(ctx, base, nil); err != nil {
		t.Fatal(err)
	}

	// File appears on disk after the cached "missing" result; the automatic
	// ingest pass invalidates the cache on success.
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := uc.IngestUnderPictureRootSince(ctx, base, time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}

	list, err := uc.ListScreenshotsInGalleryScope(ctx, base, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != "later" {
		t.Fatalf("list after ingest-under-root = %v, want later", list)
	}
}

func BenchmarkListScreenshotsInGalleryScope(b *testing.B) {
	const n = 300
	base := b.TempDir()
	repo := newMockScreenshotRepo()
	for i := 0; i < n; i++ {
		path := filepath.Join(base, fmt.Sprintf("shot-%03d.png", i))
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			b.Fatal(err)
		}
		_ = repo.Save(context.Background(), &media.Screenshot{ID: fmt.Sprintf("s%03d", i), FilePath: path})
	}
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	// Simulate a per-row stat cost so the cache benefit is measurable.
	uc.fileExists.stat = func(path string) (bool, bool) {
		time.Sleep(2 * time.Microsecond)
		return statScreenshotFile(path)
	}

	b.Run("cached", func(b *testing.B) {
		if _, err := uc.ListScreenshotsInGalleryScope(ctx, base, nil); err != nil {
			b.Fatal(err)
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := uc.ListScreenshotsInGalleryScope(ctx, base, nil); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("uncached", func(b *testing.B) {
		uc.fileExists.ttl = 0 // every lookup is stale -> re-stat on each listing
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := uc.ListScreenshotsInGalleryScope(ctx, base, nil); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestMediaUseCase_ListGetDeleteScreenshot(t *testing.T) {
	repo := newMockScreenshotRepo()
	s := &media.Screenshot{ID: "s-del", FilePath: "/tmp/x.png"}
	_ = repo.Save(context.Background(), s)
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()
	list, err := uc.ListScreenshots(ctx, nil)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListScreenshots = %d err=%v", len(list), err)
	}
	got, err := uc.GetScreenshot(ctx, "s-del")
	if err != nil || got == nil || got.ID != "s-del" {
		t.Fatalf("GetScreenshot = %+v err=%v", got, err)
	}
	if err := uc.DeleteScreenshot(ctx, "s-del"); err != nil {
		t.Fatal(err)
	}
	if repo.screenshots["s-del"] != nil {
		t.Fatal("expected deleted")
	}
}

func TestMediaUseCase_ReindexScreenshots_updatesStaleFileSize(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "shots")
	_ = os.MkdirAll(basePath, 0755)
	path := filepath.Join(basePath, "size.png")
	_ = os.WriteFile(path, []byte("12345678"), 0644)

	oldSize := int64(1)
	repo := newMockScreenshotRepo()
	s := &media.Screenshot{ID: "sz1", FilePath: path, FileSizeBytes: &oldSize}
	_ = repo.Save(context.Background(), s)

	uc := NewMediaUseCase(repo, nil, nil)
	updated, err := uc.ReindexScreenshots(context.Background(), basePath)
	if err != nil || updated != 1 {
		t.Fatalf("updated = %d err=%v", updated, err)
	}
	got, _ := repo.GetByID(context.Background(), "sz1")
	if got.FileSizeBytes == nil || *got.FileSizeBytes != 8 {
		t.Fatalf("FileSizeBytes = %v", got.FileSizeBytes)
	}
}

func TestMediaUseCase_ReindexScreenshots_regeneratesStaleThumbnail(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "shots")
	_ = os.MkdirAll(basePath, 0755)
	path := filepath.Join(basePath, "thumb.png")
	if err := writeTestPNG(path, 64, 64); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(path)
	size := info.Size()

	repo := newMockScreenshotRepo()
	s := &media.Screenshot{ID: "stale", FilePath: path, FileSizeBytes: &size}
	_ = repo.Save(context.Background(), s)
	_ = repo.UpsertThumbnail(context.Background(), "stale", &media.ScreenshotThumbnail{
		JpegBlob:      []byte{0xff, 0xd8, 0xff, 0x00},
		SourceSize:    size + 999,
		SourceModUnix: info.ModTime().Unix(),
	})

	uc := NewMediaUseCase(repo, nil, nil)
	updated, err := uc.ReindexScreenshots(context.Background(), basePath)
	if err != nil || updated != 1 {
		t.Fatalf("updated = %d err=%v", updated, err)
	}
	if repo.thumbs["stale"] == nil || repo.thumbs["stale"].SourceSize != size {
		t.Fatalf("thumb = %+v", repo.thumbs["stale"])
	}
}

func TestMediaUseCase_prepareScreenshotThumbnailJPEG_usesJpegSource(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "photo.jpg")
	if err := writeTestJPEG(path, 120, 90); err != nil {
		t.Fatal(err)
	}
	repo := newMockScreenshotRepo()
	s := &media.Screenshot{ID: "jpg1", FilePath: path}
	_ = repo.Save(context.Background(), s)
	uc := NewMediaUseCase(repo, nil, nil)
	if err := uc.EnsureScreenshotThumbnail(context.Background(), "jpg1"); err != nil {
		t.Fatalf("EnsureScreenshotThumbnail: %v", err)
	}
	if repo.thumbs["jpg1"] == nil || len(repo.thumbs["jpg1"].JpegBlob) == 0 {
		t.Fatal("expected thumbnail bytes")
	}
}

func TestMediaUseCase_prepareScreenshotThumbnailJPEG_invalidCachedBlobRegenerates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "shot.png")
	if err := writeTestPNG(path, 32, 32); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(path)
	repo := newMockScreenshotRepo()
	s := &media.Screenshot{ID: "badcache", FilePath: path}
	_ = repo.Save(context.Background(), s)
	_ = repo.UpsertThumbnail(context.Background(), "badcache", &media.ScreenshotThumbnail{
		JpegBlob:      []byte("not-a-jpeg"),
		SourceSize:    info.Size(),
		SourceModUnix: info.ModTime().Unix(),
	})
	uc := NewMediaUseCase(repo, nil, nil)
	if err := uc.EnsureScreenshotThumbnail(context.Background(), "badcache"); err != nil {
		t.Fatal(err)
	}
	if !isJpegBlob(repo.thumbs["badcache"].JpegBlob) {
		t.Fatal("expected regenerated jpeg blob")
	}
}

func TestMediaUseCase_IngestScreenshotFile_skipsDirectory(t *testing.T) {
	dir := t.TempDir()
	uc := NewMediaUseCase(newMockScreenshotRepo(), nil, nil)
	s, created, err := uc.IngestScreenshotFile(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if created || s != nil {
		t.Fatalf("want skip directory, got s=%v created=%v", s, created)
	}
}

func writeTestJPEG(path string, w, h int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	if encErr := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); encErr != nil {
		return encErr
	}
	_, err = f.Write(buf.Bytes())
	return err
}

func TestMediaUseCase_ReindexScreenshots_skipsMissingFileOnDisk(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "shots")
	_ = os.MkdirAll(basePath, 0755)
	missing := filepath.Join(basePath, "gone.png")
	repo := newMockScreenshotRepo()
	sz := int64(1)
	_ = repo.Save(context.Background(), &media.Screenshot{ID: "gone", FilePath: missing, FileSizeBytes: &sz})
	uc := NewMediaUseCase(repo, nil, nil)
	updated, err := uc.ReindexScreenshots(context.Background(), basePath)
	if err != nil || updated != 0 {
		t.Fatalf("updated = %d err=%v", updated, err)
	}
}

func TestMediaUseCase_ReindexScreenshots_skipsExtractWhenMetadataCurrent(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "shots")
	_ = os.MkdirAll(basePath, 0755)
	path := filepath.Join(basePath, "ok.png")
	_ = os.WriteFile(path, []byte("same"), 0o644)
	info, _ := os.Stat(path)
	size := info.Size()

	repo := newMockScreenshotRepo()
	_ = repo.Save(context.Background(), &media.Screenshot{
		ID: "ok", FilePath: path, WorldID: "wrld_ok", FileSizeBytes: &size,
	})
	_ = repo.UpsertThumbnail(context.Background(), "ok", &media.ScreenshotThumbnail{
		JpegBlob:      []byte{0xff, 0xd8},
		SourceSize:    size,
		SourceModUnix: info.ModTime().Unix(),
	})

	counter := &extractCallCounter{inner: stubScreenshotMetadata("wrld_other", "", "", "")}
	withScreenshotMetadataExtract(t, counter.call)
	uc := NewMediaUseCase(repo, nil, nil)
	updated, err := uc.ReindexScreenshots(context.Background(), basePath)
	if err != nil {
		t.Fatalf("ReindexScreenshots: %v", err)
	}
	if updated != 0 {
		t.Fatalf("updated = %d, want 0", updated)
	}
	if len(counter.paths) != 0 {
		t.Fatalf("Extract calls = %d, want 0", len(counter.paths))
	}
}

func TestMediaUseCase_SyncPictureFolder_ingestsAndReindexesEmptyWorldID(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "shots")
	_ = os.MkdirAll(basePath, 0755)

	existingPath := filepath.Join(basePath, "old.png")
	_ = os.WriteFile(existingPath, []byte("old"), 0o644)
	newPath := filepath.Join(basePath, "new.png")
	_ = os.WriteFile(newPath, []byte("new"), 0o644)

	repo := newMockScreenshotRepo()
	_ = repo.Save(context.Background(), &media.Screenshot{
		ID: "old", FilePath: existingPath, WorldID: "",
	})

	counter := &extractCallCounter{inner: stubScreenshotMetadata("wrld_sync", "Sync World", "", "")}
	withScreenshotMetadataExtract(t, counter.call)
	uc := NewMediaUseCase(repo, nil, nil)

	total, err := uc.SyncPictureFolder(context.Background(), basePath, nil)
	if err != nil {
		t.Fatalf("SyncPictureFolder: %v", err)
	}
	if total < 2 {
		t.Fatalf("total = %d, want at least 2 (1 ingest + 1 reindex)", total)
	}

	gotOld, _ := repo.GetByID(context.Background(), "old")
	if gotOld.WorldID != "wrld_sync" {
		t.Errorf("old WorldID = %q", gotOld.WorldID)
	}
	if _, ok := repo.byPath[newPath]; !ok {
		t.Fatal("expected new file ingested")
	}
	// New file: extract once on ingest only, not again on reindex skip list.
	newExtracts := 0
	for _, p := range counter.paths {
		if p == filepath.Clean(newPath) {
			newExtracts++
		}
	}
	if newExtracts != 1 {
		t.Fatalf("Extract on new file = %d, want 1", newExtracts)
	}
}
