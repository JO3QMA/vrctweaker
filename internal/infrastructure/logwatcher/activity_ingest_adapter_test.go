package logwatcher

import (
	"context"
	"errors"
	"testing"
	"time"

	"vrchat-tweaker/internal/domain/activity"
	"vrchat-tweaker/internal/testvrc"
	"vrchat-tweaker/internal/usecase"
)

const testWorldID = "wrld_beddab1e-fee1-cafe-f00d-ca7c0dd1eca7"

var testFullInstance = testWorldID + ":41550~hidden(" + testvrc.EmbedUserID + ")~region(jp)"

type spyWorldInfoRepo struct {
	displayNameCalls []struct {
		worldID     string
		displayName string
	}
}

func (s *spyWorldInfoRepo) UpsertVisit(context.Context, string, time.Time) error { return nil }

func (s *spyWorldInfoRepo) UpsertDisplayName(_ context.Context, worldID, displayName string, _ time.Time) error {
	s.displayNameCalls = append(s.displayNameCalls, struct {
		worldID     string
		displayName string
	}{worldID, displayName})
	return nil
}

func (s *spyWorldInfoRepo) UpsertAPIMetadata(context.Context, string, string, string, string, string, time.Time) error {
	return nil
}

func (s *spyWorldInfoRepo) GetByWorldID(context.Context, string) (*activity.WorldInfo, error) {
	return nil, nil
}

type stubPlaySessionRepo struct{}

func (stubPlaySessionRepo) List(context.Context, time.Time, time.Time) ([]*activity.PlaySession, error) {
	return nil, nil
}

func (stubPlaySessionRepo) ListByWorldID(context.Context, string) ([]*activity.PlaySession, error) {
	return []*activity.PlaySession{}, nil
}

func (stubPlaySessionRepo) ListOverlappingAt(context.Context, time.Time) ([]*activity.PlaySession, error) {
	return nil, nil
}

func (stubPlaySessionRepo) GetByID(context.Context, string) (*activity.PlaySession, error) {
	return nil, nil
}

func (stubPlaySessionRepo) Save(context.Context, *activity.PlaySession) error { return nil }

func (stubPlaySessionRepo) FindLatestWithoutEndTime(context.Context) (*activity.PlaySession, error) {
	return nil, nil
}

func (stubPlaySessionRepo) FindLatestWithInstanceID(context.Context) (*activity.PlaySession, error) {
	return nil, nil
}

func (stubPlaySessionRepo) FindOpenForLogSource(context.Context, string) (*activity.PlaySession, error) {
	return nil, nil
}

func (stubPlaySessionRepo) FindAllWithoutEndTime(context.Context) ([]*activity.PlaySession, error) {
	return nil, nil
}

func (stubPlaySessionRepo) Count(context.Context) (int64, error) { return 0, nil }

func (stubPlaySessionRepo) DeleteOlderThan(context.Context, time.Time) (int64, error) {
	return 0, nil
}

type stubEncounterRepo struct{}

func (stubEncounterRepo) List(context.Context, *activity.EncounterFilter) ([]*activity.UserEncounter, error) {
	return nil, nil
}

func (stubEncounterRepo) ListWithContext(context.Context, *activity.EncounterFilter) ([]*activity.EncounterWithContext, error) {
	return nil, nil
}

func (stubEncounterRepo) CountMatching(context.Context, *activity.EncounterFilter) (int, error) {
	return 0, nil
}

func (stubEncounterRepo) Save(context.Context, *activity.UserEncounter) error { return nil }

func (stubEncounterRepo) FindByVRCUserIDAndJoinedAt(context.Context, string, time.Time) (*activity.UserEncounter, error) {
	return nil, nil
}

func (stubEncounterRepo) UpdateEncounter(context.Context, *activity.UserEncounter) error { return nil }

func (stubEncounterRepo) CloseEncounterLeave(context.Context, string, string, time.Time) (int64, error) {
	return 0, nil
}

func (stubEncounterRepo) CloseOpenEncountersAt(context.Context, time.Time) (int64, error) {
	return 0, nil
}

func (stubEncounterRepo) CloseOpenEncountersAtForLogSource(context.Context, string, time.Time) (int64, error) {
	return 0, nil
}

func (stubEncounterRepo) DeleteOlderThan(context.Context, time.Time) (int64, error) { return 0, nil }

func (stubEncounterRepo) DeleteAll(context.Context) (int64, error) { return 0, nil }

func (stubEncounterRepo) Count(context.Context) (int64, error) { return 0, nil }

func (stubEncounterRepo) BackfillMissingWorldContext(context.Context) (int64, error) { return 0, nil }

func (stubEncounterRepo) DeduplicateEncounters(context.Context) (int64, error) { return 0, nil }

type spyEncounterRepo struct {
	stubEncounterRepo
	saves       []*activity.UserEncounter
	byJoin      map[string]*activity.UserEncounter
	closeLeaves []struct {
		VRCUserID string
		At        time.Time
	}
}

func joinKey(vrcUserID string, joinedAt time.Time) string {
	return vrcUserID + "|" + joinedAt.Format(time.RFC3339)
}

func (s *spyEncounterRepo) Save(_ context.Context, e *activity.UserEncounter) error {
	c := *e
	s.saves = append(s.saves, &c)
	if s.byJoin == nil {
		s.byJoin = make(map[string]*activity.UserEncounter)
	}
	cp := c
	s.byJoin[joinKey(e.VRCUserID, e.JoinedAt)] = &cp
	return nil
}

func (s *spyEncounterRepo) FindByVRCUserIDAndJoinedAt(_ context.Context, vrcUserID string, joinedAt time.Time) (*activity.UserEncounter, error) {
	if s.byJoin == nil {
		return nil, nil
	}
	if e, ok := s.byJoin[joinKey(vrcUserID, joinedAt)]; ok {
		cp := *e
		return &cp, nil
	}
	return nil, nil
}

func (s *spyEncounterRepo) UpdateEncounter(_ context.Context, e *activity.UserEncounter) error {
	if s.byJoin == nil {
		return nil
	}
	cur, ok := s.byJoin[joinKey(e.VRCUserID, e.JoinedAt)]
	if !ok {
		return nil
	}
	cur.DisplayName = e.DisplayName
	if cur.InstanceID == "" && e.InstanceID != "" {
		cur.InstanceID = e.InstanceID
	}
	if cur.WorldID == "" && e.WorldID != "" {
		cur.WorldID = e.WorldID
	}
	return nil
}

func (s *spyEncounterRepo) CloseEncounterLeave(_ context.Context, vrcUserID, instanceID string, leftAt time.Time) (int64, error) {
	s.closeLeaves = append(s.closeLeaves, struct {
		VRCUserID string
		At        time.Time
	}{vrcUserID, leftAt})
	return 1, nil
}

type fakeAppSettingsRepo struct {
	m map[string]string
}

func (f *fakeAppSettingsRepo) Get(_ context.Context, key string) (string, error) {
	return f.m[key], nil
}

func (f *fakeAppSettingsRepo) Set(_ context.Context, key, value string) error {
	if f.m == nil {
		f.m = make(map[string]string)
	}
	f.m[key] = value
	return nil
}

func (f *fakeAppSettingsRepo) GetAll(_ context.Context) (map[string]string, error) {
	out := make(map[string]string, len(f.m))
	for k, v := range f.m {
		out[k] = v
	}
	return out, nil
}

const testLogSource = "/tmp/output_log.txt"

func TestActivityIngestAdapter_SuppressEncounterNotify_skipsOnAfterEncounter(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2026, 3, 22, 12, 0, 0, 0, time.UTC)
	var calls int
	cb := func() { calls++ }
	uc := usecase.NewActivityUseCase(stubPlaySessionRepo{}, stubEncounterRepo{}, &fakeAppSettingsRepo{m: make(map[string]string)}, nil, nil, nil, nil)
	a := NewActivityIngestAdapter(uc, ctx, nil, cb, testLogSource)
	a.Handle(&activity.SessionEvent{Type: activity.SessionEventStart, InstanceID: testFullInstance, OccurredAt: base})

	a.SetSuppressEncounterNotify(true)
	a.Handle(&activity.EncounterEvent{
		VRCUserID:     "usr_suppress_test",
		DisplayName:   "A",
		Action:        activity.EncounterActionJoin,
		EncounteredAt: base.Add(time.Second),
	})
	if calls != 0 {
		t.Errorf("onAfterEncounter calls = %d, want 0 while suppressed", calls)
	}

	a.SetSuppressEncounterNotify(false)
	a.Handle(&activity.EncounterEvent{
		VRCUserID:     "usr_suppress_test2",
		DisplayName:   "B",
		Action:        activity.EncounterActionJoin,
		EncounteredAt: base.Add(2 * time.Second),
	})
	if calls != 1 {
		t.Errorf("onAfterEncounter calls = %d, want 1 after unsuppress", calls)
	}
}

func TestActivityIngestAdapter_EndToEndEncounterPersistence(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2026, 3, 18, 0, 1, 0, 0, time.UTC)
	const minasocoWorld = "wrld_c03f8195-3c64-46d8-b5ae-242f214c9404"
	minasocoInst := minasocoWorld + ":98225~hidden(" + testvrc.HiddenHostUserID + ")~region(jp)"
	otherUser := testvrc.OtherPlayerUserID

	spy := &spyEncounterRepo{}
	uc := usecase.NewActivityUseCase(stubPlaySessionRepo{}, spy, &fakeAppSettingsRepo{m: make(map[string]string)}, nil, nil, nil, nil)
	a := NewActivityIngestAdapter(uc, ctx, nil, nil, testLogSource)

	a.Handle(&activity.DestinationSetEvent{
		WorldID:      minasocoWorld,
		FullInstance: minasocoInst,
		OccurredAt:   base,
	})
	a.Handle(&activity.SessionEvent{Type: activity.SessionEventStart, InstanceID: minasocoInst, OccurredAt: base})
	a.Handle(&activity.EncounterEvent{
		VRCUserID:     otherUser,
		DisplayName:   "Nau_UoxoU",
		Action:        activity.EncounterActionJoin,
		EncounteredAt: base,
	})
	a.Handle(&activity.EncounterEvent{
		VRCUserID:     otherUser,
		DisplayName:   "Nau_UoxoU",
		Action:        activity.EncounterActionLeave,
		EncounteredAt: base.Add(time.Second),
	})

	if len(spy.saves) != 1 {
		t.Fatalf("Save calls = %d, want 1", len(spy.saves))
	}
	e := spy.saves[0]
	if e.WorldID != minasocoWorld || e.InstanceID != minasocoInst {
		t.Errorf("Save world_id=%q instance_id=%q, want world %q instance %q",
			e.WorldID, e.InstanceID, minasocoWorld, minasocoInst)
	}
	if len(spy.closeLeaves) != 1 || spy.closeLeaves[0].VRCUserID != otherUser {
		t.Fatalf("closeLeaves = %+v, want one leave for %s", spy.closeLeaves, otherUser)
	}
}

func TestActivityIngestAdapter_ReingestDoesNotDuplicateJoin(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2026, 3, 18, 0, 1, 0, 0, time.UTC)
	const world = "wrld_c03f8195-3c64-46d8-b5ae-242f214c9404"
	inst := world + ":98225~hidden(" + testvrc.HiddenHostUserID + ")~region(jp)"
	otherUser := testvrc.OtherPlayerUserID

	spy := &spyEncounterRepo{}
	uc := usecase.NewActivityUseCase(stubPlaySessionRepo{}, spy, &fakeAppSettingsRepo{m: make(map[string]string)}, nil, nil, nil, nil)
	a := NewActivityIngestAdapter(uc, ctx, nil, nil, testLogSource)

	play := func() {
		a.Handle(&activity.DestinationSetEvent{WorldID: world, FullInstance: inst, OccurredAt: base})
		a.Handle(&activity.SessionEvent{Type: activity.SessionEventStart, InstanceID: inst, OccurredAt: base})
		a.Handle(&activity.EncounterEvent{
			VRCUserID: otherUser, DisplayName: "Nau_UoxoU", Action: activity.EncounterActionJoin, EncounteredAt: base,
		})
	}

	play()
	play()
	if len(spy.saves) != 1 {
		t.Fatalf("Save calls = %d, want 1 after re-ingest", len(spy.saves))
	}
}

type errWorldInfoRepo struct {
	spyWorldInfoRepo
	visitErr   error
	displayErr error
}

func (e *errWorldInfoRepo) UpsertVisit(context.Context, string, time.Time) error {
	return e.visitErr
}

func (e *errWorldInfoRepo) UpsertDisplayName(context.Context, string, string, time.Time) error {
	return e.displayErr
}

type errEncounterRepo struct{ stubEncounterRepo }

func (errEncounterRepo) Save(context.Context, *activity.UserEncounter) error {
	return errors.New("save fail")
}

func (errEncounterRepo) CloseOpenEncountersAt(context.Context, time.Time) (int64, error) {
	return 0, errors.New("close encounters fail")
}

func (errEncounterRepo) CloseOpenEncountersAtForLogSource(context.Context, string, time.Time) (int64, error) {
	return 0, errors.New("close encounters fail")
}

type errPlaySessionRepo struct{ stubPlaySessionRepo }

func (errPlaySessionRepo) Save(context.Context, *activity.PlaySession) error {
	return errors.New("save fail")
}

func (errPlaySessionRepo) FindLatestWithoutEndTime(context.Context) (*activity.PlaySession, error) {
	return &activity.PlaySession{ID: "open", StartTime: time.Now().Add(-time.Minute)}, nil
}

func (errPlaySessionRepo) FindOpenForLogSource(context.Context, string) (*activity.PlaySession, error) {
	return &activity.PlaySession{ID: "open", StartTime: time.Now().Add(-time.Minute)}, nil
}

func (errPlaySessionRepo) FindAllWithoutEndTime(context.Context) ([]*activity.PlaySession, error) {
	return nil, nil
}

func TestActivityIngestAdapter_LogsUpsertErrors(t *testing.T) {
	ctx := context.Background()
	base := time.Now()

	worldRepo := &errWorldInfoRepo{
		visitErr:   errors.New("visit fail"),
		displayErr: errors.New("display fail"),
	}
	uc := usecase.NewActivityUseCase(stubPlaySessionRepo{}, stubEncounterRepo{}, &fakeAppSettingsRepo{m: make(map[string]string)}, nil, worldRepo, nil, nil)
	buf := &raceSafeLogBuffer{}
	h := NewActivityIngestAdapter(uc, ctx, buf.logger(), nil, testLogSource)

	h.Handle(nil)
	h.Handle(&activity.SessionEvent{Type: activity.SessionEventStart, InstanceID: testFullInstance, OccurredAt: base})
	if err := h.Handle(&activity.DestinationSetEvent{WorldID: testWorldID, OccurredAt: base}); err == nil {
		t.Fatal("expected visit error")
	}
	if err := h.Handle(&activity.RoomNameEvent{RoomName: "Room", OccurredAt: base}); err == nil {
		t.Fatal("expected display error")
	}

	if buf.len() < 2 {
		t.Fatalf("logs = %d, want visit and display errors", buf.len())
	}
}

func TestActivityIngestAdapter_SessionStartEmptyInstanceIgnored(t *testing.T) {
	ctx := context.Background()
	h := NewActivityIngestAdapter(
		usecase.NewActivityUseCase(stubPlaySessionRepo{}, stubEncounterRepo{}, &fakeAppSettingsRepo{m: map[string]string{}}, nil, nil, nil, nil),
		ctx, nil, nil, testLogSource,
	)
	h.Handle(&activity.SessionEvent{Type: activity.SessionEventStart, InstanceID: "", OccurredAt: time.Now()})
}

func TestActivityIngestAdapter_EncounterRecordErrorLogged(t *testing.T) {
	ctx := context.Background()
	buf := &raceSafeLogBuffer{}
	encRepo := &errEncounterRepo{}
	uc := usecase.NewActivityUseCase(stubPlaySessionRepo{}, encRepo, &fakeAppSettingsRepo{m: map[string]string{}}, nil, nil, nil, nil)
	h := NewActivityIngestAdapter(uc, ctx, buf.logger(), nil, testLogSource)
	h.Handle(&activity.SessionEvent{Type: activity.SessionEventStart, InstanceID: testFullInstance, OccurredAt: time.Now()})
	h.Handle(&activity.EncounterEvent{
		VRCUserID: "usr_x", DisplayName: "X", Action: activity.EncounterActionJoin, EncounteredAt: time.Now(),
	})
	if buf.len() == 0 {
		t.Fatal("expected encounter error log")
	}
}

func TestActivityIngestAdapter_SessionErrorsLogged(t *testing.T) {
	ctx := context.Background()
	buf := &raceSafeLogBuffer{}
	playRepo := &errPlaySessionRepo{}
	encRepo := &errEncounterRepo{}
	uc := usecase.NewActivityUseCase(playRepo, encRepo, &fakeAppSettingsRepo{m: map[string]string{}}, nil, nil, nil, nil)
	h := NewActivityIngestAdapter(uc, ctx, buf.logger(), nil, testLogSource)
	h.Handle(&activity.SessionEvent{Type: activity.SessionEventStart, InstanceID: testFullInstance, OccurredAt: time.Now()})
	h.Handle(&activity.SessionEvent{Type: activity.SessionEventEnd, OccurredAt: time.Now()})
	if buf.len() < 2 {
		t.Fatalf("expected session error logs, got %d", buf.len())
	}
}

func TestActivityIngestAdapter_DefaultLoggerOnUpsertError(t *testing.T) {
	ctx := context.Background()
	worldRepo := &errWorldInfoRepo{visitErr: errors.New("visit fail")}
	uc := usecase.NewActivityUseCase(stubPlaySessionRepo{}, stubEncounterRepo{}, &fakeAppSettingsRepo{m: map[string]string{}}, nil, worldRepo, nil, nil)
	h := NewActivityIngestAdapter(uc, ctx, nil, nil, testLogSource)
	h.Handle(&activity.DestinationSetEvent{WorldID: testWorldID, OccurredAt: time.Now()})
}

type stubVideoPlaybackRepo struct{}

func (stubVideoPlaybackRepo) Save(context.Context, *activity.VideoPlaybackAttempt) error { return nil }
func (s *stubVideoPlaybackRepo) CompleteFailure(context.Context, string, string, string, time.Time) (int64, error) {
	return 1, nil
}
func (s *stubVideoPlaybackRepo) CompleteSuccess(context.Context, string, string, string, time.Time) (int64, error) {
	return 1, nil
}
func (stubVideoPlaybackRepo) ListWithContext(context.Context) ([]*activity.VideoPlaybackWithContext, error) {
	return nil, nil
}
func (stubVideoPlaybackRepo) DeleteOlderThan(context.Context, time.Time) (int64, error) {
	return 0, nil
}

func TestActivityIngestAdapter_VideoPlaybackNotify(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2026, 3, 18, 0, 10, 0, 0, time.UTC)
	var videoCalls, encCalls int
	uc := usecase.NewActivityUseCase(stubPlaySessionRepo{}, stubEncounterRepo{}, &fakeAppSettingsRepo{m: make(map[string]string)}, nil, nil, &stubVideoPlaybackRepo{}, nil)
	a := NewActivityIngestAdapter(uc, ctx, nil, func() { encCalls++ }, testLogSource)
	a.SetOnAfterVideoPlayback(func() { videoCalls++ })

	a.SetSuppressEncounterNotify(true)
	a.Handle(&activity.VideoPlaybackEvent{URL: "https://youtu.be/boot", OccurredAt: base})
	if videoCalls != 0 {
		t.Fatalf("video notify while suppressed = %d", videoCalls)
	}

	a.SetSuppressEncounterNotify(false)
	a.Handle(&activity.VideoPlaybackEvent{URL: "https://youtu.be/live", OccurredAt: base.Add(time.Second)})
	a.Handle(&activity.VideoPlaybackErrorEvent{Message: "boom", OccurredAt: base.Add(2 * time.Second)})
	if videoCalls != 2 {
		t.Fatalf("videoCalls = %d, want 2 (attempt + failure)", videoCalls)
	}
	if encCalls != 0 {
		t.Fatalf("encCalls = %d, want 0", encCalls)
	}
}

type failOnceVideoSaveRepo struct {
	stubVideoPlaybackRepo
	saved bool
	saves int
}

func (r *failOnceVideoSaveRepo) Save(context.Context, *activity.VideoPlaybackAttempt) error {
	if !r.saved {
		r.saved = true
		return errors.New("transient video save")
	}
	r.saves++
	return nil
}

type failOnceVideoCompleteFailureRepo struct {
	stubVideoPlaybackRepo
	openSaved bool
	failures  int
}

func (r *failOnceVideoCompleteFailureRepo) Save(context.Context, *activity.VideoPlaybackAttempt) error {
	r.openSaved = true
	return nil
}

func (r *failOnceVideoCompleteFailureRepo) CompleteFailure(context.Context, string, string, string, time.Time) (int64, error) {
	if r.failures == 0 {
		r.failures++
		return 0, errors.New("transient complete fail")
	}
	r.failures++
	return 1, nil
}

func TestActivityIngestAdapter_retryVideoAttempt_idempotent(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2026, 3, 18, 0, 10, 0, 0, time.UTC)
	const url = "https://youtu.be/retry-once"
	videoRepo := &failOnceVideoSaveRepo{}
	uc := usecase.NewActivityUseCase(stubPlaySessionRepo{}, stubEncounterRepo{}, &fakeAppSettingsRepo{m: map[string]string{}}, nil, nil, videoRepo, nil)
	a := NewActivityIngestAdapter(uc, ctx, nil, nil, testLogSource)
	a.Handle(&activity.SessionEvent{Type: activity.SessionEventStart, InstanceID: testFullInstance, OccurredAt: base})

	ev := &activity.VideoPlaybackEvent{URL: url, OccurredAt: base.Add(time.Second)}
	if err := a.Handle(ev); err == nil {
		t.Fatal("first handle want error")
	}
	if err := a.Handle(ev); err != nil {
		t.Fatalf("retry handle: %v", err)
	}
	if videoRepo.saves != 1 {
		t.Fatalf("video saves = %d, want 1 after failed-then-success retry", videoRepo.saves)
	}
	// Completing the open attempt must still work (single pending entry).
	if err := a.Handle(&activity.VideoPlaybackErrorEvent{Message: "boom", OccurredAt: base.Add(2 * time.Second)}); err != nil {
		t.Fatalf("complete after retry: %v", err)
	}
}

func TestActivityIngestAdapter_retryVideoError_idempotent(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2026, 3, 18, 0, 10, 0, 0, time.UTC)
	const url = "https://youtu.be/error-retry"
	videoRepo := &failOnceVideoCompleteFailureRepo{}
	uc := usecase.NewActivityUseCase(stubPlaySessionRepo{}, stubEncounterRepo{}, &fakeAppSettingsRepo{m: map[string]string{}}, nil, nil, videoRepo, nil)
	a := NewActivityIngestAdapter(uc, ctx, nil, nil, testLogSource)
	a.Handle(&activity.SessionEvent{Type: activity.SessionEventStart, InstanceID: testFullInstance, OccurredAt: base})
	if err := a.Handle(&activity.VideoPlaybackEvent{URL: url, OccurredAt: base.Add(time.Second)}); err != nil {
		t.Fatal(err)
	}

	errEv := &activity.VideoPlaybackErrorEvent{Message: "boom", OccurredAt: base.Add(2 * time.Second)}
	if err := a.Handle(errEv); err == nil {
		t.Fatal("first error handle want failure")
	}
	if err := a.Handle(errEv); err != nil {
		t.Fatalf("retry error handle: %v", err)
	}
	if videoRepo.failures != 2 {
		t.Fatalf("complete failures = %d, want 2 (fail then success)", videoRepo.failures)
	}
}
