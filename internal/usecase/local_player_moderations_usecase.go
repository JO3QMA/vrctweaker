//go:build windows

package usecase

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"vrchat-tweaker/internal/domain/localplayermoderations"
	"vrchat-tweaker/internal/infrastructure/filesystem"
	"vrchat-tweaker/internal/platform/paths"
)

// LocalPlayerModerationsUseCase manages show/hide avatar vrcset files.
type LocalPlayerModerationsUseCase struct {
	repo    *filesystem.LocalPlayerModerationsRepository
	running VRChatRunningChecker
	names   DisplayNameResolver
	dir     string
}

// NewLocalPlayerModerationsUseCase constructs the use case.
func NewLocalPlayerModerationsUseCase(running VRChatRunningChecker, names DisplayNameResolver) (*LocalPlayerModerationsUseCase, error) {
	dir, err := paths.VRChatLocalPlayerModerationsDir()
	if err != nil {
		return nil, err
	}
	return &LocalPlayerModerationsUseCase{
		repo:    filesystem.NewLocalPlayerModerationsRepository(dir),
		running: running,
		names:   names,
		dir:     dir,
	}, nil
}

// Status returns capability and environment hints.
func (uc *LocalPlayerModerationsUseCase) Status(ctx context.Context) (LocalPlayerModerationStatus, error) {
	_ = ctx
	st := LocalPlayerModerationStatus{
		Supported: true,
		Directory: uc.dir,
	}
	if info, err := os.Stat(uc.dir); err == nil && info.IsDir() {
		st.DirectoryExists = true
	}
	if uc.running != nil {
		if running, err := uc.running.VRChatRunning(); err == nil {
			st.VRChatRunning = running
		}
	}
	return st, nil
}

// ListAccounts lists account vrcset files.
func (uc *LocalPlayerModerationsUseCase) ListAccounts(ctx context.Context) ([]LocalPlayerModerationAccount, error) {
	_ = ctx
	names, err := uc.repo.ListAccountFiles()
	if err != nil {
		return nil, err
	}
	out := make([]LocalPlayerModerationAccount, 0, len(names))
	for _, name := range names {
		id, ok := localplayermoderations.AccountUserIDFromFileName(name)
		if !ok {
			continue
		}
		count := 0
		if f, err := uc.repo.Read(id); err == nil && f != nil {
			for _, ln := range f.Lines {
				if ln.Entry != nil {
					count++
				}
			}
		}
		out = append(out, LocalPlayerModerationAccount{
			AccountUserID: id,
			FileName:      name,
			EntryCount:    count,
		})
	}
	return out, nil
}

// ListEntries returns rows for one account file.
func (uc *LocalPlayerModerationsUseCase) ListEntries(ctx context.Context, accountUserID string) ([]LocalPlayerModerationEntry, error) {
	f, err := uc.repo.Read(strings.TrimSpace(accountUserID))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return uc.fileToEntries(ctx, f), nil
}

func (uc *LocalPlayerModerationsUseCase) fileToEntries(ctx context.Context, f *localplayermoderations.File) []LocalPlayerModerationEntry {
	var out []LocalPlayerModerationEntry
	for i, ln := range f.Lines {
		switch {
		case ln.Entry != nil:
			e := ln.Entry
			row := LocalPlayerModerationEntry{
				RowID:     "entry:" + e.UserID,
				VRCUserID: e.UserID,
				State:     localplayermoderations.StateKind(e.Value),
				RawValue:  e.Value,
			}
			if uc.names != nil {
				row.DisplayName = uc.names.LookupDisplayName(ctx, e.UserID)
			}
			out = append(out, row)
		case ln.Raw != nil:
			out = append(out, LocalPlayerModerationEntry{
				RowID:    fmt.Sprintf("raw:%d", i),
				State:    "unknown",
				IsOpaque: true,
			})
		}
	}
	return out
}

// SaveEntries applies client rows to the on-disk file.
func (uc *LocalPlayerModerationsUseCase) SaveEntries(ctx context.Context, accountUserID string, rows []LocalPlayerModerationSaveEntry) error {
	_ = ctx
	accountUserID = strings.TrimSpace(accountUserID)
	if err := localplayermoderations.ValidateUserID(accountUserID); err != nil {
		return err
	}
	existing, err := uc.repo.Read(accountUserID)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if existing == nil {
		existing = &localplayermoderations.File{}
	}
	byRow := map[string]LocalPlayerModerationSaveEntry{}
	for _, r := range rows {
		byRow[r.RowID] = r
	}
	var newLines []localplayermoderations.Line
	for i, ln := range existing.Lines {
		switch {
		case ln.Raw != nil:
			rawID := fmt.Sprintf("raw:%d", i)
			upd, ok := byRow[rawID]
			if ok && upd.Omit {
				continue
			}
			newLines = append(newLines, ln)
		case ln.Entry != nil:
			rowID := "entry:" + ln.Entry.UserID
			upd, ok := byRow[rowID]
			if ok && upd.Omit {
				continue
			}
			if ok && (upd.State == "hide" || upd.State == "show") {
				val, err := localplayermoderations.ValueForState(upd.State)
				if err != nil {
					return err
				}
				cp := *ln.Entry
				cp.Value = val
				newLines = append(newLines, localplayermoderations.Line{Entry: &cp})
				continue
			}
			if ok && upd.State == "unknown" && strings.TrimSpace(upd.RawValue) != "" {
				cp := *ln.Entry
				cp.Value = upd.RawValue
				newLines = append(newLines, localplayermoderations.Line{Entry: &cp})
				continue
			}
			newLines = append(newLines, ln)
		}
	}
	seen := map[string]struct{}{}
	for _, ln := range newLines {
		if ln.Entry != nil {
			seen[ln.Entry.UserID] = struct{}{}
		}
	}
	for _, r := range rows {
		if r.Omit || r.IsOpaque {
			continue
		}
		if !strings.HasPrefix(r.RowID, "entry:") {
			continue
		}
		id := strings.TrimPrefix(r.RowID, "entry:")
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		if err := localplayermoderations.ValidateUserID(id); err != nil {
			return err
		}
		val, err := localplayermoderations.ValueForState(r.State)
		if err != nil {
			return errors.New("new entries must be show or hide")
		}
		ent := localplayermoderations.Entry{UserID: id, Value: val}
		newLines = append(newLines, localplayermoderations.Line{Entry: &ent})
	}
	existing.Lines = newLines
	return uc.repo.Write(accountUserID, existing)
}
