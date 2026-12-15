package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"vrchat-tweaker/internal/domain/activity"
	"vrchat-tweaker/internal/domain/identity"
	"vrchat-tweaker/internal/domain/media"
	"vrchat-tweaker/internal/infrastructure/sqlite"
)

type maintEncounterRepo struct {
	deleteAllN   int64
	deleteAllErr error
}

func (m *maintEncounterRepo) List(context.Context, *activity.EncounterFilter) ([]*activity.UserEncounter, error) {
	return nil, nil
}

func (m *maintEncounterRepo) ListWithContext(context.Context, *activity.EncounterFilter) ([]*activity.EncounterWithContext, error) {
	return nil, nil
}

func (m *maintEncounterRepo) CountMatching(context.Context, *activity.EncounterFilter) (int, error) {
	return 0, nil
}

func (m *maintEncounterRepo) Save(context.Context, *activity.UserEncounter) error { return nil }

func (m *maintEncounterRepo) FindByVRCUserIDAndJoinedAt(context.Context, string, time.Time) (*activity.UserEncounter, error) {
	return nil, nil
}

func (m *maintEncounterRepo) UpdateEncounter(context.Context, *activity.UserEncounter) error {
	return nil
}

func (m *maintEncounterRepo) CloseEncounterLeave(context.Context, string, string, time.Time) (int64, error) {
	return 0, nil
}

func (m *maintEncounterRepo) CloseOpenEncountersAt(context.Context, time.Time) (int64, error) {
	return 0, nil
}

func (m *maintEncounterRepo) CloseOpenEncountersAtForLogSource(context.Context, string, time.Time) (int64, error) {
	return 0, nil
}

func (m *maintEncounterRepo) DeleteOlderThan(context.Context, time.Time) (int64, error) {
	return 0, nil
}

func (m *maintEncounterRepo) DeleteAll(context.Context) (int64, error) {
	return m.deleteAllN, m.deleteAllErr
}

func (m *maintEncounterRepo) Count(context.Context) (int64, error) { return 0, nil }

func (m *maintEncounterRepo) BackfillMissingWorldContext(context.Context) (int64, error) {
	return 0, nil
}

func (m *maintEncounterRepo) DeduplicateEncounters(context.Context) (int64, error) {
	return 0, nil
}

type maintScreenshotRepo struct {
	deleteAllN   int64
	deleteAllErr error
}

func (m *maintScreenshotRepo) List(context.Context, *media.ScreenshotFilter) ([]*media.Screenshot, error) {
	return nil, nil
}

func (m *maintScreenshotRepo) GetByID(context.Context, string) (*media.Screenshot, error) {
	return nil, nil
}

func (m *maintScreenshotRepo) GetByFilePath(context.Context, string) (*media.Screenshot, error) {
	return nil, nil
}

func (m *maintScreenshotRepo) Save(context.Context, *media.Screenshot) error { return nil }

func (m *maintScreenshotRepo) Delete(context.Context, string) error { return nil }

func (m *maintScreenshotRepo) DeleteAll(context.Context) (int64, error) {
	return m.deleteAllN, m.deleteAllErr
}

func (m *maintScreenshotRepo) GetThumbnail(context.Context, string) (*media.ScreenshotThumbnail, error) {
	return nil, nil
}

func (m *maintScreenshotRepo) UpsertThumbnail(context.Context, string, *media.ScreenshotThumbnail) error {
	return nil
}

func (m *maintScreenshotRepo) DeleteThumbnail(context.Context, string) error { return nil }

type maintUserCacheRepo struct {
	deleteAllN   int64
	deleteAllErr error
}

func (m *maintUserCacheRepo) List(context.Context) ([]*identity.UserCache, error) { return nil, nil }

func (m *maintUserCacheRepo) GetByVRCUserID(context.Context, string) (*identity.UserCache, error) {
	return nil, nil
}

func (m *maintUserCacheRepo) GetDisplayNamesByVRCUserIDs(context.Context, []string) (map[string]string, error) {
	return map[string]string{}, nil
}

func (m *maintUserCacheRepo) ListFavorites(context.Context) ([]*identity.UserCache, error) {
	return nil, nil
}

func (m *maintUserCacheRepo) Save(context.Context, *identity.UserCache) error { return nil }

func (m *maintUserCacheRepo) SaveBatch(context.Context, []*identity.UserCache) error { return nil }

func (m *maintUserCacheRepo) Delete(context.Context, string) error { return nil }

func (m *maintUserCacheRepo) DeleteAll(context.Context) (int64, error) {
	return m.deleteAllN, m.deleteAllErr
}

func (m *maintUserCacheRepo) GetSelfBySessionFingerprint(context.Context, string) (*identity.UserCache, error) {
	return nil, nil
}

func (m *maintUserCacheRepo) UpsertSelf(context.Context, *identity.UserCache) error { return nil }

func (m *maintUserCacheRepo) DeleteSelfRows(context.Context) error { return nil }

func (m *maintUserCacheRepo) ListContactsNeedingProfileResolution(context.Context) ([]*identity.UserCache, error) {
	return nil, nil
}

func TestDBMaintenanceUseCase_VacuumDb(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sqlite.Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	uc := NewDBMaintenanceUseCase(
		db,
		&maintEncounterRepo{},
		nil,
		&maintScreenshotRepo{},
		&maintUserCacheRepo{},
		newMockSettingsRepo(),
	)
	if err := uc.VacuumDb(ctx); err != nil {
		t.Fatal(err)
	}
}

type maintFriendAvatarRepo struct {
	deleteAllN   int64
	deleteAllErr error
}

func (m *maintFriendAvatarRepo) Save(context.Context, *activity.FriendAvatarObservation) error {
	return nil
}
func (m *maintFriendAvatarRepo) ListUsageSummariesByVRCUserID(context.Context, string) ([]*activity.FriendAvatarUsageSummary, error) {
	return nil, nil
}
func (m *maintFriendAvatarRepo) DeleteOlderThan(context.Context, time.Time) (int64, error) {
	return 0, nil
}
func (m *maintFriendAvatarRepo) DeleteAll(context.Context) (int64, error) {
	return m.deleteAllN, m.deleteAllErr
}

func TestDBMaintenanceUseCase_ClearEncounters(t *testing.T) {
	ctx := context.Background()
	er := &maintEncounterRepo{deleteAllN: 7}
	uc := NewDBMaintenanceUseCase(nil, er, nil, &maintScreenshotRepo{}, &maintUserCacheRepo{}, newMockSettingsRepo())
	n, err := uc.ClearEncounters(ctx)
	if err != nil || n != 7 {
		t.Fatalf("ClearEncounters: n=%d err=%v", n, err)
	}
	er.deleteAllErr = errors.New("del")
	_, err = uc.ClearEncounters(ctx)
	if err == nil {
		t.Fatal("want error")
	}
}

func TestDBMaintenanceUseCase_ClearEncounters_sumsAvatarRows(t *testing.T) {
	ctx := context.Background()
	uc := NewDBMaintenanceUseCase(nil, &maintEncounterRepo{deleteAllN: 4}, &maintFriendAvatarRepo{deleteAllN: 3}, &maintScreenshotRepo{}, &maintUserCacheRepo{}, newMockSettingsRepo())
	n, err := uc.ClearEncounters(ctx)
	if err != nil || n != 7 {
		t.Fatalf("ClearEncounters: n=%d err=%v", n, err)
	}
}

func TestDBMaintenanceUseCase_ClearScreenshots(t *testing.T) {
	ctx := context.Background()
	sr := &maintScreenshotRepo{deleteAllN: 3}
	uc := NewDBMaintenanceUseCase(nil, &maintEncounterRepo{}, nil, sr, &maintUserCacheRepo{}, newMockSettingsRepo())
	n, err := uc.ClearScreenshots(ctx)
	if err != nil || n != 3 {
		t.Fatalf("ClearScreenshots: n=%d err=%v", n, err)
	}
	sr.deleteAllErr = errors.New("del")
	_, err = uc.ClearScreenshots(ctx)
	if err == nil {
		t.Fatal("want error")
	}
}

func TestDBMaintenanceUseCase_ClearFriendsCache_noAppSettings(t *testing.T) {
	ctx := context.Background()
	ur := &maintUserCacheRepo{deleteAllN: 5}
	uc := NewDBMaintenanceUseCase(nil, &maintEncounterRepo{}, nil, &maintScreenshotRepo{}, ur, nil)
	n, err := uc.ClearFriendsCache(ctx)
	if err != nil || n != 5 {
		t.Fatalf("ClearFriendsCache: n=%d err=%v", n, err)
	}
}

func TestDBMaintenanceUseCase_ClearFriendsCache_clearsSyncKey(t *testing.T) {
	ctx := context.Background()
	settingsRepo := newMockSettingsRepo()
	settingsRepo.m[identity.SettingVRChatFriendsSyncedAt] = "2024-01-01T00:00:00Z"
	ur := &maintUserCacheRepo{deleteAllN: 2}
	uc := NewDBMaintenanceUseCase(nil, &maintEncounterRepo{}, nil, &maintScreenshotRepo{}, ur, settingsRepo)
	n, err := uc.ClearFriendsCache(ctx)
	if err != nil || n != 2 {
		t.Fatalf("ClearFriendsCache: n=%d err=%v", n, err)
	}
	if settingsRepo.m[identity.SettingVRChatFriendsSyncedAt] != "" {
		t.Fatalf("sync key not cleared: %q", settingsRepo.m[identity.SettingVRChatFriendsSyncedAt])
	}
}

func TestDBMaintenanceUseCase_ClearFriendsCache_deleteAllErr(t *testing.T) {
	ctx := context.Background()
	ur := &maintUserCacheRepo{deleteAllErr: errors.New("cache")}
	uc := NewDBMaintenanceUseCase(nil, &maintEncounterRepo{}, nil, &maintScreenshotRepo{}, ur, newMockSettingsRepo())
	_, err := uc.ClearFriendsCache(ctx)
	if err == nil {
		t.Fatal("want error")
	}
}

func TestDBMaintenanceUseCase_ClearFriendsCache_setSyncKeyErr(t *testing.T) {
	ctx := context.Background()
	settingsRepo := newMockSettingsRepo()
	settingsRepo.setErr = errors.New("set failed")
	ur := &maintUserCacheRepo{deleteAllN: 1}
	uc := NewDBMaintenanceUseCase(nil, &maintEncounterRepo{}, nil, &maintScreenshotRepo{}, ur, settingsRepo)
	n, err := uc.ClearFriendsCache(ctx)
	if err == nil {
		t.Fatal("want error")
	}
	if n != 1 {
		t.Fatalf("want row count 1 preserved, got %d", n)
	}
}
