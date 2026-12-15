package wailsapp

import (
	"fmt"

	"vrchat-tweaker/internal/usecase"
)

// GetLocalPlayerModerationStatus returns platform support and VRChat running state.
func (a *App) GetLocalPlayerModerationStatus() (usecase.LocalPlayerModerationStatus, error) {
	if err := a.requireReady(); err != nil {
		return usecase.LocalPlayerModerationStatus{}, err
	}
	// Unsupported platforms leave localPlayerModerations nil; status uses Supported=false (zero value).
	if a.localPlayerModerations == nil {
		return usecase.LocalPlayerModerationStatus{}, nil
	}
	return a.localPlayerModerations.Status(a.ctx)
}

// ListLocalPlayerModerationAccounts lists vrcset files per logged-in VRChat account on disk.
func (a *App) ListLocalPlayerModerationAccounts() ([]usecase.LocalPlayerModerationAccount, error) {
	if err := a.requireReady(); err != nil {
		return nil, err
	}
	if a.localPlayerModerations == nil {
		return []usecase.LocalPlayerModerationAccount{}, nil
	}
	accounts, err := a.localPlayerModerations.ListAccounts(a.ctx)
	if err != nil {
		return nil, err
	}
	if accounts == nil {
		return []usecase.LocalPlayerModerationAccount{}, nil
	}
	return accounts, nil
}

// ListLocalPlayerModerationEntries returns show/hide rows for one account file.
func (a *App) ListLocalPlayerModerationEntries(accountUserID string) ([]usecase.LocalPlayerModerationEntry, error) {
	if err := a.requireReady(); err != nil {
		return nil, err
	}
	// nil use case: same as empty list (UI gates on GetLocalPlayerModerationStatus.Supported).
	if a.localPlayerModerations == nil {
		return []usecase.LocalPlayerModerationEntry{}, nil
	}
	rows, err := a.localPlayerModerations.ListEntries(a.ctx, accountUserID)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		return []usecase.LocalPlayerModerationEntry{}, nil
	}
	return rows, nil
}

// SaveLocalPlayerModerationEntries writes show/hide rows back to disk.
func (a *App) SaveLocalPlayerModerationEntries(accountUserID string, rows []usecase.LocalPlayerModerationSaveEntry) error {
	if err := a.requireReady(); err != nil {
		return err
	}
	if a.localPlayerModerations == nil {
		return fmt.Errorf("local player moderations: not initialized")
	}
	return a.localPlayerModerations.SaveEntries(a.ctx, accountUserID, rows)
}
