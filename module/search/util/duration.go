package util

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"bookcabin-flight-search/module/search/entity"
)

var travelTimeRe = regexp.MustCompile(`(?i)^(?:(\d+)\s*h)?\s*(?:(\d+)\s*m)?$`)

// FormatDuration formats minutes as "Xh Ym" (or "Ym" / "Xh").
func FormatDuration(minutes int) string {
	if minutes < 0 {
		minutes = 0
	}
	h := minutes / 60
	m := minutes % 60
	switch {
	case h > 0 && m > 0:
		return fmt.Sprintf("%dh %dm", h, m)
	case h > 0:
		return fmt.Sprintf("%dh", h)
	default:
		return fmt.Sprintf("%dm", m)
	}
}

// DurationFromMinutes builds a Duration from an integer minute count.
func DurationFromMinutes(minutes int) entity.Duration {
	return entity.Duration{
		TotalMinutes: minutes,
		Formatted:    FormatDuration(minutes),
	}
}

// DurationFromHours builds a Duration from a float hour value (AirAsia).
func DurationFromHours(hours float64) entity.Duration {
	minutes := int(hours*60 + 0.5)
	return DurationFromMinutes(minutes)
}

// ParseTravelTime parses strings like "1h 45m", "3h 5m", "55m".
func ParseTravelTime(s string) (entity.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return entity.Duration{}, fmt.Errorf("empty travel time")
	}
	m := travelTimeRe.FindStringSubmatch(s)
	if m == nil {
		return entity.Duration{}, fmt.Errorf("invalid travel time %q", s)
	}
	hours, mins := 0, 0
	if m[1] != "" {
		hours, _ = strconv.Atoi(m[1])
	}
	if m[2] != "" {
		mins, _ = strconv.Atoi(m[2])
	}
	if hours == 0 && mins == 0 && s != "0m" && s != "0h" {
		return entity.Duration{}, fmt.Errorf("invalid travel time %q", s)
	}
	return DurationFromMinutes(hours*60 + mins), nil
}

// DurationBetweenTimestamps derives duration from unix timestamps (seconds).
func DurationBetweenTimestamps(dep, arr int64) entity.Duration {
	mins := int((arr - dep) / 60)
	if mins < 0 {
		mins = 0
	}
	return DurationFromMinutes(mins)
}
