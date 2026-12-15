package identity

import "encoding/json"

// PublicProfileSnapshot carries profile fields merged from GET /profile/{userId}.
type PublicProfileSnapshot struct {
	Bio               string
	BioLinksJSON      string
	Pronouns          string
	Status            string
	StatusDescription string
}

// MergePublicProfileIntoSelfCache updates editable/readable profile fields on a self row.
func MergePublicProfileIntoSelfCache(u *UserCache, snap PublicProfileSnapshot) {
	if u == nil || u.UserKind != UserKindSelf {
		return
	}
	u.Bio = snap.Bio
	u.BioLinksJSON = snap.BioLinksJSON
	u.Pronouns = snap.Pronouns
	if snap.Status != "" {
		u.Status = snap.Status
	}
	if snap.StatusDescription != "" {
		u.StatusDescription = snap.StatusDescription
	}
}

// BioLinksJSONFromSlice marshals bio link URLs for users_cache storage.
func BioLinksJSONFromSlice(links []string) string {
	if len(links) == 0 {
		return ""
	}
	b, err := json.Marshal(links)
	if err != nil {
		return ""
	}
	return string(b)
}
