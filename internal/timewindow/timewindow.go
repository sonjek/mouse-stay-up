package timewindow

import (
	"fmt"
	"strings"
	"time"
)

// ValidateTimeWindow returns an error describing the first problem found, or nil if valid.
func ValidateTimeWindow(timeWindow string) error {
	parts := strings.SplitN(timeWindow, "-", 2)
	if len(parts) != 2 {
		return fmt.Errorf("invalid time window format: %q", timeWindow)
	}

	if parts[0] == parts[1] {
		if parts[0] == "00:00" {
			return nil
		}
		return fmt.Errorf("invalid time window (equal boundaries): %q", timeWindow)
	}

	if _, ok := parseTimeToMinutes(parts[0]); !ok {
		return fmt.Errorf("invalid start time: %q", parts[0])
	}

	if _, ok := parseTimeToMinutes(parts[1]); !ok {
		return fmt.Errorf("invalid end time: %q", parts[1])
	}

	return nil
}

// IsInWorkingHours reports whether now falls within timeWindow ("HH:MM-HH:MM"). Invalid windows return false.
func IsInWorkingHours(now time.Time, timeWindow string) bool {
	if err := ValidateTimeWindow(timeWindow); err != nil {
		return false
	}

	parts := strings.SplitN(timeWindow, "-", 2)

	if parts[0] == parts[1] {
		// Only 00:00-00:00 reaches here.
		return true
	}

	start, _ := parseTimeToMinutes(parts[0])
	end, _ := parseTimeToMinutes(parts[1])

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
