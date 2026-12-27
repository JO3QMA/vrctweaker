package activity

import (
	"testing"
	"time"
)

func TestParseLocalDateISO(t *testing.T) {
	got, err := ParseLocalDateISO("2024-06-15")
	if err != nil {
		t.Fatal(err)
	}
	want := StartOfLocalCalendarDay(time.Date(2024, 6, 15, 18, 30, 0, 0, time.Local))
	if !got.Equal(want) {
		t.Fatalf("ParseLocalDateISO = %v, want %v", got, want)
	}
	_, err = ParseLocalDateISO("not-a-date")
	if err == nil {
		t.Fatal("expected error for invalid date")
	}
}

func TestEndOfLocalCalendarDay(t *testing.T) {
	tm := time.Date(2024, 3, 19, 10, 30, 45, 123456789, time.Local)
	got := EndOfLocalCalendarDay(tm)
	if got.Hour() != 23 || got.Minute() != 59 || got.Second() != 59 || got.Nanosecond() != 999999999 {
		t.Errorf("EndOfLocalCalendarDay = %v, want last ns of local day", got)
	}
	y, m, d := got.In(time.Local).Date()
	if y != 2024 || m != time.March || d != 19 {
		t.Errorf("date = %v-%v-%v, want 2024-03-19 in Local", y, m, d)
	}
}

func TestStartOfNextLocalCalendarDay(t *testing.T) {
	tm := time.Date(2024, 3, 19, 23, 59, 59, 999999999, time.Local)
	got := StartOfNextLocalCalendarDay(tm)
	y, m, d := got.In(time.Local).Date()
	if y != 2024 || m != time.March || d != 20 {
		t.Errorf("StartOfNextLocalCalendarDay = %v (date %v-%v-%v), want 2024-03-20 00:00 local", got, y, m, d)
	}
	if got.Hour() != 0 || got.Minute() != 0 || got.Second() != 0 || got.Nanosecond() != 0 {
		t.Errorf("StartOfNextLocalCalendarDay not midnight: %v", got)
	}
}

func TestSameLocalCalendarDay(t *testing.T) {
	a := time.Date(2024, 3, 19, 23, 0, 0, 0, time.Local)
	b := time.Date(2024, 3, 19, 1, 0, 0, 0, time.Local)
	if !SameLocalCalendarDay(a, b) {
		t.Error("same day expected")
	}
	c := time.Date(2024, 3, 20, 0, 0, 0, 0, time.Local)
	if SameLocalCalendarDay(a, c) {
		t.Error("different days must not match")
	}
}

func loadDSTLocation(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("LoadLocation(%q): %v (need real tzdata, not a fixed zone)", name, err)
	}
	return loc
}

func withTimeLocal(t *testing.T, loc *time.Location) {
	t.Helper()
	orig := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = orig })
}

func TestStartOfLocalCalendarDay_HavanaSkippedMidnight(t *testing.T) {
	havana := loadDSTLocation(t, "America/Havana")
	withTimeLocal(t, havana)

	afternoon := time.Date(2025, 3, 9, 15, 0, 0, 0, havana)
	got := StartOfLocalCalendarDay(afternoon)
	want := time.Date(2025, 3, 9, 1, 0, 0, 0, havana)
	if !got.Equal(want) {
		t.Fatalf("StartOfLocalCalendarDay(DST morning day) = %v, want first existing instant %v", got, want)
	}
	if LocalDateISO(got) != "2025-03-09" {
		t.Fatalf("LocalDateISO(start) = %s, want 2025-03-09", LocalDateISO(got))
	}
}

func TestStartOfNextLocalCalendarDay_DSTBoundaries(t *testing.T) {
	havana := loadDSTLocation(t, "America/Havana")
	santiago := loadDSTLocation(t, "America/Santiago")
	newYork := loadDSTLocation(t, "America/New_York")

	cases := []struct {
		name string
		loc  *time.Location
		cur  time.Time
		want time.Time
	}{
		{
			name: "Havana normal day",
			loc:  havana,
			cur:  time.Date(2025, 3, 7, 22, 0, 0, 0, havana),
			want: time.Date(2025, 3, 8, 0, 0, 0, 0, havana),
		},
		{
			name: "Havana spring skipped midnight",
			loc:  havana,
			cur:  time.Date(2025, 3, 8, 22, 0, 0, 0, havana),
			want: time.Date(2025, 3, 9, 1, 0, 0, 0, havana),
		},
		{
			name: "Havana spring day itself advances to next midnight",
			loc:  havana,
			cur:  time.Date(2025, 3, 9, 2, 0, 0, 0, havana),
			want: time.Date(2025, 3, 10, 0, 0, 0, 0, havana),
		},
		{
			name: "Havana fall 25h day",
			loc:  havana,
			cur:  time.Date(2025, 11, 1, 22, 0, 0, 0, havana),
			want: time.Date(2025, 11, 2, 0, 0, 0, 0, havana),
		},
		{
			name: "Havana after fall day",
			loc:  havana,
			cur:  time.Date(2025, 11, 2, 2, 0, 0, 0, havana),
			want: time.Date(2025, 11, 3, 0, 0, 0, 0, havana),
		},
		{
			name: "Santiago spring skipped midnight",
			loc:  santiago,
			cur:  time.Date(2025, 9, 6, 22, 0, 0, 0, santiago),
			want: time.Date(2025, 9, 7, 1, 0, 0, 0, santiago),
		},
		{
			name: "New York spring midnight exists",
			loc:  newYork,
			cur:  time.Date(2025, 3, 8, 22, 0, 0, 0, newYork),
			want: time.Date(2025, 3, 9, 0, 0, 0, 0, newYork),
		},
		{
			name: "New York fall 25h day",
			loc:  newYork,
			cur:  time.Date(2025, 11, 1, 22, 0, 0, 0, newYork),
			want: time.Date(2025, 11, 2, 0, 0, 0, 0, newYork),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withTimeLocal(t, tc.loc)
			got := StartOfNextLocalCalendarDay(tc.cur)
			if !got.Equal(tc.want) {
				t.Fatalf("StartOfNextLocalCalendarDay(%v) = %v, want %v", tc.cur, got, tc.want)
			}
			if !got.After(tc.cur) {
				t.Fatalf("next boundary %v must be after cursor %v", got, tc.cur)
			}
			if LocalDateISO(got) == LocalDateISO(tc.cur) {
				t.Fatalf("next boundary stayed on same local date %s", LocalDateISO(got))
			}
		})
	}
}

func TestParseLocalDateISO_HavanaSkippedMidnight(t *testing.T) {
	havana := loadDSTLocation(t, "America/Havana")
	withTimeLocal(t, havana)

	got, err := ParseLocalDateISO("2025-03-09")
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2025, 3, 9, 1, 0, 0, 0, havana)
	if !got.Equal(want) {
		t.Fatalf("ParseLocalDateISO(DST day) = %v, want %v", got, want)
	}
}

func TestEndOfLocalCalendarDay_HavanaDSTDays(t *testing.T) {
	havana := loadDSTLocation(t, "America/Havana")
	withTimeLocal(t, havana)

	spring := time.Date(2025, 3, 9, 15, 0, 0, 0, havana)
	endSpring := EndOfLocalCalendarDay(spring)
	if LocalDateISO(endSpring) != "2025-03-09" || endSpring.Hour() != 23 || endSpring.Minute() != 59 {
		t.Fatalf("spring EndOfLocalCalendarDay = %v", endSpring)
	}
	next := StartOfNextLocalCalendarDay(spring)
	if !next.Equal(endSpring.Add(time.Nanosecond)) {
		t.Fatalf("next after spring end = %v, want %v", next, endSpring.Add(time.Nanosecond))
	}

	fall := time.Date(2025, 11, 2, 15, 0, 0, 0, havana)
	endFall := EndOfLocalCalendarDay(fall)
	if LocalDateISO(endFall) != "2025-11-02" || endFall.Hour() != 23 {
		t.Fatalf("fall EndOfLocalCalendarDay = %v", endFall)
	}
	if got := StartOfNextLocalCalendarDay(fall); !got.After(endFall) {
		t.Fatalf("fall next %v must be after end %v", got, endFall)
	}
}
