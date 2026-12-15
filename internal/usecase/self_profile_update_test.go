package usecase

import (
	"context"
	"testing"
	"time"

	"vrchat-tweaker/internal/domain/identity"
	"vrchat-tweaker/internal/infrastructure/vrchatapi"
)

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
		tooMany[i] = "https://example.com"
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
	uc := NewIdentityUseCase(repo, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil)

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
