package util

import "testing"

func TestParseDateTime_RFC3339(t *testing.T) {
	lt, err := ParseDateTime("2025-12-15T06:00:00+07:00", "Jakarta", "CGK", "")
	if err != nil {
		t.Fatal(err)
	}
	if lt.Airport != "CGK" || lt.City != "Jakarta" {
		t.Fatalf("got %+v", lt)
	}
	if lt.Datetime != "2025-12-15T06:00:00+07:00" {
		t.Fatalf("datetime=%s", lt.Datetime)
	}
	if lt.TzLabel != "WIB" {
		t.Fatalf("tz_label=%s", lt.TzLabel)
	}
	if lt.Timestamp == 0 {
		t.Fatal("expected timestamp")
	}
}

func TestParseDateTime_BatikOffset(t *testing.T) {
	lt, err := ParseDateTime("2025-12-15T07:15:00+0700", "Jakarta", "CGK", "")
	if err != nil {
		t.Fatal(err)
	}
	if !stringsHas(lt.Datetime, "+07:00") {
		t.Fatalf("expected normalized offset, got %s", lt.Datetime)
	}
}

func TestParseDateTime_WithTimezone(t *testing.T) {
	lt, err := ParseDateTime("2025-12-15T05:30:00", "Jakarta", "CGK", "Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	if lt.Timestamp == 0 {
		t.Fatal("expected timestamp")
	}
	if lt.TzLabel != "WIB" {
		t.Fatalf("tz_label=%s", lt.TzLabel)
	}
}

func TestParseDateTime_WITA(t *testing.T) {
	lt, err := ParseDateTime("2025-12-15T08:30:00+08:00", "Denpasar", "DPS", "")
	if err != nil {
		t.Fatal(err)
	}
	if lt.TzLabel != "WITA" {
		t.Fatalf("tz_label=%s", lt.TzLabel)
	}
}

func TestParseTravelTime(t *testing.T) {
	d, err := ParseTravelTime("1h 45m")
	if err != nil {
		t.Fatal(err)
	}
	if d.TotalMinutes != 105 || d.Formatted != "1h 45m" {
		t.Fatalf("%+v", d)
	}
}

func TestDurationFromHours(t *testing.T) {
	d := DurationFromHours(1.67)
	if d.TotalMinutes != 100 {
		t.Fatalf("got %d", d.TotalMinutes)
	}
}

func stringsHas(s, sub string) bool {
	return len(s) >= len(sub) && (s[len(s)-len(sub):] == sub || contains(s, sub))
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
