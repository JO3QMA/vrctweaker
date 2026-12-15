package vrchatapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// PublicProfile is the GET /profile/{userId} payload subset used for self profile cache/display.
type PublicProfile struct {
	ID                string   `json:"id"`
	Bio               string   `json:"bio"`
	BioLinks          []string `json:"bioLinks"`
	Pronouns          string   `json:"pronouns"`
	Status            string   `json:"status"`
	StatusDescription string   `json:"statusDescription"`
}

func profilePath(userID string) (string, error) {
	if userID == "" {
		return "", fmt.Errorf("profile: empty user id")
	}
	return "/profile/" + url.PathEscape(userID), nil
}

// GetPublicProfile fetches GET /profile/{userId}. When asSelf is true, query asSelf=true is sent.
func (c *Client) GetPublicProfile(ctx context.Context, userID string, asSelf bool) (*PublicProfile, error) {
	path, err := profilePath(userID)
	if err != nil {
		return nil, err
	}
	if asSelf {
		path += "?asSelf=true"
	}
	resp, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var p PublicProfile
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, fmt.Errorf("decode public profile: %w", err)
	}
	if p.ID == "" {
		p.ID = userID
	}
	return &p, nil
}

// UpdateProfile updates bio and bioLinks via PUT /profile/{userId}.
func (c *Client) UpdateProfile(ctx context.Context, userID, bio string, bioLinks []string) error {
	path, err := profilePath(userID)
	if err != nil {
		return err
	}
	if bioLinks == nil {
		bioLinks = []string{}
	}
	body := map[string]any{
		"bio":      bio,
		"bioLinks": bioLinks,
	}
	resp, err := c.do(ctx, http.MethodPut, path, body)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	return nil
}

// UpdateUserPronouns updates pronouns via PUT /users/{userId}.
func (c *Client) UpdateUserPronouns(ctx context.Context, userID, pronouns string) error {
	path, err := putUserPath(userID)
	if err != nil {
		return err
	}
	body := map[string]string{"pronouns": pronouns}
	resp, err := c.do(ctx, http.MethodPut, path, body)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	return nil
}
