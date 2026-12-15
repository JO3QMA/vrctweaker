//go:build !windows

package usecase

import (
	"context"
	"errors"
)

// LocalPlayerModerationsUseCase is only available on Windows.
type LocalPlayerModerationsUseCase struct{}

// NewLocalPlayerModerationsUseCase returns a no-op use case on non-Windows platforms.
func NewLocalPlayerModerationsUseCase(_ VRChatRunningChecker, _ DisplayNameResolver) (*LocalPlayerModerationsUseCase, error) {
	return &LocalPlayerModerationsUseCase{}, nil
}

// Status reports unsupported platform.
func (uc *LocalPlayerModerationsUseCase) Status(ctx context.Context) (LocalPlayerModerationStatus, error) {
	_ = ctx
	return LocalPlayerModerationStatus{Supported: false}, nil
}

// ListAccounts returns an empty list on non-Windows.
func (uc *LocalPlayerModerationsUseCase) ListAccounts(ctx context.Context) ([]LocalPlayerModerationAccount, error) {
	_ = ctx
	return []LocalPlayerModerationAccount{}, nil
}

// ListEntries returns nil on non-Windows.
func (uc *LocalPlayerModerationsUseCase) ListEntries(ctx context.Context, accountUserID string) ([]LocalPlayerModerationEntry, error) {
	_ = ctx
	_ = accountUserID
	return nil, nil
}

// SaveEntries is unsupported on non-Windows.
func (uc *LocalPlayerModerationsUseCase) SaveEntries(ctx context.Context, accountUserID string, rows []LocalPlayerModerationSaveEntry) error {
	_ = ctx
	_ = accountUserID
	_ = rows
	return errors.New("local player moderations unsupported")
}
