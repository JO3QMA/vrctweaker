package vrchatapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// World is a minimal GET /worlds/{id} payload for the world detail screen.
type World struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	Tags              []string `json:"tags"`
	ThumbnailImageURL string   `json:"thumbnailImageUrl"`
	ImageURL          string   `json:"imageUrl"`
}

// GetWorld fetches world metadata by id (requires auth).
func (c *Client) GetWorld(ctx context.Context, worldID string) (*World, error) {
	worldID = strings.TrimSpace(worldID)
	if worldID == "" {
		return nil, fmt.Errorf("empty world id")
	}
	path := "/worlds/" + url.PathEscape(worldID)
	resp, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var w World
	if err := json.Unmarshal(body, &w); err != nil {
		return nil, fmt.Errorf("decode world: %w", err)
	}
	if strings.TrimSpace(w.ID) == "" {
		return nil, fmt.Errorf("world response missing id")
	}
	return &w, nil
}
