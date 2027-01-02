package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"vrchat-tweaker/internal/domain/activity"
	"vrchat-tweaker/internal/infrastructure/vrchatapi"
)

type memWorldInfoRepo struct {
	byID map[string]*activity.WorldInfo
}

func (m *memWorldInfoRepo) UpsertVisit(context.Context, string, time.Time) error { return nil }
func (m *memWorldInfoRepo) UpsertDisplayName(context.Context, string, string, time.Time) error {
	return nil
}
func (m *memWorldInfoRepo) UpsertAPIMetadata(_ context.Context, worldID, displayName, description, tagsJSON, thumbnailURL string, fetchedAt time.Time) error {
	if m.byID == nil {
		m.byID = make(map[string]*activity.WorldInfo)
	}
	ft := fetchedAt.UTC()
	m.byID[worldID] = &activity.WorldInfo{
		WorldID:        worldID,
		DisplayName:    displayName,
		APIDescription: description,
		APITagsJSON:    tagsJSON,
		ThumbnailURL:   thumbnailURL,
		APIFetchedAt:   &ft,
	}
	return nil
}
func (m *memWorldInfoRepo) GetByWorldID(_ context.Context, worldID string) (*activity.WorldInfo, error) {
	if m.byID == nil {
		return nil, nil
	}
	wi := m.byID[worldID]
	if wi == nil {
		return nil, nil
	}
	cp := *wi
	return &cp, nil
}

func TestIdentityUseCase_ResolveWorldMetadata_notAuthenticated(t *testing.T) {
	ctx := context.Background()
	worldRepo := &memWorldInfoRepo{
		byID: map[string]*activity.WorldInfo{
			"wrld_local": {WorldID: "wrld_local", DisplayName: "Local Name"},
		},
	}
	api := &mockAPIClient{}
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, worldRepo)

	bundle, err := uc.ResolveWorldMetadata(ctx, "wrld_local")
	if err != nil {
		t.Fatal(err)
	}
	if bundle.DisplayName != "Local Name" {
		t.Fatalf("display name: %q", bundle.DisplayName)
	}
	if bundle.Status != WorldMetadataStatusNotAuthenticated {
		t.Fatalf("status: %q", bundle.Status)
	}
	if api.getWorldCalls != 0 {
		t.Fatalf("GetWorld calls = %d", api.getWorldCalls)
	}
}

func TestIdentityUseCase_ResolveWorldMetadata_usesCacheWhenFieldsEmptyButFresh(t *testing.T) {
	ctx := context.Background()
	ft := time.Now().UTC()
	worldRepo := &memWorldInfoRepo{
		byID: map[string]*activity.WorldInfo{
			"wrld_empty_meta": {
				WorldID:     "wrld_empty_meta",
				DisplayName: "Cached Name",
				APIFetchedAt: func() *time.Time {
					tm := ft
					return &tm
				}(),
			},
		},
	}
	api := &mockAPIClient{token: "tok"}
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, worldRepo)

	bundle, err := uc.ResolveWorldMetadata(ctx, "wrld_empty_meta")
	if err != nil {
		t.Fatal(err)
	}
	if bundle.Status != WorldMetadataStatusCached || bundle.DisplayName != "Cached Name" {
		t.Fatalf("bundle: %+v", bundle)
	}
	if api.getWorldCalls != 0 {
		t.Fatalf("GetWorld calls = %d", api.getWorldCalls)
	}
}

type failingUpsertWorldRepo struct {
	*memWorldInfoRepo
}

func (f *failingUpsertWorldRepo) UpsertAPIMetadata(context.Context, string, string, string, string, string, time.Time) error {
	return errors.New("upsert failed")
}

func TestIdentityUseCase_ResolveWorldMetadata_upsertFailureStillReturnsAPI(t *testing.T) {
	ctx := context.Background()
	worldRepo := &failingUpsertWorldRepo{memWorldInfoRepo: &memWorldInfoRepo{byID: map[string]*activity.WorldInfo{}}}
	api := &mockAPIClient{
		token: "tok",
		getWorld: &vrchatapi.World{
			ID:          "wrld_api",
			Name:        "API World",
			Description: "Desc",
			Tags:        []string{"tag_a"},
		},
	}
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, worldRepo)

	bundle, err := uc.ResolveWorldMetadata(ctx, "wrld_api")
	if err != nil {
		t.Fatal(err)
	}
	if bundle.Status != WorldMetadataStatusOK || bundle.DisplayName != "API World" {
		t.Fatalf("bundle: %+v", bundle)
	}
}

func TestIdentityUseCase_ResolveWorldMetadata_fetchesAndCaches(t *testing.T) {
	ctx := context.Background()
	worldRepo := &memWorldInfoRepo{byID: map[string]*activity.WorldInfo{}}
	api := &mockAPIClient{
		token: "tok",
		getWorld: &vrchatapi.World{
			ID:                "wrld_api",
			Name:              "API World",
			Description:       "Desc",
			Tags:              []string{"tag_a"},
			ThumbnailImageURL: "https://example.com/t.jpg",
		},
	}
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, worldRepo)

	bundle, err := uc.ResolveWorldMetadata(ctx, "wrld_api")
	if err != nil {
		t.Fatal(err)
	}
	if bundle.Status != WorldMetadataStatusOK || bundle.DisplayName != "API World" {
		t.Fatalf("bundle: %+v", bundle)
	}
	if len(bundle.Tags) != 1 || bundle.Tags[0] != "tag_a" {
		t.Fatalf("tags: %+v", bundle.Tags)
	}
	cached := worldRepo.byID["wrld_api"]
	if cached == nil || cached.APIDescription != "Desc" {
		t.Fatalf("cached: %+v", cached)
	}
	var tags []string
	if json.Unmarshal([]byte(cached.APITagsJSON), &tags) != nil || len(tags) != 1 {
		t.Fatalf("tags json: %q", cached.APITagsJSON)
	}
}

func TestIdentityUseCase_ResolveWorldMetadata_nilWorldRepoFetchesAPI(t *testing.T) {
	ctx := context.Background()
	api := &mockAPIClient{
		token: "tok",
		getWorld: &vrchatapi.World{
			ID:   "wrld_api",
			Name: "API World",
		},
	}
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil, nil, nil)

	bundle, err := uc.ResolveWorldMetadata(ctx, "wrld_api")
	if err != nil {
		t.Fatal(err)
	}
	if bundle.Status != WorldMetadataStatusOK || bundle.DisplayName != "API World" {
		t.Fatalf("bundle: %+v", bundle)
	}
	if api.getWorldCalls != 1 {
		t.Fatalf("GetWorld calls = %d", api.getWorldCalls)
	}
}
