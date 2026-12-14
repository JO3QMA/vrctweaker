package activity

import (
	"fmt"
	"strings"
	"time"
)

// EncounterFilterFromStayOverlapDates builds filter fields for server-side stay overlap
// against inclusive local calendar days [fromISO, toISO]. Empty strings skip overlap filtering.
func EncounterFilterFromStayOverlapDates(fromISO, toISO string) (overlapFrom, overlapTo *time.Time, err error) {
	fromISO = strings.TrimSpace(fromISO)
	toISO = strings.TrimSpace(toISO)
	if fromISO == "" && toISO == "" {
		return nil, nil, nil
	}
	if fromISO == "" || toISO == "" {
		return nil, nil, fmt.Errorf("encounter date range requires both from and to")
	}
	fromDay, err := ParseLocalDateISO(fromISO)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid encounter range from date: %w", err)
	}
	toDay, err := ParseLocalDateISO(toISO)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid encounter range to date: %w", err)
	}
	if toDay.Before(fromDay) {
		return nil, nil, fmt.Errorf("encounter range end before start")
	}
	end := EndOfLocalCalendarDay(toDay)
	return &fromDay, &end, nil
}
