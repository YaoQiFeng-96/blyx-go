package crossserver

import "time"

const dayResetHour = 5

// theDayOTime ports TimeSetting.theDayOTime (05:00 of the game day).
func theDayOTime(t time.Time) time.Time {
	loc := t.Location()
	y, m, d := t.Date()
	five := time.Date(y, m, d, dayResetHour, 0, 0, 0, loc)
	if t.Before(five) {
		five = five.Add(-24 * time.Hour)
	}
	return five
}

// nextDayOTime ports TimeSetting.nextDayOTime: 05:00 of the next game day.
func nextDayOTime(now time.Time) time.Time {
	five := theDayOTime(now).Add(24 * time.Hour)
	return five
}

// nextWeekMondayOTime returns the next game-week Monday 05:00.
//
// Note: the Java DateTimeUtil.nextWeekMondayZeroMillis helper uses Calendar's
// WEEK_OF_YEAR resolution and returns a past date (Jan 5 of the current year)
// during the last days of December; that made the Java ArenaTimer settle a
// new season every 10 seconds around New Year. We implement the intended date
// (Monday of next week) to avoid the runaway loop.
func nextWeekMondayOTime(now time.Time) time.Time {
	loc := now.Location()
	y, m, d := now.Date()
	zero := time.Date(y, m, d, 0, 0, 0, 0, loc)
	// Monday on/before today (Sunday-start week).
	offset := (int(zero.Weekday()) + 6) % 7 // Mon=0..Sun=6
	thisMonday := zero.AddDate(0, 0, -offset)
	nextMonday := thisMonday.AddDate(0, 0, 7)
	return nextMonday.Add(time.Duration(dayResetHour) * time.Hour)
}
