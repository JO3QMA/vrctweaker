//go:build windows

package usecase

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vrchat-tweaker/internal/domain/localplayermoderations"
	"vrchat-tweaker/internal/infrastructure/filesystem"
)

type stubRunning struct{ running bool }

func (s stubRunning) VRChatRunning() (bool, error) { return s.running, nil }

type stubNames struct {
	m map[string]string
}

func (s stubNames) LookupDisplayName(_ context.Context, id string) string {
	return s.LookupDisplayNames(context.Background(), []string{id})[id]
}

func (s stubNames) LookupDisplayNames(_ context.Context, ids []string) map[string]string {
	out := make(map[string]string, len(ids))
	if s.m == nil {
		return out
	}
	for _, id := range ids {
		if v := s.m[id]; v != "" {
			out[id] = v
		}
	}
	return out
}

func TestLocalPlayerModerationsUseCase_saveAndList(t *testing.T) {
	dir := t.TempDir()
	account := "usr_11111111-2222-3333-4444-555555555555"
	target := "usr_aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	key := target
	padded := key + strings.Repeat(" ", 64-len(key))
	if err := os.WriteFile(
		filepath.Join(dir, account+localplayermoderations.ShowHideFileSuffix),
		[]byte(padded+localplayermoderations.ValueHideAvatar+"\r\n"),
		0o644,
	); err != nil {
		t.Fatal(err)
	}
	repo := filesystem.NewLocalPlayerModerationsRepository(dir)
	uc := &LocalPlayerModerationsUseCase{
		repo:    repo,
		running: stubRunning{},
		names: stubNames{m: map[string]string{
			target: "CachedName",
		}},
		dir: dir,
	}
	ctx := context.Background()
	rows, err := uc.ListEntries(ctx, account)
	if err != nil {
		t.Fatalf("ListEntries: %v", err)
	}
	if len(rows) != 1 || rows[0].DisplayName != "CachedName" || rows[0].State != "hide" {
		t.Fatalf("rows: %+v", rows)
	}
	err = uc.SaveEntries(ctx, account, []LocalPlayerModerationSaveEntry{
		{RowID: rows[0].RowID, VRCUserID: target, State: "show"},
	})
	if err != nil {
		t.Fatalf("SaveEntries: %v", err)
	}
	rows, err = uc.ListEntries(ctx, account)
	if err != nil || rows[0].State != "show" {
		t.Fatalf("after save: %+v err=%v", rows, err)
	}
}
