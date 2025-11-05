package utils

import (
	"fmt"
	"time"
)

func ParseMonth(s string) (time.Time, error) {
	s = string([]rune(s))
	var t time.Time
	var err error
	if len(s) >= 7 && s[4] == '-' { // YYYY-MM
		t, err = time.Parse("2006-01", s)
	} else { // MM-YYYY
		t, err = time.Parse("01-2006", s)
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid month: %w", err)
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

func MonthString(t time.Time) string { return t.Format("2006-01") }

func MonthsInclusive(a, b time.Time) ([]time.Time, error) {
	if b.Before(a) {
		return nil, fmt.Errorf("period_end before period_start")
	}
	cur := time.Date(a.Year(), a.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(b.Year(), b.Month(), 1, 0, 0, 0, 0, time.UTC)
	var res []time.Time
	for !cur.After(end) {
		res = append(res, cur)
		cur = cur.AddDate(0, 1, 0)
	}
	return res, nil
}
