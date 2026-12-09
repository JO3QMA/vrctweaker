package usecase

import (
	"context"
	"encoding/json"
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
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil)
	uc.SetWorldInfoRepo(worldRepo)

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
	uc := NewIdentityUseCase(&mockUserCacheRepo{}, api, vrchatapi.NewStubCredentialStore(), newMockSettingsRepo(), nil)
	uc.SetWorldInfoRepo(worldRepo)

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
