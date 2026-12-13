package wailsapp

import (
	"math"
	"testing"

	"vrchat-tweaker/internal/domain/activity"
)

func TestClampEncounterListPage(t *testing.T) {
	t.Parallel()
	maxPage := math.MaxInt / activity.EncounterPageSize
	if clampEncounterListPage(0) != 1 {
		t.Fatal("expected minimum page 1")
	}
	if clampEncounterListPage(maxPage+1) != maxPage {
		t.Fatal("expected clamp to maxPage")
	}
	offset := (clampEncounterListPage(maxPage+1) - 1) * activity.EncounterPageSize
	if offset < 0 {
		t.Fatalf("offset = %d, want non-negative", offset)
	}
}
