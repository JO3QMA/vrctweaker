package usecase

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/net/idna"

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

// ErrSelfProfileBioSavedPronounsFailed means bio and bio links were updated but pronouns PUT failed.
var ErrSelfProfileBioSavedPronounsFailed = errors.New("self profile: bio and links saved; pronouns update failed")

func canonicalizeSelfProfileBioLink(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if strings.ContainsAny(s, "\n\r") {
		return "", fmt.Errorf("bio link must not contain line breaks")
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme == "" || u.Host == "" || u.Hostname() == "" {
		return "", fmt.Errorf("bio link must be a valid URL")
	}
	u.Scheme = strings.ToLower(u.Scheme)
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("bio link must use http or https")
	}
	host := strings.ToLower(u.Hostname())
	if !strings.Contains(host, ":") {
		asciiHost, idnaErr := idna.Lookup.ToASCII(host)
		if idnaErr != nil || asciiHost == "" {
			return "", fmt.Errorf("bio link host must be a valid domain")
		}
		host = strings.ToLower(asciiHost)
	}
	port := u.Port()
	if port != "" {
		parsedPort, portErr := strconv.ParseUint(port, 10, 16)
		if portErr != nil {
			return "", fmt.Errorf("bio link port must be valid")
		}
		if (u.Scheme == "http" && parsedPort == 80) || (u.Scheme == "https" && parsedPort == 443) {
			port = ""
		} else {
			port = strconv.FormatUint(parsedPort, 10)
		}
	}
	switch {
	case port != "":
		u.Host = net.JoinHostPort(host, port)
	case strings.Contains(host, ":"):
		u.Host = "[" + host + "]"
	default:
		u.Host = host
	}
	if u.Path == "" {
		u.Path = "/"
	}
	return u.String(), nil
}

func normalizeSelfProfileBioLinks(links []string) ([]string, error) {
	out := make([]string, 0, len(links))
	seen := make(map[string]struct{})
	for _, raw := range links {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		canonical, err := canonicalizeSelfProfileBioLink(raw)
		if err != nil {
			return nil, err
		}
		if _, dup := seen[canonical]; dup {
			continue
		}
		seen[canonical] = struct{}{}
		out = append(out, canonical)
	}
	if len(out) > maxVRChatBioLinks {
		return nil, fmt.Errorf("at most %d bio links allowed", maxVRChatBioLinks)
	}
	return out, nil
}

func validateSelfProfileUpdate(req SelfProfileUpdate) (SelfProfileUpdate, error) {
	bio := strings.TrimSpace(req.Bio)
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

func (uc *IdentityUseCase) persistSelfEditableProfileLocally(
	ctx context.Context,
	sessionFingerprint string,
	normalized SelfProfileUpdate,
	includePronouns bool,
) (*identity.UserCache, error) {
	if uc.userCacheRepo == nil {
		return nil, errors.New("user cache repository unavailable")
	}
	row, err := uc.userCacheRepo.GetSelfBySessionFingerprint(ctx, sessionFingerprint)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errors.New("self profile not in cache")
	}
	next := *row
	next.Bio = normalized.Bio
	next.BioLinksJSON = identity.BioLinksJSONFromSlice(normalized.BioLinks)
	if includePronouns {
		next.Pronouns = normalized.Pronouns
	}
	next.LastUpdated = time.Now().UTC()
	if err := uc.userCacheRepo.UpsertSelf(ctx, &next); err != nil {
		return nil, err
	}
	uc.emitSelfCacheChanged()
	out := next
	return &out, nil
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
	if u == nil {
		return nil, fmt.Errorf("current user unavailable")
	}
	id := strings.TrimSpace(u.ID)
	if id == "" {
		return nil, fmt.Errorf("current user id unavailable")
	}
	fp := identity.AuthTokenFingerprint(uc.apiClient.GetAuthToken())
	if err := uc.handleSessionError(uc.apiClient.UpdateProfile(ctx, id, normalized.Bio, normalized.BioLinks)); err != nil {
		return nil, err
	}
	if _, patchErr := uc.persistSelfEditableProfileLocally(ctx, fp, normalized, false); patchErr != nil {
		log.Printf("identity: persist self bio after profile update: %v", patchErr)
	}
	if err := uc.handleSessionError(uc.apiClient.UpdateUserPronouns(ctx, id, normalized.Pronouns)); err != nil {
		local, patchErr := uc.persistSelfEditableProfileLocally(ctx, fp, normalized, false)
		if patchErr != nil {
			log.Printf("identity: persist self bio after pronouns failure: %v", patchErr)
		}
		wrapped := fmt.Errorf("%w: %w", ErrSelfProfileBioSavedPronounsFailed, err)
		if local != nil {
			return local, wrapped
		}
		return nil, wrapped
	}
	local, patchErr := uc.persistSelfEditableProfileLocally(ctx, fp, normalized, true)
	if patchErr != nil {
		return nil, fmt.Errorf("persist self profile cache: %w", patchErr)
	}
	if refreshed, refreshErr := uc.GetSelfProfile(ctx, true); refreshErr == nil {
		return refreshed, nil
	} else {
		log.Printf("identity: refresh self profile after update: %v", refreshErr)
	}
	return local, nil
}
