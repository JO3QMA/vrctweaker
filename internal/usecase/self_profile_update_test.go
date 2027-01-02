package usecase

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"vrchat-tweaker/internal/domain/identity"
	"vrchat-tweaker/internal/infrastructure/vrchatapi"
)

func TestNormalizeSelfProfileBioLinks_lowercaseScheme(t *testing.T) {
	t.Parallel()
	got, err := normalizeSelfProfileBioLinks([]string{"HTTP://Example.COM/x"})
	if err != nil {
		t.Fatalf("normalizeSelfProfileBioLinks: %v", err)
	}
	if len(got) != 1 || got[0] != "http://example.com/x" {
		t.Fatalf("links = %v", got)
	}
}

func TestNormalizeSelfProfileBioLinks_deduplicates(t *testing.T) {
	t.Parallel()
	got, err := normalizeSelfProfileBioLinks([]string{
		"https://example.com",
		"https://example.com",
		"https://other.example",
	})
	if err != nil {
		t.Fatalf("normalizeSelfProfileBioLinks: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("links = %v, want 2 unique", got)
	}
}

func TestValidateSelfProfileUpdate_limits(t *testing.T) {
	t.Parallel()
	longBio := string(make([]rune, maxVRChatBioRunes+1))
	if _, err := validateSelfProfileUpdate(SelfProfileUpdate{Bio: longBio}); err == nil {
		t.Fatal("want error for long bio")
	}
	longPronouns := string(make([]rune, maxVRChatPronounsRunes+1))
	if _, err := validateSelfProfileUpdate(SelfProfileUpdate{Pronouns: longPronouns}); err == nil {
		t.Fatal("want error for long pronouns")
	}
	tooMany := make([]string, maxVRChatBioLinks+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("https://example.com/%d", i)
	}
	if _, err := validateSelfProfileUpdate(SelfProfileUpdate{BioLinks: tooMany}); err == nil {
		t.Fatal("want error for too many bio links")
	}
}

func TestIdentityUseCase_UpdateSelfEditableProfile_callsAPIsAndRefreshesCache(t *testing.T) {
	ctx := context.Background()
	const userID = "usr_self_edit"
	api := &mockAPIClient{
		token: "tok",
		getCurrentUser: &vrchatapi.CurrentUserProfile{
			ID:          userID,
			DisplayName: "Self",
		},
		getPublicProfile: &vrchatapi.PublicProfile{
			ID:       userID,
			Bio:      "after",
			Pronouns: "they/them",
		},
	}
	fp := identity.AuthTokenFingerprint("tok")
	repo := &mockUserCacheRepo{
		getSelfRow: &identity.UserCache{
			VRCUserID:          userID,
			UserKind:           identity.UserKindSelf,
			SessionFingerprint: fp,
			LastUpdated:        time.Now().UTC(),
		},
	}
	uc := NewIdentityUseCase(repo, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)

	got, err := uc.UpdateSelfEditableProfile(ctx, SelfProfileUpdate{
		Bio:      "new bio",
		BioLinks: []string{"https://example.com"},
		Pronouns: "she/her",
	})
	if err != nil {
		t.Fatalf("UpdateSelfEditableProfile: %v", err)
	}
	if api.updateProfileCalls != 1 || api.lastUpdateBio != "new bio" {
		t.Fatalf("UpdateProfile: calls=%d bio=%q", api.updateProfileCalls, api.lastUpdateBio)
	}
	if api.updatePronounsCalls != 1 || api.lastUpdatePronouns != "she/her" {
		t.Fatalf("UpdateUserPronouns: calls=%d pronouns=%q", api.updatePronounsCalls, api.lastUpdatePronouns)
	}
	if got == nil || got.Bio != "after" {
		t.Fatalf("refreshed cache bio = %q, want after", got.Bio)
	}
}

func TestIdentityUseCase_fetchAndUpsertCurrentUser_preservesBioWhenMergeFails(t *testing.T) {
	ctx := context.Background()
	const userID = "usr_merge_preserve"
	fp := identity.AuthTokenFingerprint("tok")
	existing := &identity.UserCache{
		VRCUserID:          userID,
		UserKind:           identity.UserKindSelf,
		SessionFingerprint: fp,
		Bio:                "cached bio",
		BioLinksJSON:       `["https://cached.example"]`,
		Pronouns:           "cached",
		LastUpdated:        time.Now().UTC(),
	}
	repo := &mockUserCacheRepo{getSelfRow: existing}
	api := &mockAPIClient{
		token: "tok",
		getCurrentUser: &vrchatapi.CurrentUserProfile{
			ID:          userID,
			DisplayName: "Self",
		},
		getPublicProfileErr: errors.New("public profile unavailable"),
	}
	uc := NewIdentityUseCase(repo, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)

	if _, err := uc.fetchAndUpsertCurrentUser(ctx, fp); err != nil {
		t.Fatalf("fetchAndUpsertCurrentUser: %v", err)
	}
	if repo.lastUpsertSelf == nil {
		t.Fatal("expected upsert")
	}
	if repo.lastUpsertSelf.Bio != "cached bio" {
		t.Fatalf("bio = %q, want cached bio", repo.lastUpsertSelf.Bio)
	}
	if repo.lastUpsertSelf.Pronouns != "cached" {
		t.Fatalf("pronouns = %q, want cached", repo.lastUpsertSelf.Pronouns)
	}
}

func TestIdentityUseCase_UpdateSelfEditableProfile_persistsBioWhenPronounsFails(t *testing.T) {
	ctx := context.Background()
	const userID = "usr_partial"
	api := &mockAPIClient{
		token: "tok",
		getCurrentUser: &vrchatapi.CurrentUserProfile{
			ID:          userID,
			DisplayName: "Self",
		},
		updatePronounsErr: errors.New("pronouns update failed"),
	}
	fp := identity.AuthTokenFingerprint("tok")
	repo := &mockUserCacheRepo{
		getSelfRow: &identity.UserCache{
			VRCUserID:          userID,
			UserKind:           identity.UserKindSelf,
			SessionFingerprint: fp,
			Bio:                "old bio",
			LastUpdated:        time.Now().UTC(),
		},
	}
	uc := NewIdentityUseCase(repo, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)

	got, err := uc.UpdateSelfEditableProfile(ctx, SelfProfileUpdate{
		Bio:      "new bio",
		BioLinks: nil,
		Pronouns: "they/them",
	})
	if !errors.Is(err, ErrSelfProfileBioSavedPronounsFailed) {
		t.Fatalf("err = %v, want ErrSelfProfileBioSavedPronounsFailed", err)
	}
	if got == nil || got.Bio != "new bio" {
		t.Fatalf("partial cache = %+v, want bio new bio", got)
	}
	if api.updateProfileCalls != 1 {
		t.Fatalf("UpdateProfile calls = %d, want 1", api.updateProfileCalls)
	}
	if repo.getSelfRow == nil || repo.getSelfRow.Bio != "new bio" {
		got := ""
		if repo.getSelfRow != nil {
			got = repo.getSelfRow.Bio
		}
		t.Fatalf("cached bio after partial failure = %q, want new bio", got)
	}
}

func TestIdentityUseCase_fetchAndUpsertCurrentUser_propagatesSessionExpiredOnMerge(t *testing.T) {
	ctx := context.Background()
	const userID = "usr_merge_session"
	fp := identity.AuthTokenFingerprint("tok")
	repo := &mockUserCacheRepo{
		getSelfRow: &identity.UserCache{
			VRCUserID:          userID,
			UserKind:           identity.UserKindSelf,
			SessionFingerprint: fp,
			LastUpdated:        time.Now().UTC(),
		},
	}
	api := &mockAPIClient{
		token: "tok",
		getCurrentUser: &vrchatapi.CurrentUserProfile{
			ID:          userID,
			DisplayName: "Self",
		},
		getPublicProfileErr: fmt.Errorf("wrapped: %w", vrchatapi.ErrSessionExpired),
	}
	uc := NewIdentityUseCase(repo, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)

	_, err := uc.fetchAndUpsertCurrentUser(ctx, fp)
	if !errors.Is(err, vrchatapi.ErrSessionExpired) {
		t.Fatalf("err = %v, want ErrSessionExpired", err)
	}
	if api.token != "" {
		t.Fatal("expected token cleared on session expired")
	}
}

func TestIdentityUseCase_UpdateSelfEditableProfile_returnsLocalWhenRefreshFails(t *testing.T) {
	ctx := context.Background()
	const userID = "usr_refresh_fail"
	api := &mockAPIClient{
		token: "tok",
		getCurrentUser: &vrchatapi.CurrentUserProfile{
			ID:          userID,
			DisplayName: "Self",
		},
		getPublicProfile: &vrchatapi.PublicProfile{
			ID:  userID,
			Bio: "stale from api",
		},
		getCurrentUserErr:      errors.New("auth user unavailable"),
		getCurrentUserErrAfter: 0,
	}
	fp := identity.AuthTokenFingerprint("tok")
	repo := &mockUserCacheRepo{
		getSelfRow: &identity.UserCache{
			VRCUserID:          userID,
			UserKind:           identity.UserKindSelf,
			SessionFingerprint: fp,
			Bio:                "old bio",
			LastUpdated:        time.Now().UTC(),
		},
	}
	uc := NewIdentityUseCase(repo, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)

	got, err := uc.UpdateSelfEditableProfile(ctx, SelfProfileUpdate{
		Bio:      "new bio",
		BioLinks: []string{"https://example.com"},
		Pronouns: "they/them",
	})
	if err != nil {
		t.Fatalf("UpdateSelfEditableProfile: %v", err)
	}
	if got == nil || got.Bio != "new bio" || got.Pronouns != "they/them" {
		t.Fatalf("got cache %+v, want normalized values", got)
	}
}
