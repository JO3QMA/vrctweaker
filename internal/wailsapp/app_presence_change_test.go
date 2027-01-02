package wailsapp

import (
	"context"
	"encoding/json"
	"testing"

	"vrchat-tweaker/internal/domain/identity"
	"vrchat-tweaker/internal/infrastructure/vrchatapi"
	"vrchat-tweaker/internal/usecase"
)

func TestGetPresenceChangeSection_notLoggedIn(t *testing.T) {
	a := &App{ctx: context.Background()}
	settingsRepo := &memSettingsRepo{m: map[string]string{}}
	a.settings = usecase.NewSettingsUseCase(settingsRepo)
	a.presenceChange = usecase.NewPresenceChangeUseCase(
		newAppPresenceIdentity(t, false).uc,
		settingsRepo,
	)
	got, err := a.GetPresenceChangeSection()
	if err != nil || got == nil || got.LoggedIn {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	if got.History == nil {
		t.Fatal("history must be an empty slice so JSON stays []")
	}
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const want = `{"loggedIn":false,"status":"","statusDescription":"","history":[]}`
	if string(b) != want {
		t.Fatalf("json=%s", b)
	}
}

func TestGetPresenceChangeSection_loggedIn(t *testing.T) {
	a := &App{ctx: context.Background()}
	settingsRepo := &memSettingsRepo{m: map[string]string{}}
	a.settings = usecase.NewSettingsUseCase(settingsRepo)
	idUC := newAppPresenceIdentity(t, true)
	idUC.selfRow.Status = "busy"
	idUC.selfRow.StatusDescription = "work"
	idUC.userRepo.getSelfRow = idUC.selfRow
	a.presenceChange = usecase.NewPresenceChangeUseCase(idUC.uc, settingsRepo)
	got, err := a.GetPresenceChangeSection()
	if err != nil || got == nil || !got.LoggedIn || got.Status != "busy" {
		t.Fatalf("got=%+v err=%v", got, err)
	}
}

func TestApplyPresenceChange_success(t *testing.T) {
	a := &App{ctx: context.Background()}
	settingsRepo := &memSettingsRepo{m: map[string]string{}}
	a.settings = usecase.NewSettingsUseCase(settingsRepo)
	idUC := newAppPresenceIdentity(t, true)
	a.presenceChange = usecase.NewPresenceChangeUseCase(idUC.uc, settingsRepo)
	got, err := a.ApplyPresenceChange("ask me", "hello")
	if err != nil || got == nil || got.Status != "busy" {
		t.Fatalf("got=%+v err=%v api=%q", got, err, idUC.api.lastBothStatus)
	}
	if idUC.api.setBothCalls != 1 {
		t.Fatalf("setBothCalls=%d", idUC.api.setBothCalls)
	}
}

type appPresenceIdentity struct {
	uc       *usecase.IdentityUseCase
	api      *mockAPIClientPresence
	userRepo *mockUserCacheRepoPresence
	selfRow  *identity.UserCache
}

type mockAPIClientPresence struct {
	token             string
	getCurrent        *vrchatapi.CurrentUserProfile
	publicProfile     *vrchatapi.PublicProfile
	setBothCalls      int
	lastBothStatus    vrchatapi.UserStatus
	lastBothDesc      string
	updateProfileErr  error
	updatePronounsErr error
}

func (m *mockAPIClientPresence) Login(context.Context, string, string, string) (string, error) {
	return "", nil
}
func (m *mockAPIClientPresence) SetAuthToken(token string) { m.token = token }
func (m *mockAPIClientPresence) GetAuthToken() string      { return m.token }
func (m *mockAPIClientPresence) GetCurrentUser(context.Context) (*vrchatapi.CurrentUserProfile, error) {
	return m.getCurrent, nil
}
func (m *mockAPIClientPresence) GetFriends(context.Context) ([]vrchatapi.Friend, error) {
	return nil, nil
}
func (m *mockAPIClientPresence) GetUser(context.Context, string) (*vrchatapi.Friend, error) {
	return nil, nil
}
func (m *mockAPIClientPresence) GetAvatar(context.Context, string) (*vrchatapi.Avatar, error) {
	return nil, nil
}
func (m *mockAPIClientPresence) GetWorld(context.Context, string) (*vrchatapi.World, error) {
	return nil, nil
}
func (m *mockAPIClientPresence) SetUserStatus(context.Context, string, vrchatapi.UserStatus) error {
	return nil
}
func (m *mockAPIClientPresence) SetUserStatusDescription(context.Context, string, string) error {
	return nil
}
func (m *mockAPIClientPresence) SetUserStatusAndDescription(_ context.Context, _ string, status vrchatapi.UserStatus, description string) error {
	m.setBothCalls++
	m.lastBothStatus = status
	m.lastBothDesc = description
	return nil
}
func (m *mockAPIClientPresence) GetPublicProfile(context.Context, string, bool) (*vrchatapi.PublicProfile, error) {
	return m.publicProfile, nil
}
func (m *mockAPIClientPresence) UpdateProfile(_ context.Context, userID, bio string, bioLinks []string) error {
	if m.updateProfileErr != nil {
		return m.updateProfileErr
	}
	if m.publicProfile == nil {
		m.publicProfile = &vrchatapi.PublicProfile{ID: userID}
	}
	m.publicProfile.Bio = bio
	m.publicProfile.BioLinks = append([]string(nil), bioLinks...)
	return nil
}
func (m *mockAPIClientPresence) UpdateUserPronouns(_ context.Context, userID, pronouns string) error {
	if m.updatePronounsErr != nil {
		return m.updatePronounsErr
	}
	if m.publicProfile == nil {
		m.publicProfile = &vrchatapi.PublicProfile{ID: userID}
	}
	m.publicProfile.Pronouns = pronouns
	return nil
}

type mockUserCacheRepoPresence struct {
	getSelfRow *identity.UserCache
	getSelfErr error
}

func (m *mockUserCacheRepoPresence) List(context.Context) ([]*identity.UserCache, error) {
	return nil, nil
}
func (m *mockUserCacheRepoPresence) GetByVRCUserID(context.Context, string) (*identity.UserCache, error) {
	return nil, nil
}
func (m *mockUserCacheRepoPresence) GetDisplayNamesByVRCUserIDs(context.Context, []string) (map[string]string, error) {
	return map[string]string{}, nil
}
func (m *mockUserCacheRepoPresence) ListFavorites(context.Context) ([]*identity.UserCache, error) {
	return nil, nil
}
func (m *mockUserCacheRepoPresence) Save(context.Context, *identity.UserCache) error { return nil }
func (m *mockUserCacheRepoPresence) SaveBatch(context.Context, []*identity.UserCache) error {
	return nil
}
func (m *mockUserCacheRepoPresence) Delete(context.Context, string) error     { return nil }
func (m *mockUserCacheRepoPresence) DeleteAll(context.Context) (int64, error) { return 0, nil }
func (m *mockUserCacheRepoPresence) GetSelfBySessionFingerprint(context.Context, string) (*identity.UserCache, error) {
	if m.getSelfErr != nil {
		return nil, m.getSelfErr
	}
	return m.getSelfRow, nil
}
func (m *mockUserCacheRepoPresence) UpsertSelf(_ context.Context, u *identity.UserCache) error {
	if u != nil {
		cpy := *u
		m.getSelfRow = &cpy
	}
	return nil
}
func (m *mockUserCacheRepoPresence) DeleteSelfRows(context.Context) error { return nil }
func (m *mockUserCacheRepoPresence) ListContactsNeedingProfileResolution(context.Context) ([]*identity.UserCache, error) {
	return nil, nil
}

func newAppPresenceIdentity(t *testing.T, loggedIn bool) *appPresenceIdentity {
	t.Helper()
	api := &mockAPIClientPresence{}
	userRepo := &mockUserCacheRepoPresence{}
	uc := usecase.NewIdentityUseCase(userRepo, api, vrchatapi.NewStubCredentialStore(), &memSettingsRepo{m: map[string]string{}}, nil, nil, nil)
	h := &appPresenceIdentity{uc: uc, api: api, userRepo: userRepo}
	if !loggedIn {
		return h
	}
	api.SetAuthToken("token")
	fp := identity.AuthTokenFingerprint("token")
	h.selfRow = &identity.UserCache{
		VRCUserID:          "usr_self",
		Status:             "active",
		UserKind:           identity.UserKindSelf,
		SessionFingerprint: fp,
	}
	userRepo.getSelfRow = h.selfRow
	api.getCurrent = &vrchatapi.CurrentUserProfile{
		ID:                "usr_self",
		Status:            "busy",
		StatusDescription: "focus",
	}
	return h
}
