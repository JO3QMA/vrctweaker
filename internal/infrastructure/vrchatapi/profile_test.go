package vrchatapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

const testProfileUserID = "usr_profile_test"

func TestClient_GetPublicProfile_emptyUserID(t *testing.T) {
	t.Parallel()
	c := NewClient("")
	_, err := c.GetPublicProfile(context.Background(), "", true)
	if err == nil {
		t.Fatal("expected error for empty user id")
	}
}

func TestClient_GetPublicProfile_asSelfQuery(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path != "/api/1/profile/"+testProfileUserID {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("asSelf") != "true" {
			t.Errorf("asSelf query = %q, want true", r.URL.Query().Get("asSelf"))
		}
		_ = json.NewEncoder(w).Encode(PublicProfile{
			ID:       testProfileUserID,
			Bio:      "hello",
			Pronouns: "they/them",
			BioLinks: []string{"https://example.com"},
		})
	}))
	t.Cleanup(srv.Close)

	c := NewClient("")
	c.apiRoot = srv.URL + "/api/1"
	c.SetAuthToken("tok")
	got, err := c.GetPublicProfile(context.Background(), testProfileUserID, true)
	if err != nil {
		t.Fatalf("GetPublicProfile: %v", err)
	}
	if got.Bio != "hello" || got.Pronouns != "they/them" || len(got.BioLinks) != 1 {
		t.Fatalf("unexpected profile: %+v", got)
	}
}

func TestClient_UpdateProfile_requestBody(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/1/profile/"+testProfileUserID {
			http.NotFound(w, r)
			return
		}
		b, _ := io.ReadAll(r.Body)
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Errorf("body json: %v", err)
		}
		if m["bio"] != "bio text" {
			t.Errorf("bio = %v", m["bio"])
		}
		links, ok := m["bioLinks"].([]any)
		if !ok || len(links) != 1 || links[0] != "https://a.example" {
			t.Errorf("bioLinks = %v", m["bioLinks"])
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	c := NewClient("")
	c.apiRoot = srv.URL + "/api/1"
	c.SetAuthToken("tok")
	if err := c.UpdateProfile(context.Background(), testProfileUserID, "bio text", []string{"https://a.example"}); err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
}

func TestClient_UpdateUserPronouns_requestBody(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/1/users/"+testProfileUserID {
			http.NotFound(w, r)
			return
		}
		b, _ := io.ReadAll(r.Body)
		var m map[string]string
		if err := json.Unmarshal(b, &m); err != nil {
			t.Errorf("body json: %v", err)
		}
		if m["pronouns"] != "she/her" {
			t.Errorf("pronouns = %q", m["pronouns"])
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	c := NewClient("")
	c.apiRoot = srv.URL + "/api/1"
	c.SetAuthToken("tok")
	if err := c.UpdateUserPronouns(context.Background(), testProfileUserID, "she/her"); err != nil {
		t.Fatalf("UpdateUserPronouns: %v", err)
	}
}
