package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"vrchat-tweaker/internal/domain/identity"
	"vrchat-tweaker/internal/infrastructure/vrchatapi"
)

// mockSettingsRepo is a minimal app settings store for tests.
type mockSettingsRepo struct {
	m      map[string]string
	setErr error
	getErr error
}

func newMockSettingsRepo() *mockSettingsRepo {
	return &mockSettingsRepo{m: make(map[string]string)}
}

func (m *mockSettingsRepo) Get(_ context.Context, key string) (string, error) {
	if m.getErr != nil {
		return "", m.getErr
	}
	return m.m[key], nil
}

func (m *mockSettingsRepo) Set(_ context.Context, key, value string) error {
	if m.setErr != nil {
		return m.setErr
	}
	m.m[key] = value
	return nil
}

func (m *mockSettingsRepo) GetAll(context.Context) (map[string]string, error) {
	out := make(map[string]string, len(m.m))
	for k, v := range m.m {
		out[k] = v
	}
	return out, nil
}

// mockUserCacheRepo implements userCacheRepo for tests.
type mockUserCacheRepo struct {
	list                             []*identity.UserCache
	getByID                          map[string]*identity.UserCache
	listFavorites                    []*identity.UserCache
	saveErr                          error
	saveBatchErr                     error
	lastSaveBatch                    []*identity.UserCache
	getSelfRow                       *identity.UserCache
	getSelfErr                       error
	getSelfFailAfter                 int
	getSelfCalls                     int
	upsertSelfErr                    error
	deleteSelfCount                  int
	deleteSelfErr                    error
	lastUpsertSelf                   *identity.UserCache
	contactsNeedingProfileResolution []*identity.UserCache
}

func (m *mockUserCacheRepo) List(_ context.Context) ([]*identity.UserCache, error) {
	return m.list, nil
}

func (m *mockUserCacheRepo) GetByVRCUserID(_ context.Context, id string) (*identity.UserCache, error) {
	if m.getByID != nil {
		return m.getByID[id], nil
	}
	return nil, nil
}

func (m *mockUserCacheRepo) GetDisplayNamesByVRCUserIDs(_ context.Context, ids []string) (map[string]string, error) {
	out := make(map[string]string)
	for _, id := range ids {
		if m.getByID != nil {
			if u := m.getByID[id]; u != nil {
				out[id] = strings.TrimSpace(u.DisplayName)
			}
			continue
		}
	}
	return out, nil
}

func (m *mockUserCacheRepo) ListFavorites(_ context.Context) ([]*identity.UserCache, error) {
	if m.listFavorites != nil {
		return m.listFavorites, nil
	}
	var out []*identity.UserCache
	for _, u := range m.list {
		if u.IsFavorite {
			out = append(out, u)
		}
	}
	return out, nil
}

func (m *mockUserCacheRepo) Save(_ context.Context, f *identity.UserCache) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	if m.getByID != nil && f != nil {
		cpy := *f
		m.getByID[f.VRCUserID] = &cpy
	}
	return nil
}

func (m *mockUserCacheRepo) SaveBatch(_ context.Context, users []*identity.UserCache) error {
	if m.saveBatchErr != nil {
		return m.saveBatchErr
	}
	m.lastSaveBatch = append([]*identity.UserCache(nil), users...)
	m.list = append([]*identity.UserCache(nil), users...)
	return nil
}

func (m *mockUserCacheRepo) Delete(_ context.Context, _ string) error {
	return nil
}

func (m *mockUserCacheRepo) DeleteAll(_ context.Context) (int64, error) {
	n := int64(len(m.list))
	m.list = nil
	m.listFavorites = nil
	if m.getByID != nil {
		m.getByID = make(map[string]*identity.UserCache)
	}
	return n, nil
}

func (m *mockUserCacheRepo) GetSelfBySessionFingerprint(_ context.Context, fp string) (*identity.UserCache, error) {
	m.getSelfCalls++
	if m.getSelfFailAfter > 0 && m.getSelfCalls >= m.getSelfFailAfter {
		return nil, errors.New("self profile read failed")
	}
	if m.getSelfErr != nil {
		return nil, m.getSelfErr
	}
	if m.getSelfRow != nil && m.getSelfRow.SessionFingerprint == fp {
		return m.getSelfRow, nil
	}
	return nil, nil
}

func (m *mockUserCacheRepo) UpsertSelf(_ context.Context, u *identity.UserCache) error {
	m.lastUpsertSelf = u
	if u != nil {
		cpy := *u
		m.getSelfRow = &cpy
	}
	return m.upsertSelfErr
}

func (m *mockUserCacheRepo) DeleteSelfRows(context.Context) error {
	m.deleteSelfCount++
	return m.deleteSelfErr
}

func (m *mockUserCacheRepo) ListContactsNeedingProfileResolution(_ context.Context) ([]*identity.UserCache, error) {
	if m.contactsNeedingProfileResolution != nil {
		return m.contactsNeedingProfileResolution, nil
	}
	return nil, nil
}

// mockAPIClient implements vrchatapi.VRChatAPIClient for tests.
type mockAPIClient struct {
	loginToken             string
	loginErr               error
	token                  string
	getCurrentUser         *vrchatapi.CurrentUserProfile
	getCurrentUserErr      error
	getCurrentUserErrAfter int
	getCurrentUserCalls    int
	getFriends             []vrchatapi.Friend
	getFriendsErr          error
	getFriendsCalls        int
	getUser                *vrchatapi.Friend
	getUserErr             error
	getUserCalls           int
	getAvatar              *vrchatapi.Avatar
	getAvatarErr           error
	getAvatarCalls         int
	getWorld               *vrchatapi.World
	getWorldErr            error
	getWorldCalls          int
	setStatusErr           error
	setStatusDescErr       error
	setStatusDescCalls     int
	lastStatusDesc         string
	setBothErr             error
	setBothCalls           int
	lastBothStatus         vrchatapi.UserStatus
	lastBothDescription    string
	getPublicProfile       *vrchatapi.PublicProfile
	getPublicProfileErr    error
	getPublicProfileCalls  int
	updateProfileCalls     int
	lastUpdateBio          string
	lastUpdateBioLinks     []string
	updateProfileErr       error
	updatePronounsCalls    int
	lastUpdatePronouns     string
	updatePronounsErr      error
}

func (m *mockAPIClient) Login(_ context.Context, _, _, _ string) (string, error) {
	return m.loginToken, m.loginErr
}

func (m *mockAPIClient) SetAuthToken(token string) {
	m.token = token
}

func (m *mockAPIClient) GetAuthToken() string {
	return m.token
}

func (m *mockAPIClient) GetCurrentUser(_ context.Context) (*vrchatapi.CurrentUserProfile, error) {
	m.getCurrentUserCalls++
	if m.getCurrentUserErr != nil {
		if m.getCurrentUserErrAfter < 0 || m.getCurrentUserCalls > m.getCurrentUserErrAfter {
			return nil, m.getCurrentUserErr
		}
	}
	return m.getCurrentUser, nil
}

func (m *mockAPIClient) GetFriends(_ context.Context) ([]vrchatapi.Friend, error) {
	m.getFriendsCalls++
	return m.getFriends, m.getFriendsErr
}

func (m *mockAPIClient) GetUser(_ context.Context, _ string) (*vrchatapi.Friend, error) {
	m.getUserCalls++
	if m.getUserErr != nil {
		return nil, m.getUserErr
	}
	return m.getUser, nil
}

func (m *mockAPIClient) GetAvatar(_ context.Context, _ string) (*vrchatapi.Avatar, error) {
	m.getAvatarCalls++
	if m.getAvatarErr != nil {
		return nil, m.getAvatarErr
	}
	return m.getAvatar, nil
}

func (m *mockAPIClient) GetWorld(_ context.Context, _ string) (*vrchatapi.World, error) {
	m.getWorldCalls++
	if m.getWorldErr != nil {
		return nil, m.getWorldErr
	}
	return m.getWorld, nil
}

func (m *mockAPIClient) SetUserStatus(_ context.Context, _ string, _ vrchatapi.UserStatus) error {
	return m.setStatusErr
}

func (m *mockAPIClient) SetUserStatusDescription(_ context.Context, _ string, description string) error {
	m.setStatusDescCalls++
	m.lastStatusDesc = description
	return m.setStatusDescErr
}

func (m *mockAPIClient) SetUserStatusAndDescription(_ context.Context, _ string, status vrchatapi.UserStatus, description string) error {
	m.setBothCalls++
	m.lastBothStatus = status
	m.lastBothDescription = description
	return m.setBothErr
}

func (m *mockAPIClient) GetPublicProfile(_ context.Context, _ string, _ bool) (*vrchatapi.PublicProfile, error) {
	m.getPublicProfileCalls++
	if m.getPublicProfileErr != nil {
		return nil, m.getPublicProfileErr
	}
	return m.getPublicProfile, nil
}

func (m *mockAPIClient) UpdateProfile(_ context.Context, _ string, bio string, bioLinks []string) error {
	m.updateProfileCalls++
	m.lastUpdateBio = bio
	m.lastUpdateBioLinks = append([]string(nil), bioLinks...)
	return m.updateProfileErr
}

func (m *mockAPIClient) UpdateUserPronouns(_ context.Context, _ string, pronouns string) error {
	m.updatePronounsCalls++
	m.lastUpdatePronouns = pronouns
	return m.updatePronounsErr
}

func TestIdentityUseCase_IsLoggedIn(t *testing.T) {
	ctx := context.Background()
	credStore := vrchatapi.NewStubCredentialStore()
	apiClient := &mockAPIClient{}
	userRepo := &mockUserCacheRepo{}
	settingsRepo := newMockSettingsRepo()
	uc := NewIdentityUseCase(userRepo, apiClient, credStore, settingsRepo, nil, nil, nil)

	// No token in apiClient -> not logged in
	ok, err := uc.IsLoggedIn(ctx)
	if err != nil {
		t.Fatalf("IsLoggedIn: %v", err)
	}
	if ok {
		t.Error("IsLoggedIn want false when apiClient has no token, got true")
	}

	// After UnlockSession (token in apiClient) -> logged in
	apiClient.SetAuthToken("token")
	ok, err = uc.IsLoggedIn(ctx)
	if err != nil {
		t.Fatalf("IsLoggedIn: %v", err)
	}
	if !ok {
		t.Error("IsLoggedIn want true when apiClient token set, got false")
	}
}

func TestIdentityUseCase_HasStoredCredential(t *testing.T) {
	ctx := context.Background()
	credStore := vrchatapi.NewStubCredentialStore()
	apiClient := &mockAPIClient{}
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, apiClient, credStore, newMockSettingsRepo(), nil, nil, nil)

	ok, err := uc.HasStoredCredential(ctx)
	if err != nil || ok {
		t.Errorf("HasStoredCredential: want false, got ok=%v err=%v", ok, err)
	}

	_ = credStore.Set(vrchatapi.CredentialService, vrchatapi.CredentialUser, "VRCTWKV1:abc")
	ok, err = uc.HasStoredCredential(ctx)
	if err != nil || !ok {
		t.Errorf("HasStoredCredential: want true after set, got ok=%v err=%v", ok, err)
	}
}

func TestIdentityUseCase_PersistAndClearWrappedCredential(t *testing.T) {
	ctx := context.Background()
	credStore := vrchatapi.NewStubCredentialStore()
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, &mockAPIClient{}, credStore, newMockSettingsRepo(), nil, nil, nil)

	// Invalid blob is rejected
	if err := uc.PersistWrappedCredential(ctx, "plaintext"); err == nil {
		t.Error("PersistWrappedCredential should reject non-magic-prefixed blob")
	}

	// Valid wrapped blob is accepted
	blob := vrchatapi.WrappedBlobMagic + "abc123=="
	if err := uc.PersistWrappedCredential(ctx, blob); err != nil {
		t.Fatalf("PersistWrappedCredential: %v", err)
	}
	got, _ := credStore.Get(vrchatapi.CredentialService, vrchatapi.CredentialUser)
	if got != blob {
		t.Errorf("credStore has %q, want %q", got, blob)
	}

	// ClearStoredCredential removes it
	if err := uc.ClearStoredCredential(ctx); err != nil {
		t.Fatalf("ClearStoredCredential: %v", err)
	}
	_, err := credStore.Get(vrchatapi.CredentialService, vrchatapi.CredentialUser)
	if err == nil {
		t.Error("credStore should be empty after ClearStoredCredential")
	}
}

func TestIdentityUseCase_Logout(t *testing.T) {
	ctx := context.Background()
	credStore := vrchatapi.NewStubCredentialStore()
	apiClient := &mockAPIClient{token: "old-token"}
	userRepo := &mockUserCacheRepo{}
	settingsRepo := newMockSettingsRepo()
	uc := NewIdentityUseCase(userRepo, apiClient, credStore, settingsRepo, nil, nil, nil)

	if err := credStore.Set(vrchatapi.CredentialService, vrchatapi.CredentialUser, "token"); err != nil {
		t.Fatalf("credStore.Set: %v", err)
	}

	if err := uc.Logout(ctx); err != nil {
		t.Fatalf("Logout: %v", err)
	}

	if userRepo.deleteSelfCount != 1 {
		t.Errorf("DeleteSelfRows want 1 call, got %d", userRepo.deleteSelfCount)
	}

	// Cred store should be empty
	_, err := credStore.Get(vrchatapi.CredentialService, vrchatapi.CredentialUser)
	if err == nil {
		t.Error("Logout: cred store should be empty after logout")
	}

	// API client token should be cleared
	if apiClient.token != "" {
		t.Errorf("Logout: apiClient token want empty, got %q", apiClient.token)
	}
}

func TestIdentityUseCase_Login(t *testing.T) {
	ctx := context.Background()
	credStore := vrchatapi.NewStubCredentialStore()
	userRepo := &mockUserCacheRepo{}
	settingsRepo := newMockSettingsRepo()

	t.Run("empty_credentials_returns_error", func(t *testing.T) {
		apiClient := &mockAPIClient{}
		uc := NewIdentityUseCase(userRepo, apiClient, credStore, settingsRepo, nil, nil, nil)
		_, err := uc.Login(ctx, "", "password", "")
		if err != vrchatapi.ErrInvalidCredentials {
			t.Errorf("Login(empty user): want ErrInvalidCredentials, got %v", err)
		}
		_, err = uc.Login(ctx, "user", "", "")
		if err != vrchatapi.ErrInvalidCredentials {
			t.Errorf("Login(empty pass): want ErrInvalidCredentials, got %v", err)
		}
	})

	t.Run("api_login_error_propagates", func(t *testing.T) {
		apiClient := &mockAPIClient{loginErr: vrchatapi.ErrInvalidCredentials}
		uc := NewIdentityUseCase(userRepo, apiClient, credStore, settingsRepo, nil, nil, nil)
		_, err := uc.Login(ctx, "user", "pass", "")
		if err != vrchatapi.ErrInvalidCredentials {
			t.Errorf("Login: want ErrInvalidCredentials, got %v", err)
		}
	})

	t.Run("success_returns_token_sets_client_does_not_persist", func(t *testing.T) {
		cs := vrchatapi.NewStubCredentialStore()
		repo := &mockUserCacheRepo{}
		apiClient := &mockAPIClient{
			loginToken:     "auth-token-123",
			getCurrentUser: &vrchatapi.CurrentUserProfile{ID: "usr_login", DisplayName: "LoginUser"},
		}
		uc := NewIdentityUseCase(repo, apiClient, cs, settingsRepo, nil, nil, nil)
		token, err := uc.Login(ctx, "user", "pass", "")
		if err != nil {
			t.Fatalf("Login: %v", err)
		}
		if token != "auth-token-123" {
			t.Errorf("Login returned token %q, want auth-token-123", token)
		}
		if apiClient.token != "auth-token-123" {
			t.Errorf("apiClient token: want auth-token-123, got %q", apiClient.token)
		}
		// Login must NOT write to credStore; that is the frontend's job via PersistWrappedCredential.
		_, credErr := cs.Get(vrchatapi.CredentialService, vrchatapi.CredentialUser)
		if credErr == nil {
			t.Error("credStore should be empty after Login (persistence is frontend's job)")
		}
		if apiClient.getCurrentUserCalls != 1 {
			t.Errorf("GetCurrentUser calls after login: want 1, got %d", apiClient.getCurrentUserCalls)
		}
		if repo.lastUpsertSelf == nil || repo.lastUpsertSelf.VRCUserID != "usr_login" {
			t.Fatalf("UpsertSelf after login: want usr_login, got %+v", repo.lastUpsertSelf)
		}
	})

	t.Run("success_current_user_fetch_failure_still_ok", func(t *testing.T) {
		cs := vrchatapi.NewStubCredentialStore()
		apiClient := &mockAPIClient{
			loginToken:        "auth-token-123",
			getCurrentUserErr: errors.New("api unavailable"),
		}
		repo := &mockUserCacheRepo{}
		uc := NewIdentityUseCase(repo, apiClient, cs, settingsRepo, nil, nil, nil)
		token, err := uc.Login(ctx, "user", "pass", "")
		if err != nil {
			t.Fatalf("Login: want nil when profile fetch fails, got %v", err)
		}
		if token == "" {
			t.Error("Login should return token even when profile fetch fails")
		}
		if apiClient.getCurrentUserCalls != 1 {
			t.Errorf("GetCurrentUser calls: want 1, got %d", apiClient.getCurrentUserCalls)
		}
	})

	t.Run("session_expired_after_login_clears_token_returns_error_preserves_cred_store", func(t *testing.T) {
		cs := vrchatapi.NewStubCredentialStore()
		if err := cs.Set(vrchatapi.CredentialService, vrchatapi.CredentialUser, "existing-blob"); err != nil {
			t.Fatalf("credStore.Set: %v", err)
		}
		apiClient := &mockAPIClient{
			loginToken:        "auth-token-123",
			getCurrentUserErr: fmt.Errorf("%w: GET /auth/user", vrchatapi.ErrSessionExpired),
		}
		repo := &mockUserCacheRepo{}
		uc := NewIdentityUseCase(repo, apiClient, cs, settingsRepo, nil, nil, nil)
		_, err := uc.Login(ctx, "user", "pass", "")
		if err == nil || !errors.Is(err, vrchatapi.ErrSessionExpired) {
			t.Fatalf("Login: want ErrSessionExpired, got %v", err)
		}
		if apiClient.token != "" {
			t.Errorf("apiClient token want empty after session expired, got %q", apiClient.token)
		}
		v, gerr := cs.Get(vrchatapi.CredentialService, vrchatapi.CredentialUser)
		if gerr != nil || v != "existing-blob" {
			t.Errorf("cred store should be unchanged: got %q, err %v", v, gerr)
		}
	})
}

func TestIdentityUseCase_GetCurrentUser(t *testing.T) {
	ctx := context.Background()
	userRepo := &mockUserCacheRepo{}
	settingsRepo := newMockSettingsRepo()

	t.Run("not_logged_in", func(t *testing.T) {
		credStore := vrchatapi.NewStubCredentialStore()
		apiClient := &mockAPIClient{}
		uc := NewIdentityUseCase(userRepo, apiClient, credStore, settingsRepo, nil, nil, nil)
		_, _, err := uc.GetCurrentUser(ctx, false)
		if err != vrchatapi.ErrNotAuthenticated {
			t.Fatalf("err = %v, want ErrNotAuthenticated", err)
		}
	})

	t.Run("success_fetches_api_and_upserts_self", func(t *testing.T) {
		prof := &vrchatapi.CurrentUserProfile{ID: "usr_x", DisplayName: "Test"}
		apiClient := &mockAPIClient{token: "tok", getCurrentUser: prof}
		repo := &mockUserCacheRepo{}
		uc := NewIdentityUseCase(repo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)
		got, refreshed, err := uc.GetCurrentUser(ctx, false)
		if err != nil {
			t.Fatalf("GetCurrentUser: %v", err)
		}
		if got != prof {
			t.Fatal("profile pointer mismatch")
		}
		if refreshed != true {
			t.Errorf("refreshed = %v, want true", refreshed)
		}
		if apiClient.getCurrentUserCalls != 1 {
			t.Errorf("GetCurrentUser API calls want 1, got %d", apiClient.getCurrentUserCalls)
		}
		if repo.lastUpsertSelf == nil || repo.lastUpsertSelf.VRCUserID != "usr_x" {
			t.Fatalf("UpsertSelf want usr_x, got %+v", repo.lastUpsertSelf)
		}
		if repo.lastUpsertSelf.UserKind != identity.UserKindSelf {
			t.Errorf("UpsertSelf kind want self, got %q", repo.lastUpsertSelf.UserKind)
		}
		wantFP := identity.AuthTokenFingerprint("tok")
		if repo.lastUpsertSelf.SessionFingerprint != wantFP {
			t.Errorf("session fingerprint mismatch")
		}
	})

	t.Run("cache_hit_skips_api", func(t *testing.T) {
		fp := identity.AuthTokenFingerprint("tok")
		repo := &mockUserCacheRepo{
			getSelfRow: &identity.UserCache{
				VRCUserID:                   "usr_cached",
				DisplayName:                 "Cached",
				Status:                      "active",
				UserKind:                    identity.UserKindSelf,
				LastUpdated:                 time.Now(),
				SessionFingerprint:          fp,
				Username:                    "cacheduser",
				StatusDescription:           "hi",
				UserState:                   "offline",
				AvatarThumbnailURL:          "http://a",
				UserIconURL:                 "http://i",
				ProfilePicOverrideThumbnail: "http://p",
			},
		}
		apiClient := &mockAPIClient{token: "tok", getCurrentUser: &vrchatapi.CurrentUserProfile{ID: "wrong"}}
		uc := NewIdentityUseCase(repo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)
		got, refreshed, err := uc.GetCurrentUser(ctx, false)
		if err != nil {
			t.Fatalf("GetCurrentUser: %v", err)
		}
		if got.ID != "usr_cached" || got.DisplayName != "Cached" {
			t.Fatalf("got %+v", got)
		}
		if refreshed != false {
			t.Errorf("refreshed = %v, want false", refreshed)
		}
		if apiClient.getCurrentUserCalls != 0 {
			t.Errorf("API should not be called, got %d calls", apiClient.getCurrentUserCalls)
		}
	})

	t.Run("upsert_error_propagates", func(t *testing.T) {
		repo := &mockUserCacheRepo{upsertSelfErr: errors.New("disk full")}
		apiClient := &mockAPIClient{token: "tok", getCurrentUser: &vrchatapi.CurrentUserProfile{ID: "u1"}}
		uc := NewIdentityUseCase(repo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)
		_, _, err := uc.GetCurrentUser(ctx, false)
		if err == nil {
			t.Fatal("want error from UpsertSelf")
		}
	})

	t.Run("forceRefresh_bypasses_cache", func(t *testing.T) {
		fp := identity.AuthTokenFingerprint("tok")
		fresh := &vrchatapi.CurrentUserProfile{ID: "usr_fresh", DisplayName: "Fresh"}
		repo := &mockUserCacheRepo{
			getSelfRow: &identity.UserCache{
				VRCUserID:          "usr_cached",
				DisplayName:        "Cached",
				UserKind:           identity.UserKindSelf,
				LastUpdated:        time.Now(),
				SessionFingerprint: fp,
			},
		}
		apiClient := &mockAPIClient{token: "tok", getCurrentUser: fresh}
		uc := NewIdentityUseCase(repo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)
		got, refreshed, err := uc.GetCurrentUser(ctx, true)
		if err != nil {
			t.Fatalf("GetCurrentUser: %v", err)
		}
		if got.ID != "usr_fresh" || got.DisplayName != "Fresh" {
			t.Fatalf("got %+v, want fresh profile from API", got)
		}
		if refreshed != true {
			t.Errorf("refreshed = %v, want true", refreshed)
		}
		if apiClient.getCurrentUserCalls != 1 {
			t.Errorf("API calls want 1, got %d", apiClient.getCurrentUserCalls)
		}
		if repo.lastUpsertSelf == nil || repo.lastUpsertSelf.VRCUserID != "usr_fresh" {
			t.Fatalf("UpsertSelf want usr_fresh, got %+v", repo.lastUpsertSelf)
		}
	})

	t.Run("cache_stale_refreshes_when_forceRefresh_false", func(t *testing.T) {
		fp := identity.AuthTokenFingerprint("tok")
		fresh := &vrchatapi.CurrentUserProfile{ID: "usr_fresh", DisplayName: "Fresh"}
		repo := &mockUserCacheRepo{
			getSelfRow: &identity.UserCache{
				VRCUserID:          "usr_cached",
				DisplayName:        "Cached",
				UserKind:           identity.UserKindSelf,
				LastUpdated:        time.Now().Add(-identity.UserCacheTTL - time.Minute),
				SessionFingerprint: fp,
			},
		}
		apiClient := &mockAPIClient{token: "tok", getCurrentUser: fresh}
		uc := NewIdentityUseCase(repo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)
		got, refreshed, err := uc.GetCurrentUser(ctx, false)
		if err != nil {
			t.Fatalf("GetCurrentUser: %v", err)
		}
		if got.ID != "usr_fresh" {
			t.Fatalf("got %+v", got)
		}
		if !refreshed {
			t.Fatal("refreshed want true for stale cache")
		}
		if apiClient.getCurrentUserCalls != 1 {
			t.Errorf("API calls want 1, got %d", apiClient.getCurrentUserCalls)
		}
	})

	t.Run("session_expired_clears_token_and_cred_store", func(t *testing.T) {
		blob := vrchatapi.WrappedBlobMagic + "blob"
		credStore := vrchatapi.NewStubCredentialStore()
		if err := credStore.Set(vrchatapi.CredentialService, vrchatapi.CredentialUser, blob); err != nil {
			t.Fatal(err)
		}
		apiClient := &mockAPIClient{
			token:             "tok",
			getCurrentUserErr: fmt.Errorf("%w: GET", vrchatapi.ErrSessionExpired),
		}
		repo := &mockUserCacheRepo{}
		uc := NewIdentityUseCase(repo, apiClient, credStore, settingsRepo, nil, nil, nil)
		_, _, err := uc.GetCurrentUser(ctx, true)
		if !errors.Is(err, vrchatapi.ErrSessionExpired) {
			t.Fatalf("want ErrSessionExpired, got %v", err)
		}
		if apiClient.token != "" {
			t.Error("token should be cleared")
		}
		_, gerr := credStore.Get(vrchatapi.CredentialService, vrchatapi.CredentialUser)
		if gerr == nil {
			t.Error("cred store should be cleared")
		}
	})
}

func TestIdentityUseCase_UnlockSession(t *testing.T) {
	ctx := context.Background()
	settingsRepo := newMockSettingsRepo()
	blob := vrchatapi.WrappedBlobMagic + "stored-blob"

	t.Run("not_authenticated_returns_wrapped_error_clears_token_preserves_cred_store", func(t *testing.T) {
		credStore := vrchatapi.NewStubCredentialStore()
		if err := credStore.Set(vrchatapi.CredentialService, vrchatapi.CredentialUser, blob); err != nil {
			t.Fatal(err)
		}
		apiClient := &mockAPIClient{
			getCurrentUserErr: vrchatapi.ErrNotAuthenticated,
		}
		repo := &mockUserCacheRepo{}
		uc := NewIdentityUseCase(repo, apiClient, credStore, settingsRepo, nil, nil, nil)
		err := uc.UnlockSession(ctx, "tok-na")
		if !errors.Is(err, vrchatapi.ErrNotAuthenticated) {
			t.Fatalf("UnlockSession: want ErrNotAuthenticated, got %v", err)
		}
		if !errors.Is(err, vrchatapi.ErrUnlockSessionNeedsRelogin) {
			t.Fatalf("UnlockSession: want ErrUnlockSessionNeedsRelogin, got %v", err)
		}
		if apiClient.token != "" {
			t.Errorf("token should be cleared, got %q", apiClient.token)
		}
		got, gerr := credStore.Get(vrchatapi.CredentialService, vrchatapi.CredentialUser)
		if gerr != nil || got != blob {
			t.Errorf("cred store: want blob preserved, got %q err=%v", got, gerr)
		}
	})

	t.Run("session_expired_returns_error_preserves_cred_store", func(t *testing.T) {
		credStore := vrchatapi.NewStubCredentialStore()
		if err := credStore.Set(vrchatapi.CredentialService, vrchatapi.CredentialUser, blob); err != nil {
			t.Fatal(err)
		}
		apiClient := &mockAPIClient{
			getCurrentUserErr: fmt.Errorf("%w: GET /auth/user", vrchatapi.ErrSessionExpired),
		}
		repo := &mockUserCacheRepo{}
		uc := NewIdentityUseCase(repo, apiClient, credStore, settingsRepo, nil, nil, nil)
		err := uc.UnlockSession(ctx, "tok-unlock")
		if !errors.Is(err, vrchatapi.ErrSessionExpired) {
			t.Fatalf("UnlockSession: want ErrSessionExpired, got %v", err)
		}
		if !errors.Is(err, vrchatapi.ErrUnlockSessionNeedsRelogin) {
			t.Fatalf("UnlockSession: want ErrUnlockSessionNeedsRelogin, got %v", err)
		}
		if apiClient.token != "" {
			t.Errorf("token should be cleared, got %q", apiClient.token)
		}
		got, gerr := credStore.Get(vrchatapi.CredentialService, vrchatapi.CredentialUser)
		if gerr != nil || got != blob {
			t.Errorf("cred store: want blob preserved, got %q err=%v", got, gerr)
		}
	})

	t.Run("other_api_error_returns_error_preserves_cred_store", func(t *testing.T) {
		credStore := vrchatapi.NewStubCredentialStore()
		if err := credStore.Set(vrchatapi.CredentialService, vrchatapi.CredentialUser, blob); err != nil {
			t.Fatal(err)
		}
		wantErr := errors.New("api unavailable")
		apiClient := &mockAPIClient{getCurrentUserErr: wantErr}
		repo := &mockUserCacheRepo{}
		uc := NewIdentityUseCase(repo, apiClient, credStore, settingsRepo, nil, nil, nil)
		err := uc.UnlockSession(ctx, "tok-unlock")
		if !errors.Is(err, wantErr) {
			t.Fatalf("UnlockSession: want %v, got %v", wantErr, err)
		}
		if apiClient.token != "tok-unlock" {
			t.Errorf("token should remain set for transient errors, got %q", apiClient.token)
		}
		got, _ := credStore.Get(vrchatapi.CredentialService, vrchatapi.CredentialUser)
		if got != blob {
			t.Errorf("cred store blob should be preserved")
		}
	})

	t.Run("success_upserts_self", func(t *testing.T) {
		credStore := vrchatapi.NewStubCredentialStore()
		prof := &vrchatapi.CurrentUserProfile{ID: "usr_unlock", DisplayName: "Unlocked"}
		apiClient := &mockAPIClient{getCurrentUser: prof}
		repo := &mockUserCacheRepo{}
		uc := NewIdentityUseCase(repo, apiClient, credStore, settingsRepo, nil, nil, nil)
		if err := uc.UnlockSession(ctx, "my-token"); err != nil {
			t.Fatalf("UnlockSession: %v", err)
		}
		if apiClient.token != "my-token" {
			t.Errorf("token want my-token, got %q", apiClient.token)
		}
		if repo.lastUpsertSelf == nil || repo.lastUpsertSelf.VRCUserID != "usr_unlock" {
			t.Fatalf("UpsertSelf want usr_unlock, got %+v", repo.lastUpsertSelf)
		}
	})
}

func TestIdentityUseCase_SetStatus(t *testing.T) {
	ctx := context.Background()
	settingsRepo := newMockSettingsRepo()
	blob := vrchatapi.WrappedBlobMagic + "blob"

	t.Run("session_expired_clears_token_and_cred_store", func(t *testing.T) {
		credStore := vrchatapi.NewStubCredentialStore()
		if err := credStore.Set(vrchatapi.CredentialService, vrchatapi.CredentialUser, blob); err != nil {
			t.Fatal(err)
		}
		token := "t-status"
		repo := &mockUserCacheRepo{
			getSelfRow: &identity.UserCache{
				VRCUserID:          "usr_status",
				SessionFingerprint: identity.AuthTokenFingerprint(token),
				LastUpdated:        time.Now(),
				UserKind:           identity.UserKindSelf,
			},
		}
		apiClient := &mockAPIClient{
			token:        token,
			setStatusErr: fmt.Errorf("%w: PUT /status", vrchatapi.ErrSessionExpired),
		}
		uc := NewIdentityUseCase(repo, apiClient, credStore, settingsRepo, nil, nil, nil)
		err := uc.SetStatus(ctx, "busy")
		if !errors.Is(err, vrchatapi.ErrSessionExpired) {
			t.Fatalf("SetStatus: want ErrSessionExpired, got %v", err)
		}
		if apiClient.token != "" {
			t.Errorf("token cleared want empty, got %q", apiClient.token)
		}
		_, gerr := credStore.Get(vrchatapi.CredentialService, vrchatapi.CredentialUser)
		if gerr == nil {
			t.Error("cred store should be empty after session expired")
		}
	})
}

func TestIdentityUseCase_SetStatus_successAndEmptyUserID(t *testing.T) {
	ctx := context.Background()
	token := "tok-st"
	repo := &mockUserCacheRepo{
		getSelfRow: &identity.UserCache{
			VRCUserID:          "usr_ok",
			SessionFingerprint: identity.AuthTokenFingerprint(token),
			LastUpdated:        time.Now(),
			UserKind:           identity.UserKindSelf,
		},
	}
	apiClient := &mockAPIClient{token: token}
	uc := NewIdentityUseCase(repo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	if err := uc.SetStatus(ctx, "busy"); err != nil {
		t.Fatalf("SetStatus: %v", err)
	}

	repo2 := &mockUserCacheRepo{
		getSelfRow: &identity.UserCache{
			VRCUserID:          "  ",
			SessionFingerprint: identity.AuthTokenFingerprint(token),
			LastUpdated:        time.Now(),
			UserKind:           identity.UserKindSelf,
		},
	}
	uc2 := NewIdentityUseCase(repo2, &mockAPIClient{token: token}, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	if err := uc2.SetStatus(ctx, "busy"); err == nil {
		t.Fatal("expected error for empty user id")
	}
}

func TestIdentityUseCase_SetStatusAndDescription_success(t *testing.T) {
	ctx := context.Background()
	token := "tok-both"
	repo := &mockUserCacheRepo{
		getSelfRow: &identity.UserCache{
			VRCUserID:          "usr_both",
			SessionFingerprint: identity.AuthTokenFingerprint(token),
			LastUpdated:        time.Now(),
			UserKind:           identity.UserKindSelf,
		},
	}
	apiClient := &mockAPIClient{token: token}
	uc := NewIdentityUseCase(repo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	if err := uc.SetStatusAndDescription(ctx, "busy", "working"); err != nil {
		t.Fatal(err)
	}
	if apiClient.setBothCalls != 1 {
		t.Fatalf("setBothCalls = %d", apiClient.setBothCalls)
	}
}

func TestIdentityUseCase_SetStatusDescription_emptyUserID(t *testing.T) {
	ctx := context.Background()
	token := "tok-desc-empty"
	repo := &mockUserCacheRepo{
		getSelfRow: &identity.UserCache{
			VRCUserID:          "",
			SessionFingerprint: identity.AuthTokenFingerprint(token),
			LastUpdated:        time.Now(),
			UserKind:           identity.UserKindSelf,
		},
	}
	uc := NewIdentityUseCase(repo, &mockAPIClient{token: token}, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	if err := uc.SetStatusDescription(ctx, "hi"); err == nil {
		t.Fatal("expected error")
	}
}

func TestIdentityUseCase_SetStatusAndDescription_validationAndEmptyUser(t *testing.T) {
	ctx := context.Background()
	token := "tok-both2"
	repo := &mockUserCacheRepo{
		getSelfRow: &identity.UserCache{
			VRCUserID:          "usr_both2",
			SessionFingerprint: identity.AuthTokenFingerprint(token),
			LastUpdated:        time.Now(),
			UserKind:           identity.UserKindSelf,
		},
	}
	uc := NewIdentityUseCase(repo, &mockAPIClient{token: token}, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	long := strings.Repeat("x", 33)
	if err := uc.SetStatusAndDescription(ctx, "busy", long); err == nil {
		t.Fatal("expected validation error")
	}
	repo2 := &mockUserCacheRepo{
		getSelfRow: &identity.UserCache{
			VRCUserID:          "",
			SessionFingerprint: identity.AuthTokenFingerprint(token),
			LastUpdated:        time.Now(),
			UserKind:           identity.UserKindSelf,
		},
	}
	uc2 := NewIdentityUseCase(repo2, &mockAPIClient{token: token}, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	if err := uc2.SetStatusAndDescription(ctx, "busy", "ok"); err == nil {
		t.Fatal("expected empty user id error")
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_saveError(t *testing.T) {
	ctx := context.Background()
	userRepo := &mockUserCacheRepo{saveErr: errors.New("save failed")}
	apiClient := &mockAPIClient{
		token:   "tok",
		getUser: &vrchatapi.Friend{ID: "u9", DisplayName: "Nine", IsFriend: true},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	_, _, _, err := uc.ResolveUserProfileForNavigation(ctx, "u9", false)
	if err == nil {
		t.Fatal("expected save error")
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_emptyID(t *testing.T) {
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, &mockAPIClient{}, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	_, _, _, err := uc.ResolveUserProfileForNavigation(context.Background(), "  ", false)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestIdentityUseCase_ListFriends_staleSyncInvalidTimestamp(t *testing.T) {
	ctx := context.Background()
	settingsRepo := newMockSettingsRepo()
	settingsRepo.m[identity.SettingVRChatFriendsSyncedAt] = "not-rfc3339"
	userRepo := &mockUserCacheRepo{list: []*identity.UserCache{}}
	apiClient := &mockAPIClient{
		token:      "tok",
		getFriends: []vrchatapi.Friend{{ID: "f1", DisplayName: "F"}},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)
	got, err := uc.ListFriends(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if apiClient.getFriendsCalls != 1 {
		t.Fatalf("RefreshFriends calls = %d", apiClient.getFriendsCalls)
	}
	if len(got) != 1 && len(userRepo.lastSaveBatch) != 1 {
		// List returns repo list after refresh updates batch
		if len(userRepo.lastSaveBatch) != 1 {
			t.Fatalf("save batch = %d", len(userRepo.lastSaveBatch))
		}
	}
}

func TestIdentityUseCase_ListFriends_friendsSyncSettingsGetError(t *testing.T) {
	ctx := context.Background()
	settingsRepo := newMockSettingsRepo()
	settingsRepo.getErr = errors.New("settings read failed")
	userRepo := &mockUserCacheRepo{list: []*identity.UserCache{{VRCUserID: "f1"}}}
	apiClient := &mockAPIClient{token: "tok"}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)
	got, err := uc.ListFriends(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("ListFriends = %d", len(got))
	}
}

func TestIdentityUseCase_SetStatusDescription(t *testing.T) {
	ctx := context.Background()
	settingsRepo := newMockSettingsRepo()
	blob := vrchatapi.WrappedBlobMagic + "blob"

	t.Run("session_expired_clears_token_and_cred_store", func(t *testing.T) {
		credStore := vrchatapi.NewStubCredentialStore()
		if err := credStore.Set(vrchatapi.CredentialService, vrchatapi.CredentialUser, blob); err != nil {
			t.Fatal(err)
		}
		token := "t-desc"
		repo := &mockUserCacheRepo{
			getSelfRow: &identity.UserCache{
				VRCUserID:          "usr_desc",
				SessionFingerprint: identity.AuthTokenFingerprint(token),
				LastUpdated:        time.Now(),
				UserKind:           identity.UserKindSelf,
			},
		}
		apiClient := &mockAPIClient{
			token:            token,
			setStatusDescErr: fmt.Errorf("%w: PUT /users/usr_desc", vrchatapi.ErrSessionExpired),
		}
		uc := NewIdentityUseCase(repo, apiClient, credStore, settingsRepo, nil, nil, nil)
		err := uc.SetStatusDescription(ctx, "hello")
		if !errors.Is(err, vrchatapi.ErrSessionExpired) {
			t.Fatalf("SetStatusDescription: want ErrSessionExpired, got %v", err)
		}
		if apiClient.token != "" {
			t.Errorf("token cleared want empty, got %q", apiClient.token)
		}
		_, gerr := credStore.Get(vrchatapi.CredentialService, vrchatapi.CredentialUser)
		if gerr == nil {
			t.Error("cred store should be empty after session expired")
		}
	})

	t.Run("success_calls_api", func(t *testing.T) {
		token := "tok"
		repo := &mockUserCacheRepo{
			getSelfRow: &identity.UserCache{
				VRCUserID:          "usr_ok",
				SessionFingerprint: identity.AuthTokenFingerprint(token),
				LastUpdated:        time.Now(),
				UserKind:           identity.UserKindSelf,
			},
		}
		apiClient := &mockAPIClient{token: token}
		uc := NewIdentityUseCase(repo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)
		if err := uc.SetStatusDescription(ctx, "作業中"); err != nil {
			t.Fatalf("SetStatusDescription: %v", err)
		}
		if apiClient.setStatusDescCalls != 1 || apiClient.lastStatusDesc != "作業中" {
			t.Fatalf("calls=%d last=%q", apiClient.setStatusDescCalls, apiClient.lastStatusDesc)
		}
	})

	t.Run("description_too_long_skips_api", func(t *testing.T) {
		token := "tok"
		repo := &mockUserCacheRepo{
			getSelfRow: &identity.UserCache{
				VRCUserID:          "usr_ok",
				SessionFingerprint: identity.AuthTokenFingerprint(token),
				LastUpdated:        time.Now(),
				UserKind:           identity.UserKindSelf,
			},
		}
		apiClient := &mockAPIClient{token: token}
		uc := NewIdentityUseCase(repo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)
		long := strings.Repeat("a", 33)
		err := uc.SetStatusDescription(ctx, long)
		if err == nil {
			t.Fatal("SetStatusDescription: want error for long description")
		}
		if apiClient.setStatusDescCalls != 0 {
			t.Fatalf("SetUserStatusDescription calls=%d want 0", apiClient.setStatusDescCalls)
		}
		if apiClient.getCurrentUserCalls != 0 {
			t.Fatalf("GetCurrentUser calls=%d want 0", apiClient.getCurrentUserCalls)
		}
	})
}

func TestIdentityUseCase_SetStatusAndDescription(t *testing.T) {
	ctx := context.Background()
	settingsRepo := newMockSettingsRepo()
	blob := vrchatapi.WrappedBlobMagic + "blob"

	t.Run("session_expired_clears_token_and_cred_store", func(t *testing.T) {
		credStore := vrchatapi.NewStubCredentialStore()
		if err := credStore.Set(vrchatapi.CredentialService, vrchatapi.CredentialUser, blob); err != nil {
			t.Fatal(err)
		}
		token := "t-both"
		repo := &mockUserCacheRepo{
			getSelfRow: &identity.UserCache{
				VRCUserID:          "usr_both",
				SessionFingerprint: identity.AuthTokenFingerprint(token),
				LastUpdated:        time.Now(),
				UserKind:           identity.UserKindSelf,
			},
		}
		apiClient := &mockAPIClient{
			token:      token,
			setBothErr: fmt.Errorf("%w: PUT /users/usr_both", vrchatapi.ErrSessionExpired),
		}
		uc := NewIdentityUseCase(repo, apiClient, credStore, settingsRepo, nil, nil, nil)
		err := uc.SetStatusAndDescription(ctx, "join me", "イベント")
		if !errors.Is(err, vrchatapi.ErrSessionExpired) {
			t.Fatalf("SetStatusAndDescription: want ErrSessionExpired, got %v", err)
		}
		if apiClient.token != "" {
			t.Errorf("token cleared want empty, got %q", apiClient.token)
		}
	})

	t.Run("success_calls_api", func(t *testing.T) {
		token := "tok2"
		repo := &mockUserCacheRepo{
			getSelfRow: &identity.UserCache{
				VRCUserID:          "usr_both_ok",
				SessionFingerprint: identity.AuthTokenFingerprint(token),
				LastUpdated:        time.Now(),
				UserKind:           identity.UserKindSelf,
			},
		}
		apiClient := &mockAPIClient{token: token}
		uc := NewIdentityUseCase(repo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)
		if err := uc.SetStatusAndDescription(ctx, "busy", "集中"); err != nil {
			t.Fatalf("SetStatusAndDescription: %v", err)
		}
		if apiClient.setBothCalls != 1 || apiClient.lastBothStatus != "busy" || apiClient.lastBothDescription != "集中" {
			t.Fatalf("both calls=%d status=%q desc=%q", apiClient.setBothCalls, apiClient.lastBothStatus, apiClient.lastBothDescription)
		}
	})

	t.Run("description_too_long_skips_api", func(t *testing.T) {
		token := "tok2"
		repo := &mockUserCacheRepo{
			getSelfRow: &identity.UserCache{
				VRCUserID:          "usr_both_ok",
				SessionFingerprint: identity.AuthTokenFingerprint(token),
				LastUpdated:        time.Now(),
				UserKind:           identity.UserKindSelf,
			},
		}
		apiClient := &mockAPIClient{token: token}
		uc := NewIdentityUseCase(repo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)
		long := strings.Repeat("b", 33)
		err := uc.SetStatusAndDescription(ctx, "busy", long)
		if err == nil {
			t.Fatal("SetStatusAndDescription: want error for long description")
		}
		if apiClient.setBothCalls != 0 {
			t.Fatalf("SetUserStatusAndDescription calls=%d want 0", apiClient.setBothCalls)
		}
		if apiClient.getCurrentUserCalls != 0 {
			t.Fatalf("GetCurrentUser calls=%d want 0", apiClient.getCurrentUserCalls)
		}
	})
}

func TestIdentityUseCase_ListFriends_refreshesWhenStale(t *testing.T) {
	ctx := context.Background()
	settingsRepo := newMockSettingsRepo()
	userRepo := &mockUserCacheRepo{}
	apiClient := &mockAPIClient{
		token:      "t",
		getFriends: []vrchatapi.Friend{{ID: "f1", DisplayName: "F1", Status: "active"}},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)

	list, err := uc.ListFriends(ctx)
	if err != nil {
		t.Fatalf("ListFriends: %v", err)
	}
	if len(list) != 1 || list[0].VRCUserID != "f1" {
		t.Fatalf("list = %+v", list)
	}
	if apiClient.getFriendsCalls != 1 {
		t.Errorf("GetFriends calls want 1, got %d", apiClient.getFriendsCalls)
	}
	if settingsRepo.m[identity.SettingVRChatFriendsSyncedAt] == "" {
		t.Error("expected friends sync timestamp to be set")
	}
}

func TestIdentityUseCase_ListFriends_skipsRefreshWhenFresh(t *testing.T) {
	ctx := context.Background()
	settingsRepo := newMockSettingsRepo()
	settingsRepo.m[identity.SettingVRChatFriendsSyncedAt] = time.Now().UTC().Format(time.RFC3339)
	userRepo := &mockUserCacheRepo{
		list: []*identity.UserCache{{VRCUserID: "x", DisplayName: "X", Status: "offline", UserKind: identity.UserKindFriend}},
	}
	apiClient := &mockAPIClient{
		token:      "t",
		getFriends: []vrchatapi.Friend{{ID: "new", DisplayName: "N", Status: "active"}},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)
	list, err := uc.ListFriends(ctx)
	if err != nil {
		t.Fatalf("ListFriends: %v", err)
	}
	if len(list) != 1 || list[0].VRCUserID != "x" {
		t.Fatalf("want cached list unchanged, got %+v", list)
	}
	if apiClient.getFriendsCalls != 0 {
		t.Errorf("GetFriends should not run when fresh, got %d calls", apiClient.getFriendsCalls)
	}
}

func TestIdentityUseCase_RefreshFriends_sets_sync_timestamp(t *testing.T) {
	ctx := context.Background()
	settingsRepo := newMockSettingsRepo()
	userRepo := &mockUserCacheRepo{}
	apiClient := &mockAPIClient{token: "t", getFriends: []vrchatapi.Friend{}}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)
	if err := uc.RefreshFriends(ctx); err != nil {
		t.Fatal(err)
	}
	if settingsRepo.m[identity.SettingVRChatFriendsSyncedAt] == "" {
		t.Error("sync timestamp not set")
	}
}

func TestIdentityUseCase_RefreshFriends_preservesSelfRow(t *testing.T) {
	ctx := context.Background()
	settingsRepo := newMockSettingsRepo()
	at := time.Date(2026, 3, 20, 10, 0, 0, 0, time.UTC)
	selfRow := &identity.UserCache{
		VRCUserID:          "usr_me",
		DisplayName:        "OriginalMe",
		Status:             "busy",
		UserKind:           identity.UserKindSelf,
		LastUpdated:        at,
		SessionFingerprint: "fp1",
		Username:           "meuser",
	}
	userRepo := &mockUserCacheRepo{
		getByID: map[string]*identity.UserCache{"usr_me": selfRow},
	}
	apiClient := &mockAPIClient{
		token: "t",
		getFriends: []vrchatapi.Friend{{
			ID:          "usr_me",
			DisplayName: "FromFriendsAPI",
			Status:      "join me",
		}},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), settingsRepo, nil, nil, nil)
	if err := uc.RefreshFriends(ctx); err != nil {
		t.Fatal(err)
	}
	if len(userRepo.lastSaveBatch) != 1 {
		t.Fatalf("SaveBatch want 1 user, got %d", len(userRepo.lastSaveBatch))
	}
	saved := userRepo.lastSaveBatch[0]
	if saved.UserKind != identity.UserKindSelf || saved.DisplayName != "OriginalMe" || saved.Status != "busy" {
		t.Fatalf("self row overwritten by friends sync: %+v", saved)
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_notLoggedIn_cacheHit(t *testing.T) {
	ctx := context.Background()
	credStore := vrchatapi.NewStubCredentialStore()
	row := &identity.UserCache{VRCUserID: "u1", DisplayName: "A", UserKind: identity.UserKindContact}
	userRepo := &mockUserCacheRepo{getByID: map[string]*identity.UserCache{"u1": row}}
	apiClient := &mockAPIClient{}
	settingsRepo := newMockSettingsRepo()
	uc := NewIdentityUseCase(userRepo, apiClient, credStore, settingsRepo, nil, nil, nil)
	u, openF, openSelf, err := uc.ResolveUserProfileForNavigation(ctx, "u1", false)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if openSelf {
		t.Error("contact should not open self profile")
	}
	if openF {
		t.Error("contact should not use friends view")
	}
	if u.DisplayName != "A" {
		t.Errorf("displayName %q", u.DisplayName)
	}
	if apiClient.getUserCalls != 0 {
		t.Error("GetUser should not run when not logged in")
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_notLoggedIn_friendOpensFriends(t *testing.T) {
	ctx := context.Background()
	credStore := vrchatapi.NewStubCredentialStore()
	row := &identity.UserCache{VRCUserID: "u1", DisplayName: "F", UserKind: identity.UserKindFriend}
	userRepo := &mockUserCacheRepo{getByID: map[string]*identity.UserCache{"u1": row}}
	uc := NewIdentityUseCase(userRepo, &mockAPIClient{}, credStore, newMockSettingsRepo(), nil, nil, nil)
	_, openF, openSelf, err := uc.ResolveUserProfileForNavigation(ctx, "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if openSelf {
		t.Error("friend should not open self profile")
	}
	if !openF {
		t.Error("want openInFriendsView for cached friend")
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_notLoggedIn_miss(t *testing.T) {
	ctx := context.Background()
	credStore := vrchatapi.NewStubCredentialStore()
	userRepo := &mockUserCacheRepo{getByID: map[string]*identity.UserCache{}}
	uc := NewIdentityUseCase(userRepo, &mockAPIClient{}, credStore, newMockSettingsRepo(), nil, nil, nil)
	_, _, _, err := uc.ResolveUserProfileForNavigation(ctx, "missing", false)
	if !errors.Is(err, ErrProfileNotInCache) {
		t.Fatalf("want ErrProfileNotInCache, got %v", err)
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_loggedIn_newContactFromAPI(t *testing.T) {
	ctx := context.Background()
	userRepo := &mockUserCacheRepo{getByID: map[string]*identity.UserCache{}}
	apiClient := &mockAPIClient{
		token: "tok",
		getUser: &vrchatapi.Friend{
			ID:          "usr_new",
			DisplayName: "FromAPI",
			IsFriend:    false,
			Status:      "active",
		},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	u, openF, openSelf, err := uc.ResolveUserProfileForNavigation(ctx, "usr_new", false)
	if err != nil {
		t.Fatal(err)
	}
	if openSelf {
		t.Error("contact should not open self profile")
	}
	if openF {
		t.Error("non-friend API should not open friends view")
	}
	if u.UserKind != identity.UserKindContact || u.DisplayName != "FromAPI" {
		t.Fatalf("row: %+v", u)
	}
	if apiClient.getUserCalls != 1 {
		t.Errorf("GetUser calls %d", apiClient.getUserCalls)
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_loggedIn_friendFromAPI(t *testing.T) {
	ctx := context.Background()
	userRepo := &mockUserCacheRepo{getByID: map[string]*identity.UserCache{}}
	apiClient := &mockAPIClient{
		token: "tok",
		getUser: &vrchatapi.Friend{
			ID:          "usr_f",
			DisplayName: "Pal",
			IsFriend:    true,
			Status:      "active",
		},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	u, openF, openSelf, err := uc.ResolveUserProfileForNavigation(ctx, "usr_f", false)
	if err != nil {
		t.Fatal(err)
	}
	if openSelf {
		t.Error("friend should not open self profile")
	}
	if !openF || u.UserKind != identity.UserKindFriend {
		t.Fatalf("openF=%v kind=%v", openF, u.UserKind)
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_loggedIn_apiErr_fallsBackToCache(t *testing.T) {
	ctx := context.Background()
	row := &identity.UserCache{VRCUserID: "u1", DisplayName: "Cached", UserKind: identity.UserKindContact}
	userRepo := &mockUserCacheRepo{getByID: map[string]*identity.UserCache{"u1": row}}
	apiClient := &mockAPIClient{token: "tok", getUserErr: errors.New("network")}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	u, openF, openSelf, err := uc.ResolveUserProfileForNavigation(ctx, "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if openSelf {
		t.Error("cached contact should not open self profile")
	}
	if openF || u.DisplayName != "Cached" {
		t.Fatalf("openF=%v u=%+v", openF, u)
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_loggedIn_freshCache_skipsGetUser(t *testing.T) {
	ctx := context.Background()
	row := &identity.UserCache{
		VRCUserID:   "u1",
		DisplayName: "Cached",
		Username:    "cached_user",
		UserKind:    identity.UserKindFriend,
		LastUpdated: time.Now().Add(-time.Hour),
	}
	userRepo := &mockUserCacheRepo{getByID: map[string]*identity.UserCache{"u1": row}}
	apiClient := &mockAPIClient{
		token: "tok",
		getUser: &vrchatapi.Friend{
			ID: "u1", DisplayName: "FromAPI", IsFriend: true, Status: "active",
		},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	u, openF, openSelf, err := uc.ResolveUserProfileForNavigation(ctx, "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if openSelf || !openF {
		t.Fatalf("openSelf=%v openF=%v", openSelf, openF)
	}
	if u.DisplayName != "Cached" {
		t.Fatalf("displayName %q", u.DisplayName)
	}
	if apiClient.getUserCalls != 0 {
		t.Fatalf("GetUser calls %d, want 0 when cache is within UserCacheTTL", apiClient.getUserCalls)
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_loggedIn_staleCache_callsGetUser(t *testing.T) {
	ctx := context.Background()
	row := &identity.UserCache{
		VRCUserID:   "u1",
		DisplayName: "Old",
		Username:    "old_user",
		UserKind:    identity.UserKindContact,
		LastUpdated: time.Now().Add(-identity.UserCacheTTL - time.Minute),
	}
	userRepo := &mockUserCacheRepo{getByID: map[string]*identity.UserCache{"u1": row}}
	apiClient := &mockAPIClient{
		token: "tok",
		getUser: &vrchatapi.Friend{
			ID: "u1", DisplayName: "Fresh", IsFriend: true, Status: "active",
		},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	u, openF, openSelf, err := uc.ResolveUserProfileForNavigation(ctx, "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if openSelf || !openF {
		t.Fatalf("openSelf=%v openF=%v", openSelf, openF)
	}
	if u.DisplayName != "Fresh" {
		t.Fatalf("displayName %q", u.DisplayName)
	}
	if apiClient.getUserCalls != 1 {
		t.Fatalf("GetUser calls %d, want 1 when cache is older than UserCacheTTL", apiClient.getUserCalls)
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_loggedIn_staleCache_apiErr_fallsBack(t *testing.T) {
	ctx := context.Background()
	row := &identity.UserCache{
		VRCUserID:   "u1",
		DisplayName: "StaleCached",
		Username:    "stale_user",
		UserKind:    identity.UserKindFriend,
		LastUpdated: time.Now().Add(-identity.UserCacheTTL - time.Minute),
	}
	userRepo := &mockUserCacheRepo{getByID: map[string]*identity.UserCache{"u1": row}}
	apiClient := &mockAPIClient{token: "tok", getUserErr: errors.New("network")}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	u, openF, openSelf, err := uc.ResolveUserProfileForNavigation(ctx, "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if openSelf || !openF || u.DisplayName != "StaleCached" {
		t.Fatalf("openSelf=%v openF=%v u=%+v", openSelf, openF, u)
	}
	if apiClient.getUserCalls != 1 {
		t.Fatalf("GetUser calls %d, want 1", apiClient.getUserCalls)
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_loggedIn_forceRefresh_bypassesFreshCache(t *testing.T) {
	ctx := context.Background()
	row := &identity.UserCache{
		VRCUserID:   "u1",
		DisplayName: "Cached",
		Username:    "cached_user",
		UserKind:    identity.UserKindContact,
		LastUpdated: time.Now(),
	}
	userRepo := &mockUserCacheRepo{getByID: map[string]*identity.UserCache{"u1": row}}
	apiClient := &mockAPIClient{
		token: "tok",
		getUser: &vrchatapi.Friend{
			ID: "u1", DisplayName: "Forced", IsFriend: false, Status: "active",
		},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	u, openF, openSelf, err := uc.ResolveUserProfileForNavigation(ctx, "u1", true)
	if err != nil {
		t.Fatal(err)
	}
	if openSelf || openF {
		t.Fatalf("openSelf=%v openF=%v", openSelf, openF)
	}
	if u.DisplayName != "Forced" {
		t.Fatalf("displayName %q", u.DisplayName)
	}
	if apiClient.getUserCalls != 1 {
		t.Fatalf("GetUser calls %d, want 1 when forceRefresh", apiClient.getUserCalls)
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_loggedIn_emptyName_notTreatedFresh(t *testing.T) {
	ctx := context.Background()
	row := &identity.UserCache{
		VRCUserID:   "u1",
		DisplayName: "  ",
		UserKind:    identity.UserKindContact,
		LastUpdated: time.Now(),
	}
	userRepo := &mockUserCacheRepo{getByID: map[string]*identity.UserCache{"u1": row}}
	apiClient := &mockAPIClient{
		token: "tok",
		getUser: &vrchatapi.Friend{
			ID: "u1", DisplayName: "Named", IsFriend: false, Status: "active",
		},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	u, _, _, err := uc.ResolveUserProfileForNavigation(ctx, "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if u.DisplayName != "Named" {
		t.Fatalf("displayName %q", u.DisplayName)
	}
	if apiClient.getUserCalls != 1 {
		t.Fatalf("GetUser calls %d, want 1 for unnamed cache row", apiClient.getUserCalls)
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_loggedIn_logContact_callsGetUser(t *testing.T) {
	ctx := context.Background()
	// MergeFromLog sets display name and LastUpdated only. That is not an API profile snapshot.
	row := &identity.UserCache{
		VRCUserID:   "u1",
		DisplayName: "FromLog",
		UserKind:    identity.UserKindContact,
		LastUpdated: time.Now().Add(-time.Hour),
	}
	userRepo := &mockUserCacheRepo{getByID: map[string]*identity.UserCache{"u1": row}}
	apiClient := &mockAPIClient{
		token: "tok",
		getUser: &vrchatapi.Friend{
			ID: "u1", DisplayName: "FromAPI", Username: "api_user", IsFriend: false, Status: "active",
			CurrentAvatar: "avtr_from_api",
		},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	u, openF, openSelf, err := uc.ResolveUserProfileForNavigation(ctx, "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if openSelf || openF {
		t.Fatalf("openSelf=%v openF=%v", openSelf, openF)
	}
	if u.DisplayName != "FromAPI" || u.Username != "api_user" {
		t.Fatalf("profile = %+v, want API snapshot", u)
	}
	if apiClient.getUserCalls != 1 {
		t.Fatalf("GetUser calls %d, want 1 for log-derived contact", apiClient.getUserCalls)
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_loggedIn_avatarOnlySnapshot_skipsGetUser(t *testing.T) {
	ctx := context.Background()
	row := &identity.UserCache{
		VRCUserID:       "u1",
		DisplayName:     "Cached",
		CurrentAvatarID: "avtr_cached",
		UserKind:        identity.UserKindContact,
		LastUpdated:     time.Now().Add(-time.Hour),
	}
	userRepo := &mockUserCacheRepo{getByID: map[string]*identity.UserCache{"u1": row}}
	apiClient := &mockAPIClient{
		token: "tok",
		getUser: &vrchatapi.Friend{
			ID: "u1", DisplayName: "FromAPI", IsFriend: false, Status: "active",
		},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	u, _, _, err := uc.ResolveUserProfileForNavigation(ctx, "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if u.DisplayName != "Cached" {
		t.Fatalf("displayName %q", u.DisplayName)
	}
	if apiClient.getUserCalls != 0 {
		t.Fatalf("GetUser calls %d, want 0 when current avatar marks an API snapshot", apiClient.getUserCalls)
	}
}

func TestUserProfileCacheFresh(t *testing.T) {
	t.Parallel()
	now := time.Now()
	freshAt := now.Add(-time.Hour)
	staleAt := now.Add(-identity.UserCacheTTL - time.Minute)
	tests := []struct {
		name string
		row  *identity.UserCache
		want bool
	}{
		{name: "nil", row: nil, want: false},
		{
			name: "zero timestamp",
			row:  &identity.UserCache{DisplayName: "A", Username: "a"},
			want: false,
		},
		{
			name: "blank display name",
			row:  &identity.UserCache{DisplayName: "  ", Username: "a", LastUpdated: freshAt},
			want: false,
		},
		{
			name: "log contact display name only",
			row:  &identity.UserCache{DisplayName: "FromLog", UserKind: identity.UserKindContact, LastUpdated: freshAt},
			want: false,
		},
		{
			name: "whitespace api fields",
			row:  &identity.UserCache{DisplayName: "A", Username: "  ", CurrentAvatarID: " ", LastUpdated: freshAt},
			want: false,
		},
		{
			name: "username within ttl",
			row:  &identity.UserCache{DisplayName: "A", Username: "a", LastUpdated: freshAt},
			want: true,
		},
		{
			name: "avatar id within ttl",
			row:  &identity.UserCache{DisplayName: "A", CurrentAvatarID: "avtr_1", LastUpdated: freshAt},
			want: true,
		},
		{
			name: "username older than ttl",
			row:  &identity.UserCache{DisplayName: "A", Username: "a", LastUpdated: staleAt},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := userProfileCacheFresh(tt.row); got != tt.want {
				t.Fatalf("userProfileCacheFresh() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIdentityUseCase_ResolveUserProfileForNavigation_loggedIn_selfOpensSelfProfile(t *testing.T) {
	ctx := context.Background()
	fp := identity.AuthTokenFingerprint("tok-self")
	selfRow := &identity.UserCache{
		VRCUserID:          "usr_self",
		DisplayName:        "Me",
		UserKind:           identity.UserKindSelf,
		SessionFingerprint: fp,
		LastUpdated:        time.Now(),
	}
	userRepo := &mockUserCacheRepo{
		getSelfRow: selfRow,
		getByID:    map[string]*identity.UserCache{"usr_self": selfRow},
	}
	apiClient := &mockAPIClient{
		token: "tok-self",
		getCurrentUser: &vrchatapi.CurrentUserProfile{
			ID:          "usr_self",
			DisplayName: "Me",
		},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	u, openF, openSelf, err := uc.ResolveUserProfileForNavigation(ctx, "usr_self", false)
	if err != nil {
		t.Fatal(err)
	}
	if !openSelf || openF {
		t.Fatalf("openSelf=%v openF=%v", openSelf, openF)
	}
	if u.VRCUserID != "usr_self" || u.UserKind != identity.UserKindSelf {
		t.Fatalf("user %+v", u)
	}
	if apiClient.getUserCalls != 0 {
		t.Error("GetUser should not run for self navigation")
	}
}

func TestIdentityUseCase_GetSelfProfile_ok(t *testing.T) {
	ctx := context.Background()
	fp := identity.AuthTokenFingerprint("tok")
	selfRow := &identity.UserCache{
		VRCUserID:          "usr_me",
		DisplayName:        "Self",
		UserKind:           identity.UserKindSelf,
		SessionFingerprint: fp,
		LastUpdated:        time.Now(),
	}
	userRepo := &mockUserCacheRepo{getSelfRow: selfRow}
	apiClient := &mockAPIClient{
		token: "tok",
		getCurrentUser: &vrchatapi.CurrentUserProfile{
			ID:          "usr_me",
			DisplayName: "Self",
		},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	got, err := uc.GetSelfProfile(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if got.VRCUserID != "usr_me" || got.UserKind != identity.UserKindSelf {
		t.Fatalf("got %+v", got)
	}
}

func TestIdentityUseCase_GetSelfProfile_emitsOnStaleRefresh(t *testing.T) {
	ctx := context.Background()
	fp := identity.AuthTokenFingerprint("tok")
	selfRow := &identity.UserCache{
		VRCUserID:          "usr_me",
		DisplayName:        "Self",
		UserKind:           identity.UserKindSelf,
		SessionFingerprint: fp,
		LastUpdated:        time.Now().Add(-identity.UserCacheTTL - time.Minute),
	}
	userRepo := &mockUserCacheRepo{getSelfRow: selfRow}
	apiClient := &mockAPIClient{
		token: "tok",
		getCurrentUser: &vrchatapi.CurrentUserProfile{
			ID:          "usr_me",
			DisplayName: "Self",
		},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	var emitted bool
	uc.SetSelfCacheChangedHook(func() { emitted = true })
	got, err := uc.GetSelfProfile(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if got.VRCUserID != "usr_me" {
		t.Fatalf("got %+v", got)
	}
	if !emitted {
		t.Fatal("expected self cache changed hook on stale refresh")
	}
}

func TestIdentityUseCase_GetSelfProfile_notAuthenticated(t *testing.T) {
	ctx := context.Background()
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, &mockAPIClient{}, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	_, err := uc.GetSelfProfile(ctx, false)
	if !errors.Is(err, vrchatapi.ErrNotAuthenticated) {
		t.Fatalf("got %v", err)
	}
}

func TestIdentityUseCase_GetCredentialBlob(t *testing.T) {
	ctx := context.Background()
	credStore := vrchatapi.NewStubCredentialStore()
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, &mockAPIClient{}, credStore, newMockSettingsRepo(), nil, nil, nil)

	got, err := uc.GetCredentialBlob(ctx)
	if err != nil || got != "" {
		t.Fatalf("empty store: got %q err=%v", got, err)
	}

	_ = credStore.Set(vrchatapi.CredentialService, vrchatapi.CredentialUser, "stored-blob")
	got, err = uc.GetCredentialBlob(ctx)
	if err != nil || got != "stored-blob" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestIdentityUseCase_ListFavorites(t *testing.T) {
	ctx := context.Background()
	fav := &identity.UserCache{VRCUserID: "f1", IsFavorite: true}
	userRepo := &mockUserCacheRepo{listFavorites: []*identity.UserCache{fav}}
	uc := NewIdentityUseCase(userRepo, &mockAPIClient{}, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	got, err := uc.ListFavorites(ctx)
	if err != nil || len(got) != 1 || got[0].VRCUserID != "f1" {
		t.Fatalf("ListFavorites = %+v err=%v", got, err)
	}
}

func TestIdentityUseCase_SetFavorite_existingAndNew(t *testing.T) {
	ctx := context.Background()
	userRepo := &mockUserCacheRepo{
		getByID: map[string]*identity.UserCache{
			"usr_f": {VRCUserID: "usr_f", UserKind: identity.UserKindFriend, IsFavorite: false},
		},
	}
	uc := NewIdentityUseCase(userRepo, &mockAPIClient{}, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)

	if err := uc.SetFavorite(ctx, "usr_f", true); err != nil {
		t.Fatal(err)
	}
	if !userRepo.getByID["usr_f"].IsFavorite {
		t.Fatal("want favorite true")
	}

	if err := uc.SetFavorite(ctx, "usr_new", true); err != nil {
		t.Fatal(err)
	}
	if userRepo.getByID["usr_new"] == nil || !userRepo.getByID["usr_new"].IsFavorite {
		t.Fatalf("new favorite = %+v", userRepo.getByID["usr_new"])
	}
}

func TestIdentityUseCase_RefreshFriends_notifiesFavoriteOnline(t *testing.T) {
	ctx := context.Background()
	var bodies []string
	notify := func(title, body string) error {
		bodies = append(bodies, body)
		return nil
	}
	userRepo := &mockUserCacheRepo{
		listFavorites: []*identity.UserCache{
			{VRCUserID: "fav1", DisplayName: "Fav", IsFavorite: true, Status: "offline"},
		},
		getByID: map[string]*identity.UserCache{
			"fav1": {VRCUserID: "fav1", IsFavorite: true, Status: "offline"},
		},
	}
	apiClient := &mockAPIClient{
		token: "tok",
		getFriends: []vrchatapi.Friend{
			{ID: "fav1", DisplayName: "Fav", Status: "active"},
		},
	}
	uc := NewIdentityUseCase(userRepo, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), notify, nil, nil)
	if err := uc.RefreshFriends(ctx); err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 1 || !strings.Contains(bodies[0], "Fav") {
		t.Fatalf("notify bodies = %v", bodies)
	}
}

func TestIdentityUseCase_Logout_returnsSelfDeleteError(t *testing.T) {
	ctx := context.Background()
	userRepo := &mockUserCacheRepo{deleteSelfErr: errors.New("self delete failed")}
	uc := NewIdentityUseCase(userRepo, &mockAPIClient{token: "t"}, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	err := uc.Logout(ctx)
	if err == nil || !strings.Contains(err.Error(), "self delete failed") {
		t.Fatalf("Logout err = %v", err)
	}
}

type memAvatarNameCache struct {
	rows    map[string]*identity.AvatarNameCache
	saveErr error
}

func (m *memAvatarNameCache) Get(_ context.Context, avatarID string) (*identity.AvatarNameCache, error) {
	if m.rows == nil {
		return nil, nil
	}
	row := m.rows[strings.TrimSpace(avatarID)]
	if row == nil {
		return nil, nil
	}
	cpy := *row
	return &cpy, nil
}

func (m *memAvatarNameCache) Upsert(_ context.Context, row *identity.AvatarNameCache) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	if m.rows == nil {
		m.rows = map[string]*identity.AvatarNameCache{}
	}
	cpy := *row
	m.rows[strings.TrimSpace(row.AvatarID)] = &cpy
	return nil
}

func TestIdentityUseCase_AvatarDisplayName_notLoggedInWithoutCache(t *testing.T) {
	ctx := context.Background()
	uc := NewIdentityUseCase(
		&mockUserCacheRepo{},
		&mockAPIClient{},
		vrchatapi.NewStubCredentialStore(),
		newMockSettingsRepo(),
		nil,
		&memAvatarNameCache{},
		nil,
	)
	name, err := uc.AvatarDisplayName(ctx, "avtr_11111111-2222-3333-4444-555555555555")
	if err != nil {
		t.Fatalf("AvatarDisplayName: %v", err)
	}
	if name != "" {
		t.Fatalf("want empty when not logged in, got %q", name)
	}
}

func TestIdentityUseCase_AvatarDisplayName_freshCacheSkipsAPI(t *testing.T) {
	ctx := context.Background()
	avatarID := "avtr_11111111-2222-3333-4444-555555555555"
	cache := &memAvatarNameCache{rows: map[string]*identity.AvatarNameCache{
		avatarID: {AvatarID: avatarID, Name: "Fox", FetchedAt: time.Now().Add(-time.Hour)},
	}}
	apiClient := &mockAPIClient{
		token:     "tok",
		getAvatar: &vrchatapi.Avatar{ID: avatarID, Name: "FromAPI"},
	}
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, cache, nil)
	name, err := uc.AvatarDisplayName(ctx, avatarID)
	if err != nil {
		t.Fatal(err)
	}
	if name != "Fox" {
		t.Fatalf("got %q want Fox", name)
	}
	if apiClient.getAvatarCalls != 0 {
		t.Fatalf("GetAvatar calls %d, want 0 within AvatarNameCacheTTL", apiClient.getAvatarCalls)
	}
}

func TestIdentityUseCase_AvatarDisplayName_staleCacheRefreshes(t *testing.T) {
	ctx := context.Background()
	avatarID := "avtr_11111111-2222-3333-4444-555555555555"
	cache := &memAvatarNameCache{rows: map[string]*identity.AvatarNameCache{
		avatarID: {
			AvatarID:  avatarID,
			Name:      "Old",
			FetchedAt: time.Now().Add(-identity.AvatarNameCacheTTL - time.Minute),
		},
	}}
	apiClient := &mockAPIClient{
		token:     "tok",
		getAvatar: &vrchatapi.Avatar{ID: avatarID, Name: "New"},
	}
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, cache, nil)
	name, err := uc.AvatarDisplayName(ctx, avatarID)
	if err != nil {
		t.Fatal(err)
	}
	if name != "New" {
		t.Fatalf("got %q want New", name)
	}
	if apiClient.getAvatarCalls != 1 {
		t.Fatalf("GetAvatar calls %d, want 1", apiClient.getAvatarCalls)
	}
	stored := cache.rows[avatarID]
	if stored == nil || stored.Name != "New" || time.Since(stored.FetchedAt) > time.Minute {
		t.Fatalf("stored %+v", stored)
	}

	name, err = uc.AvatarDisplayName(ctx, avatarID)
	if err != nil {
		t.Fatal(err)
	}
	if name != "New" || apiClient.getAvatarCalls != 1 {
		t.Fatalf("name %q calls %d after refresh", name, apiClient.getAvatarCalls)
	}
}

func TestIdentityUseCase_AvatarDisplayName_apiErrFallsBackToStale(t *testing.T) {
	ctx := context.Background()
	avatarID := "avtr_11111111-2222-3333-4444-555555555555"
	cache := &memAvatarNameCache{rows: map[string]*identity.AvatarNameCache{
		avatarID: {
			AvatarID:  avatarID,
			Name:      "Stale",
			FetchedAt: time.Now().Add(-identity.AvatarNameCacheTTL - time.Minute),
		},
	}}
	apiClient := &mockAPIClient{token: "tok", getAvatarErr: errors.New("network")}
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, cache, nil)
	name, err := uc.AvatarDisplayName(ctx, avatarID)
	if err != nil {
		t.Fatal(err)
	}
	if name != "Stale" {
		t.Fatalf("got %q want Stale", name)
	}
	if apiClient.getAvatarCalls != 1 {
		t.Fatalf("GetAvatar calls %d, want 1", apiClient.getAvatarCalls)
	}
}

func TestIdentityUseCase_AvatarDisplayName_nilCacheRepoFetchesAPI(t *testing.T) {
	ctx := context.Background()
	avatarID := "avtr_11111111-2222-3333-4444-555555555555"
	apiClient := &mockAPIClient{
		token:     "tok",
		getAvatar: &vrchatapi.Avatar{ID: avatarID, Name: "FromAPI"},
	}
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, apiClient, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	name, err := uc.AvatarDisplayName(ctx, avatarID)
	if err != nil {
		t.Fatal(err)
	}
	if name != "FromAPI" {
		t.Fatalf("got %q want FromAPI", name)
	}
	if apiClient.getAvatarCalls != 1 {
		t.Fatalf("GetAvatar calls %d, want 1", apiClient.getAvatarCalls)
	}
}
