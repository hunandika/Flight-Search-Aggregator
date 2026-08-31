package util

import (
	"fmt"
	"strings"
	"time"

	"bookcabin-flight-search/module/search/entity"
)

// ParseDateTime parses provider datetime strings into a LocationTime.
// Supports RFC3339 (+07:00), Batik-style (+0700), and naive datetime + IANA zone.
func ParseDateTime(raw, city, airport, tz string) (entity.LocationTime, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return entity.LocationTime{}, fmt.Errorf("empty datetime")
	}

	var t time.Time
	var err error

	if tz != "" {
		loc, locErr := time.LoadLocation(tz)
		if locErr != nil {
			return entity.LocationTime{}, locErr
		}
		t, err = time.ParseInLocation("2006-01-02T15:04:05", raw, loc)
		if err != nil {
			t, err = time.ParseInLocation(time.RFC3339, raw, loc)
		}
	} else {
		t, err = time.Parse(time.RFC3339, raw)
		if err != nil {
			// Batik: 2025-12-15T07:15:00+0700
			t, err = time.Parse("2006-01-02T15:04:05-0700", raw)
		}
	}
	if err != nil {
		return entity.LocationTime{}, fmt.Errorf("parse datetime %q: %w", raw, err)
	}

	return entity.LocationTime{
		Airport:   airport,
		City:      city,
		Datetime:  t.Format(time.RFC3339),
		TzLabel:   tzLabel(t),
		Timestamp: t.Unix(),
	}, nil
}

// tzLabel maps the clock's UTC offset to an Indonesian civil abbrev.
// Zone() returns offset in seconds east of UTC (e.g. +07:00 → 25200).
// Divide by 3600 (seconds per hour) to get whole hours: 7→WIB, 8→WITA, 9→WIT.
func tzLabel(t time.Time) string {
	_, sec := t.Zone()
	switch sec / 3600 {
	case 7:
		return "WIB"
	case 8:
		return "WITA"
	case 9:
		return "WIT"
	default:
		return ""
	}
}

// ClockMinutes returns minutes since midnight from an RFC3339 datetime string.
func ClockMinutes(datetime string) (int, error) {
	t, err := time.Parse(time.RFC3339, datetime)
	if err != nil {
		return 0, err
	}
	return t.Hour()*60 + t.Minute(), nil
}

// ParseClockHM parses "HH:MM" into minutes since midnight.
func ParseClockHM(s string) (int, error) {
	t, err := time.Parse("15:04", strings.TrimSpace(s))
	if err != nil {
		return 0, err
	}
	return t.Hour()*60 + t.Minute(), nil
}
