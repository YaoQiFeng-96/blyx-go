package game

import (
	"testing"
	"time"
)

func TestParseGiftCodeDate(t *testing.T) {
	want := time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local)
	for _, s := range []string{"2024-1-1", "2024-01-01", " 2024-1-1 "} {
		if got := parseGiftCodeDate(s); !got.Equal(want) {
			t.Fatalf("parseGiftCodeDate(%q) = %v, want %v", s, got, want)
		}
	}
	// Java DateTimeUtil.stringToDate returns new Date() for empty/unparsable input.
	for _, s := range []string{"", "not-a-date"} {
		got := parseGiftCodeDate(s)
		if d := time.Since(got); d < 0 || d > time.Minute {
			t.Fatalf("parseGiftCodeDate(%q) = %v, want ~now", s, got)
		}
	}
}
