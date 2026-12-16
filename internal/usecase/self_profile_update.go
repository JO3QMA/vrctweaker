package usecase

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strings"
	"unicode/utf8"

	"vrchat-tweaker/internal/domain/identity"
)

// SelfProfileUpdate is the editable subset of the logged-in user's profile.
type SelfProfileUpdate struct {
	Bio      string   `json:"bio"`
	BioLinks []string `json:"bioLinks"`
	Pronouns string   `json:"pronouns"`
}

const (
	maxVRChatBioRunes      = 512
	maxVRChatPronounsRunes = 32
	// VRChat profile UI exposes three bio link slots.
	maxVRChatBioLinks = 3
)

func normalizeSelfProfileBioLinks(links []string) ([]string, error) {
	out := make([]string, 0, len(links))
	for _, raw := range links {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if strings.ContainsAny(s, "\n\r") {
			return nil, fmt.Errorf("bio link must not contain line breaks")
		}
		u, err := url.Parse(s)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return nil, fmt.Errorf("bio link must be a valid URL")
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			return nil, fmt.Errorf("bio link must use http or https")
		}
		out = append(out, s)
	}
	if len(out) > maxVRChatBioLinks {
		return nil, fmt.Errorf("at most %d bio links allowed", maxVRChatBioLinks)
	}
	return out, nil
}

func validateSelfProfileUpdate(req SelfProfileUpdate) (SelfProfileUpdate, error) {
	bio := req.Bio
	if utf8.RuneCountInString(bio) > maxVRChatBioRunes {
		return SelfProfileUpdate{}, fmt.Errorf("bio must be at most %d characters", maxVRChatBioRunes)
	}
	pronouns := strings.TrimSpace(req.Pronouns)
	if utf8.RuneCountInString(pronouns) > maxVRChatPronounsRunes {
		return SelfProfileUpdate{}, fmt.Errorf("pronouns must be at most %d characters", maxVRChatPronounsRunes)
	}
	links, err := normalizeSelfProfileBioLinks(req.BioLinks)
	if err != nil {
		return SelfProfileUpdate{}, err
	}
	return SelfProfileUpdate{Bio: bio, BioLinks: links, Pronouns: pronouns}, nil
}

// UpdateSelfEditableProfile writes bio/bioLinks (PUT /profile) and pronouns (PUT /users) then refreshes self cache.
func (uc *IdentityUseCase) UpdateSelfEditableProfile(ctx context.Context, req SelfProfileUpdate) (*identity.UserCache, error) {
	normalized, err := validateSelfProfileUpdate(req)
	if err != nil {
		return nil, err
	}
	u, _, err := uc.GetCurrentUser(ctx, false)
	if err != nil {
		return nil, err
	}
	id := strings.TrimSpace(u.ID)
	if id == "" {
		return nil, fmt.Errorf("current user id unavailable")
	}
	if err := uc.handleSessionError(uc.apiClient.UpdateProfile(ctx, id, normalized.Bio, normalized.BioLinks)); err != nil {
		return nil, err
	}
	if err := uc.handleSessionError(uc.apiClient.UpdateUserPronouns(ctx, id, normalized.Pronouns)); err != nil {
		if _, refreshErr := uc.GetSelfProfile(ctx, true); refreshErr != nil {
			log.Printf("identity: refresh self cache after partial profile update: %v", refreshErr)
		}
		return nil, err
	}
	return uc.GetSelfProfile(ctx, true)
}
