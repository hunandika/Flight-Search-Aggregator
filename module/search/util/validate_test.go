package util

import (
	"testing"

	"bookcabin-flight-search/module/search/entity"
)

func validFlight() entity.Flight {
	return entity.Flight{
		FlightNumber: "GA412",
		Departure:    entity.LocationTime{Airport: "CGK", Timestamp: 100},
		Arrival:      entity.LocationTime{Airport: "DPS", Timestamp: 200},
		Price:        entity.Price{Amount: 1_000_000},
		Duration:     entity.Duration{TotalMinutes: 105},
	}
}

func TestValidFlight(t *testing.T) {
	if !ValidFlight(validFlight()) {
		t.Fatal("expected valid")
	}

	cases := []struct {
		name string
		mut  func(*entity.Flight)
	}{
		{"empty flight number", func(f *entity.Flight) { f.FlightNumber = "  " }},
		{"empty dep airport", func(f *entity.Flight) { f.Departure.Airport = "" }},
		{"empty arr airport", func(f *entity.Flight) { f.Arrival.Airport = "" }},
		{"arrival not after dep", func(f *entity.Flight) { f.Arrival.Timestamp = 100 }},
		{"non-positive price", func(f *entity.Flight) { f.Price.Amount = 0 }},
		{"non-positive duration", func(f *entity.Flight) { f.Duration.TotalMinutes = 0 }},
	}
	for _, tc := range cases {
		f := validFlight()
		tc.mut(&f)
		if ValidFlight(f) {
			t.Fatalf("%s: expected invalid", tc.name)
		}
	}
}
