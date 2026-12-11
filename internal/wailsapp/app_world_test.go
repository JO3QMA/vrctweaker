package wailsapp

import (
	"errors"
	"testing"
	"time"

	"vrchat-tweaker/internal/domain/activity"
	"vrchat-tweaker/internal/usecase"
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

func TestApplyWorldDetailMetadata_errorSetsUnavailable(t *testing.T) {
	dto := WorldDetailDTO{WorldID: "wrld_x", Tags: []string{}}
	applyWorldDetailMetadata(&dto, usecase.WorldMetadataBundle{}, errors.New("db"))
	if dto.MetadataStatus != string(usecase.WorldMetadataStatusUnavailable) {
		t.Fatalf("status %q", dto.MetadataStatus)
	}
	if dto.DisplayName != "" {
		t.Fatalf("display should stay empty on metadata error")
	}
}

func TestApplyWorldDetailMetadata_success(t *testing.T) {
	dto := WorldDetailDTO{WorldID: "wrld_x", Tags: []string{}}
	ts := time.Date(2025, 1, 2, 3, 0, 0, 0, time.UTC)
	applyWorldDetailMetadata(&dto, usecase.WorldMetadataBundle{
		DisplayName:   "Name",
		Description:   "Desc",
		Tags:          []string{"a"},
		Status:        usecase.WorldMetadataStatusOK,
		LastVisitedAt: &ts,
	}, nil)
	if dto.MetadataStatus != string(usecase.WorldMetadataStatusOK) || dto.DisplayName != "Name" {
		t.Fatalf("dto: %+v", dto)
	}
	if dto.LastVisitedAt != formatRFC3339(ts) {
		t.Fatalf("last visited %q", dto.LastVisitedAt)
	}
}
