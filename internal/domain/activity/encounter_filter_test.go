package activity

import (
	"testing"
	"time"
)

func TestEncounterFilterFromStayOverlapDates_emptySkips(t *testing.T) {
	from, to, err := EncounterFilterFromStayOverlapDates("", "")
	if err != nil {
		t.Fatal(err)
	}
	if from != nil || to != nil {
		t.Fatalf("want nil bounds, got %v %v", from, to)
	}
}

func TestEncounterFilterFromStayOverlapDates_inclusiveEndOfDay(t *testing.T) {
	from, to, err := EncounterFilterFromStayOverlapDates("2024-06-01", "2024-06-03")
	if err != nil {
		t.Fatal(err)
	}
	if from == nil {
		t.Fatal("expected from bound")
	}
	if to == nil {
		t.Fatal("expected to bound")
	}
	if !from.Equal(StartOfLocalCalendarDay(time.Date(2024, 6, 1, 15, 0, 0, 0, time.Local))) {
		t.Fatalf("from = %v", from)
	}
	wantEnd := EndOfLocalCalendarDay(time.Date(2024, 6, 3, 8, 0, 0, 0, time.Local))
	if !to.Equal(wantEnd) {
		t.Fatalf("to = %v, want %v", to, wantEnd)
	}
}

func TestEncounterFilterFromStayOverlapDates_rejectsPartial(t *testing.T) {
	_, _, err := EncounterFilterFromStayOverlapDates("2024-06-01", "")
	if err == nil {
		t.Fatal("expected error for partial range")
	}
}

func TestEncounterFilterFromStayOverlapDates_rejectsInverted(t *testing.T) {
	_, _, err := EncounterFilterFromStayOverlapDates("2024-06-05", "2024-06-01")
	if err == nil {
		t.Fatal("expected error for inverted range")
	}
}
