package usecase

import "context"

// LocalPlayerModerationAccount summarizes one on-disk vrcset file.
type LocalPlayerModerationAccount struct {
	AccountUserID string `json:"accountUserId"`
	FileName      string `json:"fileName"`
	EntryCount    int    `json:"entryCount"`
}

// LocalPlayerModerationEntry is a list row for the UI.
type LocalPlayerModerationEntry struct {
	RowID       string `json:"rowId"`
	VRCUserID   string `json:"vrcUserId,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	State       string `json:"state"`
	RawValue    string `json:"rawValue,omitempty"`
	IsOpaque    bool   `json:"isOpaque"`
}

// LocalPlayerModerationStatus exposes platform and runtime warnings.
type LocalPlayerModerationStatus struct {
	Supported       bool   `json:"supported"`
	Directory       string `json:"directory"`
	DirectoryExists bool   `json:"directoryExists"`
	VRChatRunning   bool   `json:"vrchatRunning"`
}

// LocalPlayerModerationSaveEntry is one row sent from the client on save.
type LocalPlayerModerationSaveEntry struct {
	RowID     string `json:"rowId"`
	VRCUserID string `json:"vrcUserId,omitempty"`
	State     string `json:"state"`
	RawValue  string `json:"rawValue,omitempty"`
	IsOpaque  bool   `json:"isOpaque"`
	Omit      bool   `json:"omit"`
}

// DisplayNameResolver returns display names for VRChat user ids when known.
// LookupDisplayNames is the primary batch API; LookupDisplayName is a convenience wrapper.
// Implementations are best-effort: errors or cache misses yield empty strings/maps (no error to callers).
type DisplayNameResolver interface {
	LookupDisplayName(ctx context.Context, vrcUserID string) string
	LookupDisplayNames(ctx context.Context, vrcUserIDs []string) map[string]string
}
