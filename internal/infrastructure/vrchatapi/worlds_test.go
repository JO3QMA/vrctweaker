package vrchatapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_GetWorld_ok(t *testing.T) {
	t.Parallel()
	const worldID = "wrld_11111111-2222-3333-4444-555555555555"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/1/worlds/"+worldID {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":                worldID,
			"name":              "Test World",
			"description":       "A test world",
			"tags":              []string{"test", "vrchat"},
			"thumbnailImageUrl": "https://example.com/thumb.jpg",
		})
	}))
	t.Cleanup(srv.Close)

	c := NewClient("")
	c.apiRoot = srv.URL + "/api/1"
	c.SetAuthToken("x")

	w, err := c.GetWorld(context.Background(), worldID)
	if err != nil {
		t.Fatalf("GetWorld: %v", err)
	}
	if w.ID != worldID || w.Name != "Test World" || w.Description != "A test world" {
		t.Fatalf("world: %+v", w)
	}
	if len(w.Tags) != 2 || w.ThumbnailImageURL != "https://example.com/thumb.jpg" {
		t.Fatalf("tags/thumbnail: %+v", w)
	}
}

func TestClient_GetWorld_emptyIDInResponse(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"name": "No ID",
		})
	}))
	t.Cleanup(srv.Close)

	c := NewClient("")
	c.apiRoot = srv.URL + "/api/1"
	c.SetAuthToken("x")

	_, err := c.GetWorld(context.Background(), "wrld_11111111-2222-3333-4444-555555555555")
	if err == nil {
		t.Fatal("expected error for empty id in response")
	}
}
