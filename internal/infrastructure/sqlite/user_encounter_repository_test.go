package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"vrchat-tweaker/internal/domain/activity"
	"vrchat-tweaker/internal/domain/identity"
)

func TestUserEncounterRepository_List_FilterVRCUserID(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "t.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}

	repo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	t1 := t0.Add(time.Hour)
	t2 := t0.Add(2 * time.Hour)
	lt1 := t0.Add(30 * time.Minute)
	rows := []activity.UserEncounter{
		{ID: "e1", VRCUserID: "usr_a", DisplayName: "A", InstanceID: "i1", WorldID: "wrld_1", JoinedAt: t0, LeftAt: &lt1},
		{ID: "e2", VRCUserID: "usr_b", DisplayName: "B", InstanceID: "i2", WorldID: "wrld_1", JoinedAt: t1, LeftAt: nil},
		{ID: "e3", VRCUserID: "usr_a", DisplayName: "A", InstanceID: "i3", WorldID: "wrld_2", JoinedAt: t2, LeftAt: nil},
	}
	for i := range rows {
		if saveErr := repo.Save(ctx, &rows[i]); saveErr != nil {
			t.Fatal(saveErr)
		}
	}

	list, err := repo.List(ctx, &activity.EncounterFilter{VRCUserID: "usr_a"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("List VRCUserID=usr_a: got %d rows, want 2", len(list))
	}
	if list[0].ID != "e3" || list[1].ID != "e1" {
		t.Fatalf("order/want e3,e1 got %#v", list)
	}
}

func TestUserEncounterRepository_List_FilterWorldID(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "t.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}

	repo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	lt := t0.Add(time.Minute)
	rows := []activity.UserEncounter{
		{ID: "e1", VRCUserID: "usr_a", DisplayName: "A", InstanceID: "i1", WorldID: "wrld_x", JoinedAt: t0, LeftAt: &lt},
		{ID: "e2", VRCUserID: "usr_b", DisplayName: "B", InstanceID: "i2", WorldID: "wrld_y", JoinedAt: t0.Add(time.Hour), LeftAt: nil},
		{ID: "e3", VRCUserID: "usr_a", DisplayName: "A", InstanceID: "i3", WorldID: "wrld_x", JoinedAt: t0.Add(2 * time.Hour), LeftAt: nil},
	}
	for i := range rows {
		if saveErr := repo.Save(ctx, &rows[i]); saveErr != nil {
			t.Fatal(saveErr)
		}
	}

	list, err := repo.List(ctx, &activity.EncounterFilter{WorldID: "wrld_x"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("List WorldID=wrld_x: got %d rows, want 2", len(list))
	}
}

func TestUserEncounterRepository_ListWithContext_FilterWorldID(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "t.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}

	repo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	rows := []activity.UserEncounter{
		{ID: "e1", VRCUserID: "usr_a", DisplayName: "A", InstanceID: "i1", WorldID: "wrld_only", JoinedAt: t0, LeftAt: nil},
		{ID: "e2", VRCUserID: "usr_b", DisplayName: "B", InstanceID: "i2", WorldID: "wrld_other", JoinedAt: t0.Add(time.Hour), LeftAt: nil},
	}
	for i := range rows {
		if saveErr := repo.Save(ctx, &rows[i]); saveErr != nil {
			t.Fatal(saveErr)
		}
	}

	list, err := repo.ListWithContext(ctx, &activity.EncounterFilter{WorldID: "wrld_only"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("ListWithContext: got %d rows, want 1", len(list))
	}
	if list[0].Encounter.ID != "e1" {
		t.Fatalf("got encounter id %q, want e1", list[0].Encounter.ID)
	}
}

func TestUserEncounterRepository_BackfillMissingWorldContext(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "t.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}

	repo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	rows := []activity.UserEncounter{
		{ID: "e1", VRCUserID: "usr_a", DisplayName: "A", InstanceID: "inst_full", WorldID: "wrld_fill", JoinedAt: t0, LeftAt: nil},
		{ID: "e2", VRCUserID: "usr_b", DisplayName: "B", InstanceID: "", WorldID: "", JoinedAt: t0.Add(time.Minute), LeftAt: nil},
		{ID: "e3", VRCUserID: "usr_c", DisplayName: "C", InstanceID: "", WorldID: "", JoinedAt: t0.Add(2 * time.Minute), LeftAt: nil},
	}
	for i := range rows {
		if saveErr := repo.Save(ctx, &rows[i]); saveErr != nil {
			t.Fatal(saveErr)
		}
	}

	n, err := repo.BackfillMissingWorldContext(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("Backfill updated %d rows, want 2", n)
	}

	list, err := repo.List(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	byID := make(map[string]*activity.UserEncounter, len(list))
	for _, e := range list {
		byID[e.ID] = e
	}
	for _, id := range []string{"e2", "e3"} {
		e := byID[id]
		if e == nil {
			t.Fatalf("missing encounter %s", id)
			return
		}
		if e.WorldID != "wrld_fill" || e.InstanceID != "inst_full" {
			t.Fatalf("encounter %s: world_id=%q instance_id=%q", id, e.WorldID, e.InstanceID)
		}
	}
}

func TestUserEncounterRepository_CloseEncounterLeave(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}
	repo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC)
	if saveErr := repo.Save(ctx, &activity.UserEncounter{
		ID: "x1", VRCUserID: "usr_x", DisplayName: "X", InstanceID: "inst", WorldID: "wrld_w",
		JoinedAt: t0, LeftAt: nil,
	}); saveErr != nil {
		t.Fatal(saveErr)
	}
	left := t0.Add(time.Hour)
	n, err := repo.CloseEncounterLeave(ctx, "usr_x", "", left)
	if err != nil || n != 1 {
		t.Fatalf("CloseEncounterLeave: n=%d err=%v", n, err)
	}
	list, _ := repo.List(ctx, nil)
	if len(list) != 1 || list[0].LeftAt == nil || !list[0].LeftAt.Equal(left) {
		t.Fatalf("after close: %+v", list)
	}
}

func TestUserEncounterRepository_List_AllFilters(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}

	repo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	t1 := t0.Add(time.Hour)
	rows := []activity.UserEncounter{
		{ID: "e1", VRCUserID: "usr_a", DisplayName: "Alice", InstanceID: "inst_1", WorldID: "wrld_x", JoinedAt: t0, LeftAt: nil},
		{ID: "e2", VRCUserID: "usr_b", DisplayName: "Bob", InstanceID: "inst_2", WorldID: "wrld_y", JoinedAt: t1, LeftAt: nil},
		{ID: "e3", VRCUserID: "usr_c", DisplayName: "Alice2", InstanceID: "inst_1", WorldID: "wrld_x", JoinedAt: t1.Add(15 * time.Minute), LeftAt: nil},
	}
	for i := range rows {
		if saveErr := repo.Save(ctx, &rows[i]); saveErr != nil {
			t.Fatal(saveErr)
		}
	}

	from := t0.Add(30 * time.Minute)
	to := t1.Add(30 * time.Minute)
	list, err := repo.List(ctx, &activity.EncounterFilter{
		DisplayName: "Ali",
		InstanceID:  "inst_1",
		From:        &from,
		To:          &to,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != "e3" {
		t.Fatalf("filtered list: %#v", list)
	}
}

func TestUserEncounterRepository_ListWithContext_joinsWorldAndUserCache(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}

	worldRepo := NewWorldInfoRepository(db)
	userRepo := NewUserCacheRepository(db)
	encRepo := NewUserEncounterRepository(db)

	t0 := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	if dnErr := worldRepo.UpsertDisplayName(ctx, "wrld_ctx", "Context World", t0); dnErr != nil {
		t.Fatal(dnErr)
	}
	if saveErr := userRepo.Save(ctx, &identity.UserCache{
		VRCUserID:     "usr_ctx",
		DisplayName:   "CtxUser",
		Status:        "active",
		UserKind:      identity.UserKindFriend,
		LastUpdated:   t0,
		FirstSeenAt:   &t0,
		LastContactAt: &t0,
	}); saveErr != nil {
		t.Fatal(saveErr)
	}
	left := t0.Add(time.Hour)
	if encErr := encRepo.Save(ctx, &activity.UserEncounter{
		ID: "enc_ctx", VRCUserID: "usr_ctx", DisplayName: "CtxUser",
		InstanceID: "inst_ctx", WorldID: "wrld_ctx", JoinedAt: t0, LeftAt: &left,
	}); encErr != nil {
		t.Fatal(encErr)
	}

	list, err := encRepo.ListWithContext(ctx, &activity.EncounterFilter{
		VRCUserID:   "usr_ctx",
		DisplayName: "Ctx",
		InstanceID:  "inst_ctx",
		WorldID:     "wrld_ctx",
		From:        &t0,
		To:          &t0,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("len=%d", len(list))
	}
	row := list[0]
	if row.WorldDisplayName != "Context World" {
		t.Fatalf("WorldDisplayName=%q", row.WorldDisplayName)
	}
	if row.UserFirstSeenAt == nil || !row.UserFirstSeenAt.Equal(t0) {
		t.Fatalf("UserFirstSeenAt=%v", row.UserFirstSeenAt)
	}
	if row.UserLastContactAt == nil || !row.UserLastContactAt.Equal(t0) {
		t.Fatalf("UserLastContactAt=%v", row.UserLastContactAt)
	}
	if !row.IsFirstEncounter {
		t.Fatal("expected IsFirstEncounter")
	}
	if !row.IsListableFriend {
		t.Fatal("expected IsListableFriend for user_kind=friend with display name")
	}
}

func TestUserEncounterRepository_ListWithContext_isListableFriend(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}

	userRepo := NewUserCacheRepository(db)
	encRepo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)

	if saveErr := userRepo.Save(ctx, &identity.UserCache{
		VRCUserID: "usr_friend", DisplayName: "FriendName", Status: "active",
		UserKind: identity.UserKindFriend, LastUpdated: t0,
	}); saveErr != nil {
		t.Fatal(saveErr)
	}
	if saveErr := userRepo.Save(ctx, &identity.UserCache{
		VRCUserID: "usr_contact", DisplayName: "ContactName", Status: "active",
		UserKind: identity.UserKindContact, LastUpdated: t0,
	}); saveErr != nil {
		t.Fatal(saveErr)
	}
	if saveErr := userRepo.Save(ctx, &identity.UserCache{
		VRCUserID: "usr_empty_friend", DisplayName: "   ", Status: "active",
		UserKind: identity.UserKindFriend, LastUpdated: t0,
	}); saveErr != nil {
		t.Fatal(saveErr)
	}

	cases := []struct {
		id, vrcUserID, displayName string
		want                       bool
	}{
		{"enc_friend", "usr_friend", "FriendName", true},
		{"enc_contact", "usr_contact", "ContactName", false},
		{"enc_empty", "usr_empty_friend", "LoggedName", false},
		{"enc_miss", "usr_missing", "NoCache", false},
	}
	for _, tc := range cases {
		if encErr := encRepo.Save(ctx, &activity.UserEncounter{
			ID: tc.id, VRCUserID: tc.vrcUserID, DisplayName: tc.displayName,
			InstanceID: "i", WorldID: "w", JoinedAt: t0,
		}); encErr != nil {
			t.Fatal(encErr)
		}
	}

	list, err := encRepo.ListWithContext(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, row := range list {
		got[row.Encounter.ID] = row.IsListableFriend
	}
	for _, tc := range cases {
		if got[tc.id] != tc.want {
			t.Errorf("%s: IsListableFriend=%v, want %v", tc.id, got[tc.id], tc.want)
		}
	}
}

func TestUserEncounterRepository_ListWithContext_firstEncounterWithinOneSecond(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}

	userRepo := NewUserCacheRepository(db)
	encRepo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	firstSeen := t0
	joinedAt := t0.Add(500 * time.Millisecond)
	if saveErr := userRepo.Save(ctx, &identity.UserCache{
		VRCUserID: "usr_edge", DisplayName: "Edge", Status: "active",
		UserKind: identity.UserKindFriend, LastUpdated: t0,
		FirstSeenAt: &firstSeen, LastContactAt: &t0,
	}); saveErr != nil {
		t.Fatal(saveErr)
	}
	if encErr := encRepo.Save(ctx, &activity.UserEncounter{
		ID: "enc_edge", VRCUserID: "usr_edge", DisplayName: "Edge",
		InstanceID: "i", WorldID: "w", JoinedAt: joinedAt,
	}); encErr != nil {
		t.Fatal(encErr)
	}

	list, err := encRepo.ListWithContext(ctx, nil)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListWithContext: len=%d err=%v", len(list), err)
	}
	if !list[0].IsFirstEncounter {
		t.Fatal("expected IsFirstEncounter within one second")
	}
}

func TestUserEncounterRepository_List_nilFilter(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}
	repo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	if saveErr := repo.Save(ctx, &activity.UserEncounter{
		ID: "only", VRCUserID: "u", DisplayName: "U", InstanceID: "i", WorldID: "w", JoinedAt: t0,
	}); saveErr != nil {
		t.Fatal(saveErr)
	}
	list, err := repo.List(ctx, nil)
	if err != nil || len(list) != 1 {
		t.Fatalf("List nil filter: len=%d err=%v", len(list), err)
	}
}

func TestUserEncounterRepository_DeleteOlderThan_and_Count(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}

	repo := NewUserEncounterRepository(db)
	old := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	newT := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	for _, spec := range []struct {
		id string
		at time.Time
	}{
		{"old", old},
		{"new", newT},
	} {
		if saveErr := repo.Save(ctx, &activity.UserEncounter{
			ID: spec.id, VRCUserID: "u", DisplayName: "U", InstanceID: "i", WorldID: "w",
			JoinedAt: spec.at,
		}); saveErr != nil {
			t.Fatal(saveErr)
		}
	}

	n, err := repo.Count(ctx)
	if err != nil || n != 2 {
		t.Fatalf("Count: n=%d err=%v", n, err)
	}

	cutoff := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	deleted, err := repo.DeleteOlderThan(ctx, cutoff)
	if err != nil || deleted != 1 {
		t.Fatalf("DeleteOlderThan: deleted=%d err=%v", deleted, err)
	}

	n, err = repo.Count(ctx)
	if err != nil || n != 1 {
		t.Fatalf("Count after delete: n=%d err=%v", n, err)
	}

	allDeleted, err := repo.DeleteAll(ctx)
	if err != nil || allDeleted != 1 {
		t.Fatalf("DeleteAll: n=%d err=%v", allDeleted, err)
	}
}

func TestUserEncounterRepository_BackfillMissingWorldContext_noAnchor(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}

	repo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	if saveErr := repo.Save(ctx, &activity.UserEncounter{
		ID: "orphan", VRCUserID: "u", DisplayName: "U", JoinedAt: t0,
	}); saveErr != nil {
		t.Fatal(saveErr)
	}

	n, err := repo.BackfillMissingWorldContext(ctx)
	if err != nil || n != 0 {
		t.Fatalf("Backfill with no anchor: n=%d err=%v", n, err)
	}
}

func TestUserEncounterRepository_BackfillMissingWorldContext_preservesRowInstance(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}

	repo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	rows := []activity.UserEncounter{
		{ID: "e1", VRCUserID: "a", DisplayName: "A", InstanceID: "inst_anchor", WorldID: "wrld_anchor", JoinedAt: t0},
		{ID: "e2", VRCUserID: "b", DisplayName: "B", InstanceID: "inst_own", WorldID: "", JoinedAt: t0.Add(time.Minute)},
	}
	for i := range rows {
		if saveErr := repo.Save(ctx, &rows[i]); saveErr != nil {
			t.Fatal(saveErr)
		}
	}

	n, err := repo.BackfillMissingWorldContext(ctx)
	if err != nil || n != 1 {
		t.Fatalf("Backfill: n=%d err=%v", n, err)
	}
	list, err := repo.List(ctx, &activity.EncounterFilter{VRCUserID: "b"})
	if err != nil || len(list) != 1 {
		t.Fatalf("List: %#v err=%v", list, err)
	}
	if list[0].WorldID != "wrld_anchor" || list[0].InstanceID != "inst_own" {
		t.Fatalf("backfill row: world=%q inst=%q", list[0].WorldID, list[0].InstanceID)
	}
}

func TestUserEncounterRepository_CloseEncounterLeave_noMatch(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}
	repo := NewUserEncounterRepository(db)
	n, err := repo.CloseEncounterLeave(ctx, "nobody", "", time.Now().UTC())
	if err != nil || n != 0 {
		t.Fatalf("CloseEncounterLeave no match: n=%d err=%v", n, err)
	}
}

func TestUserEncounterRepository_DeleteOlderThan_noneRemoved(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}
	repo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	if saveErr := repo.Save(ctx, &activity.UserEncounter{
		ID: "keep", VRCUserID: "u", DisplayName: "U", InstanceID: "i", WorldID: "w", JoinedAt: t0,
	}); saveErr != nil {
		t.Fatal(saveErr)
	}
	n, err := repo.DeleteOlderThan(ctx, t0.Add(-time.Hour))
	if err != nil || n != 0 {
		t.Fatalf("DeleteOlderThan none: n=%d err=%v", n, err)
	}
}

func TestUserEncounterRepository_CloseOpenEncountersAt(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}
	repo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC)
	for _, id := range []string{"a", "b"} {
		if saveErr := repo.Save(ctx, &activity.UserEncounter{
			ID: id, VRCUserID: "usr_" + id, DisplayName: id, InstanceID: "i", WorldID: "w",
			JoinedAt: t0, LeftAt: nil,
		}); saveErr != nil {
			t.Fatal(saveErr)
		}
	}
	at := t0.Add(2 * time.Hour)
	n, err := repo.CloseOpenEncountersAt(ctx, at)
	if err != nil || n != 2 {
		t.Fatalf("CloseOpenEncountersAt: n=%d err=%v", n, err)
	}
	list, _ := repo.List(ctx, nil)
	for _, e := range list {
		if e.LeftAt == nil || !e.LeftAt.Equal(at) {
			t.Fatalf("row %s not closed: %+v", e.ID, e.LeftAt)
		}
	}
}

func TestUserEncounterRepository_CloseEncounterLeave_closesLatestOpenOnly(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}
	repo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC)
	t1 := t0.Add(time.Hour)
	for _, spec := range []struct {
		id, inst string
		join     time.Time
	}{
		{"old", "inst_a", t0},
		{"new", "inst_b", t1},
	} {
		if saveErr := repo.Save(ctx, &activity.UserEncounter{
			ID: spec.id, VRCUserID: "usr_x", DisplayName: "X", InstanceID: spec.inst, WorldID: "w",
			JoinedAt: spec.join, LeftAt: nil,
		}); saveErr != nil {
			t.Fatal(saveErr)
		}
	}
	left := t1.Add(30 * time.Minute)
	n, err := repo.CloseEncounterLeave(ctx, "usr_x", "inst_b", left)
	if err != nil || n != 1 {
		t.Fatalf("CloseEncounterLeave: n=%d err=%v", n, err)
	}
	list, _ := repo.List(ctx, &activity.EncounterFilter{VRCUserID: "usr_x"})
	for _, e := range list {
		switch e.ID {
		case "new":
			if e.LeftAt == nil || !e.LeftAt.Equal(left) {
				t.Fatalf("new row left_at = %v, want %v", e.LeftAt, left)
			}
		case "old":
			if e.LeftAt != nil {
				t.Fatalf("old row should stay open, left_at=%v", e.LeftAt)
			}
		}
	}
}

func TestUserEncounterRepository_CloseOpenEncountersAt_skipsFutureJoins(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}
	repo := NewUserEncounterRepository(db)
	early := time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC)
	late := early.Add(2 * time.Hour)
	if saveErr := repo.Save(ctx, &activity.UserEncounter{
		ID: "late", VRCUserID: "usr_late", DisplayName: "Late", InstanceID: "i", WorldID: "w",
		JoinedAt: late, LeftAt: nil,
	}); saveErr != nil {
		t.Fatal(saveErr)
	}
	n, err := repo.CloseOpenEncountersAt(ctx, early.Add(time.Hour))
	if err != nil || n != 0 {
		t.Fatalf("CloseOpenEncountersAt: n=%d err=%v, want 0", n, err)
	}
	list, _ := repo.List(ctx, nil)
	if list[0].LeftAt != nil {
		t.Fatalf("future join should remain open, left_at=%v", list[0].LeftAt)
	}
}

func TestUserEncounterRepository_DeduplicateEncounters(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}
	repo := NewUserEncounterRepository(db)
	join := time.Date(2026, 6, 22, 22, 51, 17, 0, time.FixedZone("JST", 9*3600))
	validLeave := join.Add(17 * time.Minute)
	invalidLeave := join.Add(-4 * time.Hour)
	for _, spec := range []struct {
		id, inst string
		left     *time.Time
	}{
		{"dup_a", "", &invalidLeave},
		{"dup_b", "wrld_x:1~region(jp)", &validLeave},
	} {
		if saveErr := repo.Save(ctx, &activity.UserEncounter{
			ID: spec.id, VRCUserID: "usr_dup", DisplayName: "User A", InstanceID: spec.inst, WorldID: "wrld_x",
			JoinedAt: join, LeftAt: spec.left,
		}); saveErr != nil {
			t.Fatal(saveErr)
		}
	}
	n, err := repo.DeduplicateEncounters(ctx)
	if err != nil || n < 1 {
		t.Fatalf("DeduplicateEncounters: n=%d err=%v", n, err)
	}
	list, _ := repo.List(ctx, &activity.EncounterFilter{VRCUserID: "usr_dup"})
	if len(list) != 1 {
		t.Fatalf("want 1 row after dedupe, got %d", len(list))
	}
	kept := list[0]
	if kept.InstanceID == "" {
		t.Fatalf("kept row should prefer filled instance_id, got %+v", kept)
	}
	if kept.LeftAt == nil || !kept.LeftAt.Equal(validLeave) {
		t.Fatalf("kept left_at = %v, want %v", kept.LeftAt, validLeave)
	}
}

func TestUserEncounterRepository_ListAndCountPagination(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "t.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}

	repo := NewUserEncounterRepository(db)
	base := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 55; i++ {
		id := fmt.Sprintf("e%d", i)
		join := base.Add(time.Duration(i) * time.Minute)
		if saveErr := repo.Save(ctx, &activity.UserEncounter{
			ID:          id,
			VRCUserID:   "usr_page",
			DisplayName: "PageUser",
			InstanceID:  "inst",
			WorldID:     "wrld_page",
			JoinedAt:    join,
		}); saveErr != nil {
			t.Fatal(saveErr)
		}
	}

	total, err := repo.CountMatching(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if total != 55 {
		t.Fatalf("CountMatching() = %d, want 55", total)
	}

	page1, err := repo.ListWithContext(ctx, &activity.EncounterFilter{
		Limit:  activity.EncounterPageSize,
		Offset: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page1) != activity.EncounterPageSize {
		t.Fatalf("page 1 len = %d, want %d", len(page1), activity.EncounterPageSize)
	}

	page2, err := repo.ListWithContext(ctx, &activity.EncounterFilter{
		Limit:  activity.EncounterPageSize,
		Offset: activity.EncounterPageSize,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page2) != 5 {
		t.Fatalf("page 2 len = %d, want 5", len(page2))
	}

	filteredTotal, err := repo.CountMatching(ctx, &activity.EncounterFilter{DisplayName: "pageuser"})
	if err != nil {
		t.Fatal(err)
	}
	if filteredTotal != 55 {
		t.Fatalf("CountMatching(display name) = %d, want 55", filteredTotal)
	}

	empty, err := repo.List(ctx, &activity.EncounterFilter{
		DisplayName: "nomatch",
		Limit:       activity.EncounterPageSize,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Fatalf("empty filter page len = %d", len(empty))
	}
}

func TestUserEncounterRepository_StayOverlapAndDisplayNameFilter(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "overlap.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}
	repo := NewUserEncounterRepository(db)

	june1 := time.Date(2024, 6, 1, 12, 0, 0, 0, time.Local)
	june1Leave := time.Date(2024, 6, 1, 13, 0, 0, 0, time.Local)
	may31Join := time.Date(2024, 5, 31, 22, 0, 0, 0, time.Local)
	may31Leave := time.Date(2024, 5, 31, 23, 30, 0, 0, time.Local)
	june2Join := time.Date(2024, 6, 2, 9, 0, 0, 0, time.Local)
	openJoin := time.Date(2024, 5, 30, 10, 0, 0, 0, time.Local)

	cases := []*activity.UserEncounter{
		{ID: "in-day", VRCUserID: "u1", DisplayName: "Alpha", InstanceID: "i", JoinedAt: june1, LeftAt: &june1Leave},
		{ID: "before-day", VRCUserID: "u2", DisplayName: "Beta", InstanceID: "i", JoinedAt: may31Join, LeftAt: &may31Leave},
		{ID: "after-day", VRCUserID: "u3", DisplayName: "Alpha", InstanceID: "i", JoinedAt: june2Join},
		{ID: "open-overlap", VRCUserID: "u4", DisplayName: "Gamma", InstanceID: "i", JoinedAt: openJoin},
	}
	for _, enc := range cases {
		if saveErr := repo.Save(ctx, enc); saveErr != nil {
			t.Fatal(saveErr)
		}
	}

	overlapFrom, overlapTo, err := activity.EncounterFilterFromStayOverlapDates("2024-06-01", "2024-06-01")
	if err != nil {
		t.Fatal(err)
	}
	dayFilter := &activity.EncounterFilter{
		StayOverlapFrom: overlapFrom,
		StayOverlapTo:   overlapTo,
	}

	total, err := repo.CountMatching(ctx, dayFilter)
	if err != nil {
		t.Fatal(err)
	}
	// in-day + open-overlap (still open, joined before range end)
	if total != 2 {
		t.Fatalf("CountMatching(overlap day) = %d, want 2", total)
	}

	combo := &activity.EncounterFilter{
		DisplayName:     "alpha",
		StayOverlapFrom: overlapFrom,
		StayOverlapTo:   overlapTo,
	}
	comboTotal, err := repo.CountMatching(ctx, combo)
	if err != nil {
		t.Fatal(err)
	}
	if comboTotal != 1 {
		t.Fatalf("CountMatching(overlap + name) = %d, want 1", comboTotal)
	}

	// Boundary: leave exactly at start of June 1 local should still overlap June 1.
	edgeLeave := time.Date(2024, 6, 1, 0, 0, 0, 0, time.Local)
	if saveErr := repo.Save(ctx, &activity.UserEncounter{
		ID: "edge-leave", VRCUserID: "u5", DisplayName: "Edge", InstanceID: "i",
		JoinedAt: may31Join, LeftAt: &edgeLeave,
	}); saveErr != nil {
		t.Fatal(saveErr)
	}
	afterEdge, err := repo.CountMatching(ctx, dayFilter)
	if err != nil {
		t.Fatal(err)
	}
	if afterEdge != 3 {
		t.Fatalf("CountMatching after edge leave = %d, want 3", afterEdge)
	}
}

func TestUserEncounterRepository_DisplayNameLikeEscapesWildcards(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "like_escape.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if schemaErr := applySchema(db, nil); schemaErr != nil {
		t.Fatal(schemaErr)
	}
	repo := NewUserEncounterRepository(db)
	t0 := time.Date(2024, 6, 1, 12, 0, 0, 0, time.Local)
	for _, enc := range []*activity.UserEncounter{
		{ID: "pct", VRCUserID: "u1", DisplayName: "50% sale", InstanceID: "i", JoinedAt: t0},
		{ID: "plain", VRCUserID: "u2", DisplayName: "50X sale", InstanceID: "i", JoinedAt: t0.Add(time.Minute)},
	} {
		if saveErr := repo.Save(ctx, enc); saveErr != nil {
			t.Fatal(saveErr)
		}
	}
	total, err := repo.CountMatching(ctx, &activity.EncounterFilter{DisplayName: "50%"})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 {
		t.Fatalf("CountMatching(50%%) = %d, want 1 (literal percent only)", total)
	}
}
