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

func TestLocalPlayerModerationsUseCase_emptyFileReturnsEmptySlice(t *testing.T) {
	dir := t.TempDir()
	account := "usr_11111111-2222-3333-4444-555555555555"
	if err := os.WriteFile(
		filepath.Join(dir, account+localplayermoderations.ShowHideFileSuffix),
		nil,
		0o644,
	); err != nil {
		t.Fatal(err)
	}
	repo := filesystem.NewLocalPlayerModerationsRepository(dir)
	uc := &LocalPlayerModerationsUseCase{repo: repo, dir: dir}
	rows, err := uc.ListEntries(context.Background(), account)
	if err != nil {
		t.Fatalf("ListEntries: %v", err)
	}
	if rows == nil || len(rows) != 0 {
		t.Fatalf("want empty non-nil slice, got %#v", rows)
	}
}

func TestLocalPlayerModerationsUseCase_saveRejectsDuplicateUserID(t *testing.T) {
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
	uc := &LocalPlayerModerationsUseCase{repo: repo, dir: dir}
	ctx := context.Background()
	rows, err := uc.ListEntries(ctx, account)
	if err != nil || len(rows) != 1 {
		t.Fatalf("ListEntries: %+v err=%v", rows, err)
	}
	err = uc.SaveEntries(ctx, account, []LocalPlayerModerationSaveEntry{
		{RowID: rows[0].RowID, VRCUserID: target, State: "hide", Omit: false},
		{RowID: "entry:new:1", VRCUserID: target, State: "show", Omit: false},
	})
	if err == nil {
		t.Fatal("expected duplicate user id error")
	}
}

func TestValidateEntryUpdate_requiresVRCUserID(t *testing.T) {
	err := validateEntryUpdate("usr_11111111-2222-3333-4444-555555555555", LocalPlayerModerationSaveEntry{
		RowID: "entry:0",
		State: "show",
	})
	if err == nil {
		t.Fatal("expected missing vrc user id")
	}
}

func TestLocalPlayerModerationsUseCase_saveRejectsInvalidState(t *testing.T) {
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
	uc := &LocalPlayerModerationsUseCase{repo: repo, dir: dir}
	ctx := context.Background()
	rows, err := uc.ListEntries(ctx, account)
	if err != nil || len(rows) != 1 {
		t.Fatalf("ListEntries: %+v err=%v", rows, err)
	}
	err = uc.SaveEntries(ctx, account, []LocalPlayerModerationSaveEntry{
		{RowID: rows[0].RowID, VRCUserID: target, State: "bogus"},
	})
	if err == nil {
		t.Fatal("expected invalid entry state")
	}
}
