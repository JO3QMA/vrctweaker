package usecase

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"vrchat-tweaker/internal/domain/localplayermoderations"
	"vrchat-tweaker/internal/infrastructure/filesystem"
	"vrchat-tweaker/internal/platform/paths"
)

// LookupDisplayNamesFunc returns cached display names for VRChat user ids.
// Cache misses and lookup failures yield empty strings/maps (no error to callers, no API refresh).
type LookupDisplayNamesFunc func(ctx context.Context, vrcUserIDs []string) map[string]string

// LocalPlayerModerationsUseCase manages show/hide avatar vrcset files.
type LocalPlayerModerationsUseCase struct {
	repo    *filesystem.LocalPlayerModerationsRepository
	running VRChatRunningChecker
	names   LookupDisplayNamesFunc
	dir     string
}

// NewLocalPlayerModerationsUseCase constructs the use case.
func NewLocalPlayerModerationsUseCase(running VRChatRunningChecker, names LookupDisplayNamesFunc) (*LocalPlayerModerationsUseCase, error) {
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
	return nonNilModerationEntries(uc.fileToEntries(ctx, f)), nil
}

func nonNilModerationEntries(rows []LocalPlayerModerationEntry) []LocalPlayerModerationEntry {
	if rows == nil {
		return []LocalPlayerModerationEntry{}
	}
	return rows
}

func entryRowID(lineIndex int) string {
	return fmt.Sprintf("entry:%d", lineIndex)
}

func rawRowID(lineIndex int) string {
	return fmt.Sprintf("raw:%d", lineIndex)
}

func (uc *LocalPlayerModerationsUseCase) fileToEntries(ctx context.Context, f *localplayermoderations.File) []LocalPlayerModerationEntry {
	var ids []string
	for _, ln := range f.Lines {
		if ln.Entry != nil {
			ids = append(ids, ln.Entry.UserID)
		}
	}
	namesByID := map[string]string{}
	if uc.names != nil && len(ids) > 0 {
		if got := uc.names(ctx, ids); got != nil {
			namesByID = got
		}
	}
	out := make([]LocalPlayerModerationEntry, 0, len(f.Lines))
	for i, ln := range f.Lines {
		switch {
		case ln.Entry != nil:
			e := ln.Entry
			row := LocalPlayerModerationEntry{
				RowID:     entryRowID(i),
				VRCUserID: e.UserID,
				State:     localplayermoderations.StateKind(e.Value),
				RawValue:  e.Value,
			}
			if name := namesByID[e.UserID]; name != "" {
				row.DisplayName = name
			}
			out = append(out, row)
		case ln.Raw != nil:
			out = append(out, LocalPlayerModerationEntry{
				RowID:    rawRowID(i),
				State:    "unknown",
				IsOpaque: true,
			})
		}
	}
	return out
}

func isNewEntryRowID(rowID string) bool {
	return strings.HasPrefix(rowID, "entry:new:")
}

func entryUserIDFromSaveRow(r LocalPlayerModerationSaveEntry) (string, error) {
	id := strings.TrimSpace(r.VRCUserID)
	if id != "" {
		return id, nil
	}
	if strings.HasPrefix(r.RowID, "entry:") && !isNewEntryRowID(r.RowID) {
		suffix := strings.TrimPrefix(r.RowID, "entry:")
		if idx, err := strconv.Atoi(suffix); err == nil && strconv.Itoa(idx) == suffix {
			return "", errors.New("missing vrc user id")
		}
	}
	if isNewEntryRowID(r.RowID) {
		return "", errors.New("missing vrc user id")
	}
	return strings.TrimPrefix(r.RowID, "entry:"), nil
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
			id := rawRowID(i)
			upd, ok := byRow[id]
			if ok && upd.Omit {
				continue
			}
			newLines = append(newLines, ln)
		case ln.Entry != nil:
			id := entryRowID(i)
			upd, ok := byRow[id]
			if ok && upd.Omit {
				continue
			}
			if ok {
				if err := validateEntryUpdate(ln.Entry.UserID, upd); err != nil {
					return err
				}
				switch upd.State {
				case "hide", "show":
					val, err := localplayermoderations.ValueForState(upd.State)
					if err != nil {
						return err
					}
					cp := *ln.Entry
					cp.Value = val
					newLines = append(newLines, localplayermoderations.Line{
						Entry:  &cp,
						Ending: append([]byte(nil), ln.Ending...),
					})
				case "unknown":
					raw := strings.TrimSpace(upd.RawValue)
					if raw == "" {
						return errors.New("invalid entry state")
					}
					if err := localplayermoderations.ValidateRawValue(raw); err != nil {
						return err
					}
					cp := *ln.Entry
					cp.Value = raw
					newLines = append(newLines, localplayermoderations.Line{
						Entry:  &cp,
						Ending: append([]byte(nil), ln.Ending...),
					})
				default:
					return errors.New("invalid entry state")
				}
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
		if !isNewEntryRowID(r.RowID) {
			continue
		}
		id, err := entryUserIDFromSaveRow(r)
		if err != nil {
			return err
		}
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			return fmt.Errorf("duplicate user id")
		}
		if validateErr := localplayermoderations.ValidateUserID(id); validateErr != nil {
			return validateErr
		}
		val, err := localplayermoderations.ValueForState(r.State)
		if err != nil {
			return errors.New("new entries must be show or hide")
		}
		ent := localplayermoderations.Entry{UserID: id, Value: val}
		newLines = append(newLines, localplayermoderations.Line{Entry: &ent})
		seen[id] = struct{}{}
	}
	if err := assertUniqueEntryUserIDs(newLines); err != nil {
		return err
	}
	existing.Lines = newLines
	return uc.repo.Write(accountUserID, existing)
}

func assertUniqueEntryUserIDs(lines []localplayermoderations.Line) error {
	seen := map[string]struct{}{}
	for _, ln := range lines {
		if ln.Entry == nil {
			continue
		}
		id := ln.Entry.UserID
		if _, ok := seen[id]; ok {
			return fmt.Errorf("duplicate user id")
		}
		seen[id] = struct{}{}
	}
	return nil
}

func validateEntryUpdate(existingUserID string, upd LocalPlayerModerationSaveEntry) error {
	id := strings.TrimSpace(upd.VRCUserID)
	if id == "" {
		return errors.New("missing vrc user id")
	}
	if id != existingUserID {
		return fmt.Errorf("row id mismatch")
	}
	if strings.HasPrefix(upd.RowID, "entry:") && !isNewEntryRowID(upd.RowID) {
		suffix := strings.TrimPrefix(upd.RowID, "entry:")
		if idx, err := strconv.Atoi(suffix); err == nil && strconv.Itoa(idx) == suffix {
			return nil
		}
		if strings.TrimPrefix(upd.RowID, "entry:") != existingUserID {
			return fmt.Errorf("row id mismatch")
		}
	}
	return nil
}
