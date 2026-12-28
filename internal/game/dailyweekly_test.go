package game

import (
	"testing"
	"time"
)

func TestNextWeekMondayOTime(t *testing.T) {
	cst := time.FixedZone("CST", 8*3600)
	at := func(y int, m time.Month, d, hh, mm, ss int) time.Time {
		return time.Date(y, m, d, hh, mm, ss, 0, cst)
	}
	cases := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		// Boundary week (Dec 27-31 2026 belongs to week 1 of 2027 while the
		// Calendar year stays 2026): Java resolves Monday of week 1 of 2026
		// (2025-12-29) and +7 days -> 2026-01-05 05:00.
		{"sunday boundary", at(2026, 12, 27, 23, 23, 0), at(2026, 1, 5, 5, 0, 0)},
		{"monday boundary", at(2026, 12, 28, 9, 0, 0), at(2026, 1, 5, 5, 0, 0)},
		{"thursday boundary", at(2026, 12, 31, 23, 59, 59), at(2026, 1, 5, 5, 0, 0)},
		// Normal weeks.
		{"sunday before boundary", at(2026, 12, 20, 12, 0, 0), at(2026, 12, 28, 5, 0, 0)},
		{"monday early", at(2026, 12, 21, 3, 0, 0), at(2026, 12, 28, 5, 0, 0)},
		{"friday before boundary", at(2026, 12, 25, 18, 0, 0), at(2026, 12, 28, 5, 0, 0)},
		// Jan 1 2027 (Friday): week starts Dec 27 2026 (week 1 of 2027), year=2027.
		{"new year friday", at(2027, 1, 1, 0, 0, 0), at(2027, 1, 4, 5, 0, 0)},
		// Sunday Jan 3 2027 starts Sunday-start week 2 of 2027: Monday Jan 4 + 7d.
		{"jan sunday", at(2027, 1, 3, 22, 0, 0), at(2027, 1, 11, 5, 0, 0)},
		{"mid year wednesday", at(2027, 6, 2, 10, 0, 0), at(2027, 6, 7, 5, 0, 0)},
	}
	for _, c := range cases {
		if got := nextWeekMondayOTime(c.now); !got.Equal(c.want) {
			t.Errorf("%s: nextWeekMondayOTime(%v) = %v, want %v", c.name, c.now, got, c.want)
		}
	}
}

func TestTheDayOTime(t *testing.T) {
	cst := time.FixedZone("CST", 8*3600)
	at := func(y int, m time.Month, d, hh, mm int) time.Time {
		return time.Date(y, m, d, hh, mm, 0, 0, cst)
	}
	cases := []struct {
		in   time.Time
		want time.Time
	}{
		{at(2026, 12, 28, 3, 0), at(2026, 12, 27, 5, 0)},
		{at(2026, 12, 28, 5, 0), at(2026, 12, 28, 5, 0)},
		{at(2026, 12, 28, 23, 0), at(2026, 12, 28, 5, 0)},
	}
	for _, c := range cases {
		if got := theDayOTime(c.in); !got.Equal(c.want) {
			t.Errorf("theDayOTime(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestSameGameDay(t *testing.T) {
	cst := time.FixedZone("CST", 8*3600)
	at := func(y int, m time.Month, d, hh, mm int) time.Time {
		return time.Date(y, m, d, hh, mm, 0, 0, cst)
	}
	cases := []struct {
		name      string
		lastLogin time.Time
		now       time.Time
		want      bool
	}{
		{"same day", at(2026, 12, 28, 10, 0), at(2026, 12, 28, 20, 0), true},
		{"next day", at(2026, 12, 27, 20, 0), at(2026, 12, 28, 10, 0), false},
		// Java quirk: theDayOTime(lastLogin) label (Dec 27 05:00) is compared
		// with the raw date of now (Dec 28) -> not same day.
		{"pre-5am login next day", at(2026, 12, 28, 3, 0), at(2026, 12, 28, 23, 0), false},
		// Two logins before 5am of Dec 29: theDayOTime is Dec 28 05:00 while
		// now's raw date is Dec 29 -> still "first login".
		{"pre-5am relogin", at(2026, 12, 29, 1, 0), at(2026, 12, 29, 3, 0), false},
	}
	for _, c := range cases {
		if got := sameGameDay(c.lastLogin, c.now); got != c.want {
			t.Errorf("%s: sameGameDay(%v, %v) = %v, want %v", c.name, c.lastLogin, c.now, got, c.want)
		}
	}
}
