package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"vrchat-tweaker/internal/domain/identity"
	"vrchat-tweaker/internal/infrastructure/vrchatapi"
)

// IdentityUseCase handles VRChat auth, friends, and status.
type IdentityUseCase struct {
	userCacheRepo       userCacheRepo
	apiClient           vrchatapi.VRChatAPIClient
	credStore           vrchatapi.CredentialStore
	settingsRepo        appSettingsRepo
	notify              func(title, message string) error // optional; nil skips online notifications
	onSelfCacheChanged  func()
	avatarNameCacheRepo avatarNameCacheRepo
	worldInfoRepo       worldInfoRepo
}

// NewIdentityUseCase creates a new IdentityUseCase.
// notify is optional; pass nil to skip favorite-online notifications.
// avatarNameCacheRepo and worldInfoRepo are optional; pass nil to skip those features.
// AvatarNameCacheTTL is 30 days, the same window as UserCacheTTL.
func NewIdentityUseCase(
	userCacheRepo userCacheRepo,
	apiClient vrchatapi.VRChatAPIClient,
	credStore vrchatapi.CredentialStore,
	settingsRepo appSettingsRepo,
	notify func(title, message string) error,
	avatarNameCacheRepo avatarNameCacheRepo,
	worldInfoRepo worldInfoRepo,
) *IdentityUseCase {
	return &IdentityUseCase{
		userCacheRepo:       userCacheRepo,
		apiClient:           apiClient,
		credStore:           credStore,
		settingsRepo:        settingsRepo,
		notify:              notify,
		avatarNameCacheRepo: avatarNameCacheRepo,
		worldInfoRepo:       worldInfoRepo,
	}
}

// SetSelfCacheChangedHook registers a callback when the self users_cache row may have changed.
func (uc *IdentityUseCase) SetSelfCacheChangedHook(h func()) {
	uc.onSelfCacheChanged = h
}

func (uc *IdentityUseCase) emitSelfCacheChanged() {
	if uc.onSelfCacheChanged != nil {
		uc.onSelfCacheChanged()
	}
}

// IsLoggedIn returns true when there is an active (unlocked) session token in memory.
// For checking persisted storage regardless of unlock state, use HasStoredCredential.
func (uc *IdentityUseCase) IsLoggedIn(ctx context.Context) (bool, error) {
	return uc.apiClient.GetAuthToken() != "", nil
}

// HasStoredCredential returns true when the credential store holds any value
// (a Web-Crypto wrapped blob or a legacy plaintext token). This indicates that
// a previous session can be restored if the user unlocks it via the frontend.
func (uc *IdentityUseCase) HasStoredCredential(ctx context.Context) (bool, error) {
	v, err := uc.credStore.Get(vrchatapi.CredentialService, vrchatapi.CredentialUser)
	if err != nil {
		return false, nil
	}
	return v != "", nil
}

// GetCredentialBlob returns the raw value from the credential store.
// The frontend inspects the magic prefix to decide whether to decrypt (wrapped blob)
// or forward as-is (legacy plaintext, migration path) before calling UnlockSession.
// Returns ("", nil) when nothing is stored.
func (uc *IdentityUseCase) GetCredentialBlob(ctx context.Context) (string, error) {
	v, err := uc.credStore.Get(vrchatapi.CredentialService, vrchatapi.CredentialUser)
	if err != nil {
		return "", nil
	}
	return v, nil
}

// UnlockSession stores the decrypted auth token from the frontend and loads the
// user profile into cache. Called after the frontend successfully decrypts the
// credential blob from the store on startup or after IDB key migration.
// On VRChat auth failure (ErrSessionExpired, ErrNotAuthenticated), the in-memory
// token is cleared and the error wraps ErrUnlockSessionNeedsRelogin for the frontend.
// Transient failures (e.g. network) leave the token set so the session can recover.
func (uc *IdentityUseCase) UnlockSession(ctx context.Context, token string) error {
	if token == "" {
		return errors.New("empty token")
	}
	uc.apiClient.SetAuthToken(token)
	fp := identity.AuthTokenFingerprint(token)
	if _, err := uc.fetchAndUpsertCurrentUser(ctx, fp); err != nil {
		log.Printf("identity: UnlockSession: profile fetch: %v", err)
		if errors.Is(err, vrchatapi.ErrSessionExpired) || errors.Is(err, vrchatapi.ErrNotAuthenticated) {
			uc.apiClient.SetAuthToken("")
			return fmt.Errorf("%w: %w", vrchatapi.ErrUnlockSessionNeedsRelogin, err)
		}
		return err
	}
	if err := uc.backfillUnresolvedFriendPresence(ctx); err != nil {
		log.Printf("identity: UnlockSession: backfill: %v", err)
	}
	return nil
}

// PersistWrappedCredential writes an AES-GCM wrapped blob produced by the frontend
// to the credential store. The blob must carry the WrappedBlobMagic prefix.
func (uc *IdentityUseCase) PersistWrappedCredential(ctx context.Context, blob string) error {
	if !vrchatapi.IsWrappedBlob(blob) {
		return errors.New("invalid blob: missing magic prefix")
	}
	return uc.credStore.Set(vrchatapi.CredentialService, vrchatapi.CredentialUser, blob)
}

// ClearStoredCredential removes the credential blob from the store.
// The frontend calls this when IDB key loss makes the blob unrecoverable, or to
// force a clean logout that also removes stored data.
func (uc *IdentityUseCase) ClearStoredCredential(ctx context.Context) error {
	return uc.credStore.Delete(vrchatapi.CredentialService, vrchatapi.CredentialUser)
}

// handleSessionError detects ErrSessionExpired and auto-clears the Go-side session.
// When the VRChat API invalidates the session, Go clears both the in-memory token
// and the stored blob so the frontend can detect the unauthenticated state.
func (uc *IdentityUseCase) handleSessionError(err error) error {
	if errors.Is(err, vrchatapi.ErrSessionExpired) {
		uc.apiClient.SetAuthToken("")
		_ = uc.credStore.Delete(vrchatapi.CredentialService, vrchatapi.CredentialUser)
	}
	return err
}

// fetchAndUpsertCurrentUser loads the current user from the VRChat API and updates the self row in cache.
// It does not call handleSessionError; callers decide whether to clear the credential store on failure.
func (uc *IdentityUseCase) fetchAndUpsertCurrentUser(ctx context.Context, sessionFingerprint string) (*vrchatapi.CurrentUserProfile, error) {
	u, err := uc.apiClient.GetCurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	cache := currentUserProfileToSelfCache(u, sessionFingerprint, time.Now())
	if id := strings.TrimSpace(u.ID); id != "" {
		if mergeErr := uc.mergeSelfProfileFromPublicAPI(ctx, id, cache); mergeErr != nil {
			if errors.Is(mergeErr, vrchatapi.ErrSessionExpired) || errors.Is(mergeErr, vrchatapi.ErrNotAuthenticated) {
				return nil, uc.handleSessionError(mergeErr)
			}
			log.Printf("identity: merge self public profile: %v", mergeErr)
			if existing, gerr := uc.userCacheRepo.GetSelfBySessionFingerprint(ctx, sessionFingerprint); gerr == nil && existing != nil {
				cache.Bio = existing.Bio
				cache.BioLinksJSON = existing.BioLinksJSON
				cache.Pronouns = existing.Pronouns
			}
		}
	}
	if err := uc.userCacheRepo.UpsertSelf(ctx, cache); err != nil {
		return nil, fmt.Errorf("cache current user: %w", err)
	}
	return u, nil
}

func (uc *IdentityUseCase) mergeSelfProfileFromPublicAPI(ctx context.Context, userID string, cache *identity.UserCache) error {
	prof, err := uc.apiClient.GetPublicProfile(ctx, userID, true)
	if err != nil {
		return err
	}
	if prof == nil {
		return nil
	}
	identity.MergePublicProfileIntoSelfCache(cache, identity.PublicProfileSnapshot{
		Bio:               prof.Bio,
		BioLinksJSON:      identity.BioLinksJSONFromSlice(prof.BioLinks),
		Pronouns:          prof.Pronouns,
		Status:            prof.Status,
		StatusDescription: prof.StatusDescription,
	})
	return nil
}

func (uc *IdentityUseCase) friendsSyncStale(ctx context.Context) (bool, error) {
	if uc.settingsRepo == nil {
		return true, nil
	}
	v, err := uc.settingsRepo.Get(ctx, identity.SettingVRChatFriendsSyncedAt)
	if err != nil {
		return true, err
	}
	if v == "" {
		return true, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return true, nil
	}
	return time.Since(t) > identity.UserCacheTTL, nil
}

func userCacheToCurrentProfile(u *identity.UserCache) *vrchatapi.CurrentUserProfile {
	return &vrchatapi.CurrentUserProfile{
		ID:                             u.VRCUserID,
		DisplayName:                    u.DisplayName,
		Username:                       u.Username,
		Status:                         u.Status,
		StatusDescription:              u.StatusDescription,
		State:                          u.UserState,
		CurrentAvatarThumbnailImageURL: u.AvatarThumbnailURL,
		UserIcon:                       u.UserIconURL,
		ProfilePicOverrideThumbnail:    u.ProfilePicOverrideThumbnail,
	}
}

func currentUserProfileToSelfCache(p *vrchatapi.CurrentUserProfile, fingerprint string, at time.Time) *identity.UserCache {
	return &identity.UserCache{
		VRCUserID:                   p.ID,
		DisplayName:                 p.DisplayName,
		Status:                      p.Status,
		UserKind:                    identity.UserKindSelf,
		LastUpdated:                 at,
		SessionFingerprint:          fingerprint,
		Username:                    p.Username,
		StatusDescription:           p.StatusDescription,
		UserState:                   p.State,
		AvatarThumbnailURL:          p.CurrentAvatarThumbnailImageURL,
		UserIconURL:                 p.UserIcon,
		ProfilePicOverrideThumbnail: p.ProfilePicOverrideThumbnail,
	}
}

// GetCurrentUser returns the logged-in VRChat user profile (cached up to UserCacheTTL).
// When forceRefresh is true, the API is always called and the cache is updated.
// The second return value is true when the self cache row was refreshed from the API.
// Requires UnlockSession to have been called first; returns ErrNotAuthenticated otherwise.
func (uc *IdentityUseCase) GetCurrentUser(ctx context.Context, forceRefresh bool) (*vrchatapi.CurrentUserProfile, bool, error) {
	token := uc.apiClient.GetAuthToken()
	if token == "" {
		return nil, false, vrchatapi.ErrNotAuthenticated
	}
	fp := identity.AuthTokenFingerprint(token)
	if !forceRefresh && fp != "" {
		row, gerr := uc.userCacheRepo.GetSelfBySessionFingerprint(ctx, fp)
		if gerr != nil {
			return nil, false, gerr
		}
		if row != nil && time.Since(row.LastUpdated) < identity.UserCacheTTL {
			return userCacheToCurrentProfile(row), false, nil
		}
	}
	u, err := uc.fetchAndUpsertCurrentUser(ctx, fp)
	if err != nil {
		return nil, false, uc.handleSessionError(err)
	}
	return u, true, nil
}

// Login authenticates with VRChat and returns the plaintext auth token for the frontend
// to wrap with Web Crypto before persisting. The token is stored in memory for immediate
// use, but NOT written to the credential store – call PersistWrappedCredential after the
// frontend encrypts the token.
func (uc *IdentityUseCase) Login(ctx context.Context, username, password, twoFactorCode string) (string, error) {
	if username == "" || password == "" {
		return "", vrchatapi.ErrInvalidCredentials
	}
	authToken, err := uc.apiClient.Login(ctx, username, password, twoFactorCode)
	if err != nil {
		return "", err
	}
	uc.apiClient.SetAuthToken(authToken)
	fp := identity.AuthTokenFingerprint(authToken)
	if _, err := uc.fetchAndUpsertCurrentUser(ctx, fp); err != nil {
		log.Printf("identity: current user after login: %v", err)
		if errors.Is(err, vrchatapi.ErrSessionExpired) {
			uc.apiClient.SetAuthToken("")
			return "", err
		}
	}
	return authToken, nil
}

// Logout clears the in-memory session and removes all stored credentials and cached self rows.
func (uc *IdentityUseCase) Logout(ctx context.Context) error {
	uc.apiClient.SetAuthToken("")
	var selfErr error
	if err := uc.userCacheRepo.DeleteSelfRows(ctx); err != nil {
		selfErr = fmt.Errorf("clear self profile cache: %w", err)
	}
	if uc.settingsRepo != nil {
		_ = uc.settingsRepo.Set(ctx, identity.SettingVRChatFriendsSyncedAt, "")
	}
	if err := uc.credStore.Delete(vrchatapi.CredentialService, vrchatapi.CredentialUser); err != nil {
		return err
	}
	return selfErr
}

// ListFriends returns cached friends, refreshing from the API when the friends sync is stale and the user is logged in.
func (uc *IdentityUseCase) ListFriends(ctx context.Context) ([]*identity.UserCache, error) {
	loggedIn, _ := uc.IsLoggedIn(ctx)
	if loggedIn && uc.settingsRepo != nil {
		stale, err := uc.friendsSyncStale(ctx)
		if err == nil && stale {
			if rerr := uc.RefreshFriends(ctx); rerr != nil {
				log.Printf("identity: ListFriends: background RefreshFriends failed: %v", rerr)
			}
		}
	}
	return uc.userCacheRepo.List(ctx)
}

// ListFavorites returns cached favorite friends.
func (uc *IdentityUseCase) ListFavorites(ctx context.Context) ([]*identity.UserCache, error) {
	return uc.userCacheRepo.ListFavorites(ctx)
}

// SetFavorite updates a friend's favorite flag.
func (uc *IdentityUseCase) SetFavorite(ctx context.Context, vrcUserID string, favorite bool) error {
	f, err := uc.userCacheRepo.GetByVRCUserID(ctx, vrcUserID)
	if err != nil {
		return err
	}
	if f == nil {
		f = &identity.UserCache{
			VRCUserID:   vrcUserID,
			DisplayName: vrcUserID,
			UserKind:    identity.UserKindFriend,
			LastUpdated: time.Now(),
		}
	}
	f.IsFavorite = favorite
	f.LastUpdated = time.Now()
	return uc.userCacheRepo.Save(ctx, f)
}

// RefreshFriends fetches from API, updates cache, and notifies when favorites come online.
// Returns ErrNotAuthenticated when called before UnlockSession has been called.
func (uc *IdentityUseCase) RefreshFriends(ctx context.Context) error {
	loggedIn, _ := uc.IsLoggedIn(ctx)
	if !loggedIn {
		return vrchatapi.ErrNotAuthenticated
	}

	// Capture state before refresh for offline→online diff detection
	beforeFavorites, _ := uc.userCacheRepo.ListFavorites(ctx)
	beforeMap := make(map[string]string)
	for _, f := range beforeFavorites {
		beforeMap[f.VRCUserID] = f.Status
	}

	friends, err := uc.apiClient.GetFriends(ctx)
	if err != nil {
		return uc.handleSessionError(err)
	}
	now := time.Now()
	cached := make([]*identity.UserCache, len(friends))
	for i, f := range friends {
		existing, err := uc.userCacheRepo.GetByVRCUserID(ctx, f.ID)
		if err != nil {
			return err
		}
		if existing == nil {
			existing = &identity.UserCache{VRCUserID: f.ID}
		}
		isFav := existing.IsFavorite
		apiSnap := userCacheFromFriend(f, isFav, now)
		existing.MergeFromAPIFriend(apiSnap)
		cached[i] = existing
	}
	if err := uc.userCacheRepo.SaveBatch(ctx, cached); err != nil {
		return err
	}

	if uc.settingsRepo != nil {
		if err := uc.settingsRepo.Set(ctx, identity.SettingVRChatFriendsSyncedAt, time.Now().UTC().Format(time.RFC3339)); err != nil {
			return err
		}
	}

	// Detect favorite offline→online transitions and notify
	afterMap := make(map[string]*identity.UserCache)
	for _, f := range cached {
		if f.IsFavorite {
			afterMap[f.VRCUserID] = f
		}
	}
	online := identity.DetectFavoriteOnlineTransitions(beforeMap, afterMap)
	if uc.notify != nil {
		for _, fc := range online {
			_ = uc.notify("VRChat Tweaker", fc.DisplayName+" がオンラインになりました")
		}
	}

	return nil
}

// maxVRChatStatusDescriptionRunes is the in-game limit for custom status text (VRChat UI / community documentation).
const maxVRChatStatusDescriptionRunes = 32

func validateVRChatStatusDescription(description string) error {
	if utf8.RuneCountInString(description) <= maxVRChatStatusDescriptionRunes {
		return nil
	}
	return fmt.Errorf("status description must be at most %d characters", maxVRChatStatusDescriptionRunes)
}

// SetStatus changes the current user's status via API.
func (uc *IdentityUseCase) SetStatus(ctx context.Context, status string) error {
	u, _, err := uc.GetCurrentUser(ctx, false)
	if err != nil {
		return err
	}
	id := strings.TrimSpace(u.ID)
	if id == "" {
		return fmt.Errorf("current user id unavailable")
	}
	return uc.handleSessionError(uc.apiClient.SetUserStatus(ctx, id, vrchatapi.UserStatus(status)))
}

// SetStatusDescription updates the current user's status description (VRChat statusDescription).
func (uc *IdentityUseCase) SetStatusDescription(ctx context.Context, description string) error {
	if err := validateVRChatStatusDescription(description); err != nil {
		return err
	}
	u, _, err := uc.GetCurrentUser(ctx, false)
	if err != nil {
		return err
	}
	id := strings.TrimSpace(u.ID)
	if id == "" {
		return fmt.Errorf("current user id unavailable")
	}
	return uc.handleSessionError(uc.apiClient.SetUserStatusDescription(ctx, id, description))
}

// SetStatusAndDescription updates status and description in a single API request.
func (uc *IdentityUseCase) SetStatusAndDescription(ctx context.Context, status, description string) error {
	if err := validateVRChatStatusDescription(description); err != nil {
		return err
	}
	u, _, err := uc.GetCurrentUser(ctx, false)
	if err != nil {
		return err
	}
	id := strings.TrimSpace(u.ID)
	if id == "" {
		return fmt.Errorf("current user id unavailable")
	}
	return uc.handleSessionError(uc.apiClient.SetUserStatusAndDescription(ctx, id, vrchatapi.UserStatus(status), description))
}

// ErrProfileNotInCache is returned when the user is not in users_cache and the client is not logged in.
var ErrProfileNotInCache = errors.New("user not in cache; log in to load profile from VRChat")

// ResolveUserProfileForNavigation loads or refreshes a user row via cache and GET /users/{id} when logged in.
// When forceRefresh is false and the cached row is an API profile snapshot whose LastUpdated is within UserCacheTTL,
// GET /users/{id} is skipped. Log-derived contacts (display name and LastUpdated only) stay fetch targets.
// forceRefresh always calls the API. Pipeline backfill (pipelineTryResolveUserProfile) does not use this TTL
// and still calls GetUser.
// The second return value is true when the row should be shown in the friends list view (user_kind friend).
// The third is true when the row is the logged-in user (Self profile /me).
func (uc *IdentityUseCase) ResolveUserProfileForNavigation(ctx context.Context, vrcUserID string, forceRefresh bool) (*identity.UserCache, bool, bool, error) {
	id := strings.TrimSpace(vrcUserID)
	if id == "" {
		return nil, false, false, fmt.Errorf("empty vrc user id")
	}
	loggedIn, err := uc.IsLoggedIn(ctx)
	if err != nil {
		return nil, false, false, err
	}
	if loggedIn {
		isSelf, selfErr := uc.isLoggedInSelfID(ctx, id)
		if selfErr != nil {
			return nil, false, false, selfErr
		}
		if isSelf {
			row, profileErr := uc.GetSelfProfile(ctx, forceRefresh)
			if profileErr != nil {
				return nil, false, false, profileErr
			}
			return row, false, true, nil
		}
	}
	row, err := uc.userCacheRepo.GetByVRCUserID(ctx, id)
	if err != nil {
		return nil, false, false, err
	}
	if !loggedIn {
		if row == nil {
			return nil, false, false, ErrProfileNotInCache
		}
		return row, row.UserKind == identity.UserKindFriend, false, nil
	}
	if !forceRefresh && userProfileCacheFresh(row) {
		return row, row.UserKind == identity.UserKindFriend, false, nil
	}
	// Token is already in memory via UnlockSession – no credStore read needed.
	f, err := uc.apiClient.GetUser(ctx, id)
	if err != nil {
		err = uc.handleSessionError(err)
		if row == nil {
			return nil, false, false, err
		}
		return row, row.UserKind == identity.UserKindFriend, false, nil
	}
	now := time.Now()
	if row == nil {
		row = &identity.UserCache{VRCUserID: id}
	}
	snap := userCacheFromFriend(*f, row.IsFavorite, now)
	row.MergeFromGetUserAPI(f.IsFriend, snap, now)
	if err := uc.userCacheRepo.Save(ctx, row); err != nil {
		return nil, false, false, err
	}
	return row, row.UserKind == identity.UserKindFriend, false, nil
}

// userProfileCacheFresh reports whether a users_cache row can skip GET /users/{id}.
// MergeFromLog stores a display name and LastUpdated without bio, avatar, or username.
// Those contact rows stay unresolved until an API snapshot is present: non-empty Username
// or CurrentAvatarID. A blank display name is not a usable snapshot (pipeline stubs).
func userProfileCacheFresh(row *identity.UserCache) bool {
	if row == nil || row.LastUpdated.IsZero() {
		return false
	}
	if strings.TrimSpace(row.DisplayName) == "" {
		return false
	}
	if !profileSnapshotFromAPI(row) {
		return false
	}
	return time.Since(row.LastUpdated) < identity.UserCacheTTL
}

// profileSnapshotFromAPI reports whether the row carries fields written by GetUser or the friends list.
// Log merge never sets Username or CurrentAvatarID.
func profileSnapshotFromAPI(row *identity.UserCache) bool {
	if row == nil {
		return false
	}
	return strings.TrimSpace(row.Username) != "" || strings.TrimSpace(row.CurrentAvatarID) != ""
}

func (uc *IdentityUseCase) isLoggedInSelfID(ctx context.Context, vrcUserID string) (bool, error) {
	token := uc.apiClient.GetAuthToken()
	if token == "" {
		return false, nil
	}
	fp := identity.AuthTokenFingerprint(token)
	if fp == "" {
		return false, nil
	}
	row, err := uc.userCacheRepo.GetSelfBySessionFingerprint(ctx, fp)
	if err != nil {
		return false, err
	}
	if row == nil {
		return false, nil
	}
	return row.VRCUserID == vrcUserID, nil
}

// GetSelfProfile returns the cached self row for the active session, refreshing from the API when forceRefresh is true or the cache is stale.
func (uc *IdentityUseCase) GetSelfProfile(ctx context.Context, forceRefresh bool) (*identity.UserCache, error) {
	_, refreshed, err := uc.GetCurrentUser(ctx, forceRefresh)
	if err != nil {
		return nil, err
	}
	if refreshed {
		uc.emitSelfCacheChanged()
	}
	token := uc.apiClient.GetAuthToken()
	fp := identity.AuthTokenFingerprint(token)
	row, err := uc.userCacheRepo.GetSelfBySessionFingerprint(ctx, fp)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errors.New("self profile not in cache")
	}
	return row, nil
}

func jsonStringSlice(s []string) string {
	if len(s) == 0 {
		return ""
	}
	b, err := json.Marshal(s)
	if err != nil {
		return ""
	}
	return string(b)
}

// CachedUserByVRCUserID returns users_cache without refreshing from the API.
func (uc *IdentityUseCase) CachedUserByVRCUserID(ctx context.Context, vrcUserID string) (*identity.UserCache, error) {
	return uc.userCacheRepo.GetByVRCUserID(ctx, strings.TrimSpace(vrcUserID))
}

// CachedDisplayNamesByVRCUserIDs returns display names without refreshing from the API.
func (uc *IdentityUseCase) CachedDisplayNamesByVRCUserIDs(ctx context.Context, vrcUserIDs []string) (map[string]string, error) {
	if uc.userCacheRepo == nil {
		return map[string]string{}, nil
	}
	return uc.userCacheRepo.GetDisplayNamesByVRCUserIDs(ctx, vrcUserIDs)
}

// AvatarDisplayName resolves the VRChat avatar name for an id when logged in.
// A row in avatar_cache whose fetched_at is within AvatarNameCacheTTL (30 days, same as UserCacheTTL)
// is returned without GET /avatars/{id}. API calls use a 5s timeout. A failed refresh falls back to
// any stored name, including a stale one, so a restart still shows the last known name offline.
func (uc *IdentityUseCase) AvatarDisplayName(ctx context.Context, avatarID string) (string, error) {
	avatarID = strings.TrimSpace(avatarID)
	if avatarID == "" {
		return "", nil
	}
	if strings.ContainsAny(avatarID, "\n\r") {
		return "", fmt.Errorf("invalid avatar id")
	}
	var cached *identity.AvatarNameCache
	if uc.avatarNameCacheRepo != nil {
		row, err := uc.avatarNameCacheRepo.Get(ctx, avatarID)
		if err != nil {
			return "", err
		}
		cached = row
		if avatarNameCacheFresh(row) {
			return row.Name, nil
		}
	}
	loggedIn, err := uc.IsLoggedIn(ctx)
	if err != nil {
		return "", err
	}
	if !loggedIn {
		if cached != nil {
			return cached.Name, nil
		}
		return "", nil
	}
	apiCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	av, err := uc.apiClient.GetAvatar(apiCtx, avatarID)
	if err != nil {
		err = uc.handleSessionError(err)
		if cached != nil && strings.TrimSpace(cached.Name) != "" {
			return cached.Name, nil
		}
		return "", err
	}
	if av == nil {
		if cached != nil {
			return cached.Name, nil
		}
		return "", nil
	}
	name := strings.TrimSpace(av.Name)
	if name == "" {
		if cached != nil {
			return cached.Name, nil
		}
		return "", nil
	}
	if uc.avatarNameCacheRepo != nil {
		if err := uc.avatarNameCacheRepo.Upsert(ctx, &identity.AvatarNameCache{
			AvatarID:  avatarID,
			Name:      name,
			FetchedAt: time.Now().UTC(),
		}); err != nil {
			return "", err
		}
	}
	return name, nil
}

func avatarNameCacheFresh(row *identity.AvatarNameCache) bool {
	if row == nil || row.FetchedAt.IsZero() || strings.TrimSpace(row.Name) == "" {
		return false
	}
	return time.Since(row.FetchedAt) < identity.AvatarNameCacheTTL
}

func userCacheFromFriend(f vrchatapi.Friend, isFavorite bool, now time.Time) *identity.UserCache {
	return &identity.UserCache{
		VRCUserID:                   f.ID,
		DisplayName:                 f.DisplayName,
		Status:                      f.Status,
		IsFavorite:                  isFavorite,
		LastUpdated:                 now,
		UserKind:                    identity.UserKindFriend,
		Username:                    f.Username,
		StatusDescription:           f.StatusDescription,
		UserState:                   f.UserState,
		AvatarThumbnailURL:          f.CurrentAvatarThumbnailImageURL,
		UserIconURL:                 f.UserIcon,
		ProfilePicOverrideThumbnail: f.ProfilePicOverrideThumbnail,
		Bio:                         f.Bio,
		BioLinksJSON:                jsonStringSlice(f.BioLinks),
		Pronouns:                    f.Pronouns,
		CurrentAvatarID:             strings.TrimSpace(f.CurrentAvatar),
		CurrentAvatarImageURL:       f.CurrentAvatarImageURL,
		CurrentAvatarTagsJSON:       jsonStringSlice(f.CurrentAvatarTags),
		DeveloperType:               f.DeveloperType,
		FriendKey:                   f.FriendKey,
		ImageURL:                    f.ImageURL,
		LastPlatform:                f.LastPlatform,
		Location:                    f.Location,
		LastLogin:                   f.LastLogin,
		LastActivity:                f.LastActivity,
		LastMobile:                  f.LastMobile,
		Platform:                    f.Platform,
		ProfilePicOverride:          f.ProfilePicOverride,
		TagsJSON:                    jsonStringSlice(f.Tags),
	}
}
