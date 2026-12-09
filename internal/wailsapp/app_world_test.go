package wailsapp

import (
	"testing"
	"time"

	"vrchat-tweaker/internal/domain/activity"
)

func TestWorldDetailLastVisitedAt_prefersApiValue(t *testing.T) {
	t0 := time.Date(2025, 6, 2, 10, 0, 0, 0, time.UTC)
	got := worldDetailLastVisitedAt("2025-06-01T09:00:00Z", []*activity.PlaySession{
		{StartTime: t0},
	})
	if got != "2025-06-01T09:00:00Z" {
		t.Fatalf("got %q", got)
	}
}

func TestWorldDetailLastVisitedAt_fromNewestVisit(t *testing.T) {
	t0 := time.Date(2025, 6, 2, 10, 0, 0, 0, time.UTC)
	got := worldDetailLastVisitedAt("", []*activity.PlaySession{
		{StartTime: t0},
	})
	want := formatRFC3339(t0)
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestWorldDetailLastVisitedAt_emptyWithoutVisits(t *testing.T) {
	if got := worldDetailLastVisitedAt("", nil); got != "" {
		t.Fatalf("got %q", got)
	}
}
