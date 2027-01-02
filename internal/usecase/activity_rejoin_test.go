package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"vrchat-tweaker/internal/domain/activity"
	"vrchat-tweaker/internal/domain/media"
)

const testRejoinInst = "wrld_test1111-1111-4111-8111-111111111101:42~public"

type fakeRejoinPlayRepo struct {
	sessions []*activity.PlaySession
	err      error
}

func (f *fakeRejoinPlayRepo) List(context.Context, time.Time, time.Time) ([]*activity.PlaySession, error) {
	return f.sessions, f.err
}
func (f *fakeRejoinPlayRepo) ListByWorldID(_ context.Context, worldID string) ([]*activity.PlaySession, error) {
	if f.err != nil {
		return nil, f.err
	}
	prefix := strings.TrimSpace(worldID) + ":"
	var out []*activity.PlaySession
	for _, s := range f.sessions {
		if strings.HasPrefix(s.InstanceID, prefix) {
			out = append(out, s)
		}
	}
	return out, nil
}
func (f *fakeRejoinPlayRepo) ListOverlappingAt(_ context.Context, at time.Time) ([]*activity.PlaySession, error) {
	if f.err != nil {
		return nil, f.err
	}
	var out []*activity.PlaySession
	for _, s := range f.sessions {
		if media.SessionOverlapsAt(media.SessionAtTime{
			InstanceID: s.InstanceID,
			WorldID:    activity.WorldIDFromInstanceKey(s.InstanceID),
			StartTime:  s.StartTime,
			EndTime:    s.EndTime,
		}, at) {
			out = append(out, s)
		}
	}
	return out, nil
}
func (f *fakeRejoinPlayRepo) GetByID(_ context.Context, id string) (*activity.PlaySession, error) {
	if f.err != nil {
		return nil, f.err
	}
	for _, s := range f.sessions {
		if s != nil && s.ID == id {
			return s, nil
		}
	}
	return nil, nil
}
func (f *fakeRejoinPlayRepo) Save(context.Context, *activity.PlaySession) error { return nil }
func (f *fakeRejoinPlayRepo) FindLatestWithoutEndTime(context.Context) (*activity.PlaySession, error) {
	return nil, nil
}
func (f *fakeRejoinPlayRepo) FindLatestWithInstanceID(context.Context) (*activity.PlaySession, error) {
	if f.err != nil {
		return nil, f.err
	}
	var best *activity.PlaySession
	for _, s := range f.sessions {
		if s == nil || s.InstanceID == "" {
			continue
		}
		if best == nil || s.StartTime.After(best.StartTime) {
			best = s
		}
	}
	return best, nil
}
func (f *fakeRejoinPlayRepo) FindOpenForLogSource(context.Context, string) (*activity.PlaySession, error) {
	return nil, nil
}
func (f *fakeRejoinPlayRepo) FindAllWithoutEndTime(context.Context) ([]*activity.PlaySession, error) {
	return nil, nil
}
func (f *fakeRejoinPlayRepo) Count(context.Context) (int64, error) { return 0, nil }
func (f *fakeRejoinPlayRepo) DeleteOlderThan(context.Context, time.Time) (int64, error) {
	return 0, nil
}

type fakeRejoinWorldRepo struct {
	names map[string]string
}

func (f *fakeRejoinWorldRepo) UpsertVisit(context.Context, string, time.Time) error { return nil }
func (f *fakeRejoinWorldRepo) UpsertDisplayName(context.Context, string, string, time.Time) error {
	return nil
}
func (f *fakeRejoinWorldRepo) UpsertAPIMetadata(context.Context, string, string, string, string, string, time.Time) error {
	return nil
}
func (f *fakeRejoinWorldRepo) GetByWorldID(_ context.Context, worldID string) (*activity.WorldInfo, error) {
	if f.names == nil {
		return nil, nil
	}
	name, ok := f.names[worldID]
	if !ok || name == "" {
		return nil, nil
	}
	return &activity.WorldInfo{WorldID: worldID, DisplayName: name}, nil
}

func TestGetRejoinTarget_noSessions(t *testing.T) {
	uc := NewActivityUseCase(&fakeRejoinPlayRepo{}, &memEncounterRepo{}, &fakeAppSettingsRepo{m: map[string]string{}}, nil, nil, nil, nil)
	got, err := uc.GetRejoinTarget(context.Background())
	if err != nil || got != nil {
		t.Fatalf("got=%v err=%v", got, err)
	}
}

func TestGetRejoinTarget_skipsEmptyInstanceID(t *testing.T) {
	t0 := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	t1 := time.Date(2024, 1, 1, 11, 0, 0, 0, time.UTC)
	repo := &fakeRejoinPlayRepo{sessions: []*activity.PlaySession{
		{ID: "empty", StartTime: t1, InstanceID: ""},
		{ID: "good", StartTime: t0, InstanceID: testRejoinInst},
	}}
	uc := NewActivityUseCase(repo, &memEncounterRepo{}, &fakeAppSettingsRepo{m: map[string]string{}}, nil, nil, nil, nil)
	got, err := uc.GetRejoinTarget(context.Background())
	if err != nil || got == nil || got.InstanceID != testRejoinInst {
		t.Fatalf("got=%v err=%v", got, err)
	}
}

func TestGetRejoinTarget_picksLatestStartTime(t *testing.T) {
	t0 := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	t1 := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	repo := &fakeRejoinPlayRepo{sessions: []*activity.PlaySession{
		{ID: "old", StartTime: t0, InstanceID: "wrld_old:1~public"},
		{ID: "new", StartTime: t1, InstanceID: testRejoinInst},
	}}
	uc := NewActivityUseCase(repo, &memEncounterRepo{}, &fakeAppSettingsRepo{m: map[string]string{}}, nil, nil, nil, nil)
	got, err := uc.GetRejoinTarget(context.Background())
	if err != nil || got == nil || got.PlaySessionID != "new" {
		t.Fatalf("got=%v err=%v", got, err)
	}
}

func TestGetRejoinTarget_withWorldDisplayName(t *testing.T) {
	wid := activity.WorldIDFromInstanceKey(testRejoinInst)
	repo := &fakeRejoinPlayRepo{sessions: []*activity.PlaySession{
		{ID: "s1", StartTime: time.Now().UTC(), InstanceID: testRejoinInst},
	}}
	world := &fakeRejoinWorldRepo{names: map[string]string{wid: "Test World"}}
	uc := NewActivityUseCase(repo, &memEncounterRepo{}, &fakeAppSettingsRepo{m: map[string]string{}}, nil, world, nil, nil)
	got, err := uc.GetRejoinTarget(context.Background())
	if err != nil || got == nil || got.WorldDisplayName != "Test World" {
		t.Fatalf("got=%v err=%v", got, err)
	}
}

func TestGetRejoinTarget_dbError(t *testing.T) {
	repo := &fakeRejoinPlayRepo{err: errors.New("db down")}
	uc := NewActivityUseCase(repo, &memEncounterRepo{}, &fakeAppSettingsRepo{m: map[string]string{}}, nil, nil, nil, nil)
	got, err := uc.GetRejoinTarget(context.Background())
	if err == nil || got != nil {
		t.Fatalf("got=%v err=%v", got, err)
	}
}

func TestResolveRejoinTarget_emptyPlaySessionID(t *testing.T) {
	uc := NewActivityUseCase(&fakeRejoinPlayRepo{}, &memEncounterRepo{}, &fakeAppSettingsRepo{m: map[string]string{}}, nil, nil, nil, nil)
	_, err := uc.ResolveRejoinTarget(context.Background(), "")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestResolveRejoinTarget_stillLatest(t *testing.T) {
	repo := &fakeRejoinPlayRepo{sessions: []*activity.PlaySession{
		{ID: "s1", StartTime: time.Now().UTC(), InstanceID: testRejoinInst},
	}}
	uc := NewActivityUseCase(repo, &memEncounterRepo{}, &fakeAppSettingsRepo{m: map[string]string{}}, nil, nil, nil, nil)
	got, err := uc.ResolveRejoinTarget(context.Background(), "s1")
	if err != nil || got == nil || got.PlaySessionID != "s1" {
		t.Fatalf("got=%v err=%v", got, err)
	}
}

func TestResolveRejoinTarget_staleSession(t *testing.T) {
	t0 := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	t1 := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	repo := &fakeRejoinPlayRepo{sessions: []*activity.PlaySession{
		{ID: "old", StartTime: t0, InstanceID: "wrld_old:1~public"},
		{ID: "new", StartTime: t1, InstanceID: testRejoinInst},
	}}
	uc := NewActivityUseCase(repo, &memEncounterRepo{}, &fakeAppSettingsRepo{m: map[string]string{}}, nil, nil, nil, nil)
	_, err := uc.ResolveRejoinTarget(context.Background(), "old")
	if err == nil {
		t.Fatal("expected stale error")
	}
}
