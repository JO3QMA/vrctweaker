package activity

import (
	"fmt"
	"strings"
	"time"
)

func compareLocalDate(t time.Time, y int, m time.Month, d int, loc *time.Location) int {
	ty, tm, td := t.In(loc).Date()
	if ty != y {
		if ty < y {
			return -1
		}
		return 1
	}
	if tm != m {
		if tm < m {
			return -1
		}
		return 1
	}
	if td != d {
		if td < d {
			return -1
		}
		return 1
	}
	return 0
}

// firstInstantOnOrAfterLocalDate returns the first existing instant in loc whose
// local calendar date is on or after y-m-d. When midnight is skipped by a DST
// gap, this is the first real clock time of that day (for example 01:00).
func firstInstantOnOrAfterLocalDate(y int, m time.Month, d int, loc *time.Location) time.Time {
	prevUTC := time.Date(y, m, d, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
	py, pm, pd := prevUTC.Date()
	endPrev := time.Date(py, pm, pd, 23, 59, 59, 999999999, loc)
	cand := endPrev.Add(time.Nanosecond).In(loc)
	if compareLocalDate(cand, y, m, d, loc) >= 0 {
		return cand
	}

	// Fallback if the previous day's last nanosecond was itself normalized away.
	limit := cand.Add(48 * time.Hour)
	for cand.Before(limit) {
		next := cand.Add(time.Second)
		if compareLocalDate(next, y, m, d, loc) >= 0 {
			lo, hi := cand, next
			for hi.Sub(lo) > time.Nanosecond {
				mid := lo.Add(hi.Sub(lo) / 2)
				if compareLocalDate(mid, y, m, d, loc) >= 0 {
					hi = mid
				} else {
					lo = mid
				}
			}
			if compareLocalDate(hi, y, m, d, loc) >= 0 {
				return hi.In(loc)
			}
			return next.In(loc)
		}
		cand = next
	}
	return cand.In(loc)
}

// StartOfLocalCalendarDay returns the first existing local instant of t's local calendar day.
func StartOfLocalCalendarDay(t time.Time) time.Time {
	loc := time.Local
	y, m, d := t.In(loc).Date()
	return firstInstantOnOrAfterLocalDate(y, m, d, loc)
}

// ParseLocalDateISO parses YYYY-MM-DD as the first existing local instant of that calendar day.
func ParseLocalDateISO(dateISO string) (time.Time, error) {
	dateISO = strings.TrimSpace(dateISO)
	if dateISO == "" {
		return time.Time{}, fmt.Errorf("empty date")
	}
	t, err := time.Parse("2006-01-02", dateISO)
	if err != nil {
		return time.Time{}, err
	}
	return firstInstantOnOrAfterLocalDate(t.Year(), t.Month(), t.Day(), time.Local), nil
}

// LocalDateISO formats t's local calendar date as YYYY-MM-DD.
func LocalDateISO(t time.Time) string {
	lt := t.In(time.Local)
	return fmt.Sprintf("%04d-%02d-%02d", lt.Year(), int(lt.Month()), lt.Day())
}

// EndOfLocalCalendarDay returns the last instant of t's local calendar day (23:59:59.999999999 in time.Local).
func EndOfLocalCalendarDay(t time.Time) time.Time {
	loc := time.Local
	lt := t.In(loc)
	y, m, d := lt.Date()
	return time.Date(y, m, d, 23, 59, 59, 999999999, loc)
}

// StartOfNextLocalCalendarDay returns the first existing local instant of the calendar day after t.
func StartOfNextLocalCalendarDay(t time.Time) time.Time {
	loc := time.Local
	y, m, d := t.In(loc).Date()
	next := time.Date(y, m, d, 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1)
	ny, nm, nd := next.Date()
	return firstInstantOnOrAfterLocalDate(ny, nm, nd, loc)
}

// SameLocalCalendarDay reports whether a and b fall on the same calendar date in time.Local.
func SameLocalCalendarDay(a, b time.Time) bool {
	ay, am, ad := a.In(time.Local).Date()
	by, bm, bd := b.In(time.Local).Date()
	return ay == by && am == bm && ad == bd
}
