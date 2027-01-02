package usecase

import (
	"context"
	"errors"
	"testing"

	"vrchat-tweaker/internal/domain/identity"
	"vrchat-tweaker/internal/infrastructure/vrchatapi"
)

func TestLookupCachedDisplayNames_returnsCachedNamesWithoutAPI(t *testing.T) {
	cachedID := "usr_aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	missingID := "usr_bbbbbbbb-cccc-dddd-eeee-ffffffffffff"
	repo := &mockUserCacheRepo{
		getByID: map[string]*identity.UserCache{
			cachedID: {VRCUserID: cachedID, DisplayName: "CachedName"},
		},
	}
	api := &mockAPIClient{token: "tok"}
	identityUC := NewIdentityUseCase(repo, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	lookup := LookupCachedDisplayNames(identityUC)

	got := lookup(context.Background(), []string{cachedID, missingID})
	if got[cachedID] != "CachedName" {
		t.Fatalf("cached name: got %q", got[cachedID])
	}
	if got[missingID] != "" {
		t.Fatalf("cache miss should be empty, got %q", got[missingID])
	}
	if api.getUserCalls != 0 {
		t.Fatalf("API refetch is not allowed, getUserCalls=%d", api.getUserCalls)
	}
}

func TestLookupCachedDisplayNames_nilIdentityReturnsEmptyMap(t *testing.T) {
	lookup := LookupCachedDisplayNames(nil)
	got := lookup(context.Background(), []string{"usr_aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"})
	if got == nil {
		t.Fatal("want empty map, got nil")
	}
	if len(got) != 0 {
		t.Fatalf("want empty map, got %#v", got)
	}
}

func TestLookupCachedDisplayNames_nilUserCacheRepoReturnsEmptyMap(t *testing.T) {
	identityUC := NewIdentityUseCase(nil, &mockAPIClient{token: "tok"}, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	lookup := LookupCachedDisplayNames(identityUC)
	got := lookup(context.Background(), []string{"usr_aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"})
	if got == nil {
		t.Fatal("want empty map, got nil")
	}
	if len(got) != 0 {
		t.Fatalf("want empty map, got %#v", got)
	}
}

func TestLookupCachedDisplayNames_repoErrorReturnsEmptyMap(t *testing.T) {
	repo := &mockUserCacheRepo{getDisplayNamesErr: errors.New("cache unavailable")}
	api := &mockAPIClient{token: "tok"}
	identityUC := NewIdentityUseCase(repo, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)
	lookup := LookupCachedDisplayNames(identityUC)

	got := lookup(context.Background(), []string{"usr_aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"})
	if got == nil {
		t.Fatal("want empty map, got nil")
	}
	if len(got) != 0 {
		t.Fatalf("want empty map on lookup error, got %#v", got)
	}
	if api.getUserCalls != 0 {
		t.Fatalf("API refetch is not allowed, getUserCalls=%d", api.getUserCalls)
	}
}
