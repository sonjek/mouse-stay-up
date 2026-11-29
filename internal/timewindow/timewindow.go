package timewindow

import (
	"log"
	"strings"
	"time"
)

// IsInWorkingHours reports whether now falls within the given time window
// (format "HH:MM-HH:MM").
//
// A window with start == end is treated as "all day" only when both
// boundaries are "00:00". Any other equal-boundary window is invalid.
// A window whose start is later than its end (e.g. "22:00-06:00") wraps
// midnight and matches times >= start or < end.
func IsInWorkingHours(now time.Time, timeWindow string) bool {
	parts := strings.SplitN(timeWindow, "-", 2)
	if len(parts) != 2 {
		log.Printf("timewindow: invalid time window format: %q", timeWindow)
		return false
	}

	if parts[0] == parts[1] {
		if parts[0] == "00:00" {
			return true
		}
		log.Printf("timewindow: invalid time window (equal boundaries): %q", timeWindow)
		return false
	}

	start, ok := parseTimeToMinutes(parts[0])
	if !ok {
		log.Printf("timewindow: invalid start time: %q", parts[0])
		return false
	}

	end, ok := parseTimeToMinutes(parts[1])
	if !ok {
		log.Printf("timewindow: invalid end time: %q", parts[1])
		return false
	}

	minutes := minutesSinceMidnight(now)
	if start < end {
		return minutes >= start && minutes < end
	}
	// Window wraps midnight (e.g. "22:00-06:00").
	return minutes >= start || minutes < end
}

// minutesSinceMidnight returns the number of minutes elapsed since midnight
// for the given time.
func minutesSinceMidnight(t time.Time) int {
	return t.Hour()*60 + t.Minute()
}

// parseTimeToMinutes parses "HH:MM" and returns minutes since midnight.
func parseTimeToMinutes(s string) (int, bool) {
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, false
	}
	return minutesSinceMidnight(t), true
}
