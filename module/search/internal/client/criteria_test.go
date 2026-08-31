package client

import (
	"testing"

	"bookcabin-flight-search/module/search/entity"
)

func TestMatchesCriteria(t *testing.T) {
	c := entity.SearchCriteria{
		Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15",
		Passengers: 1,
	}

	if !MatchesCriteria(c, "CGK", "DPS", "2025-12-15T06:00:00+07:00", 10) {
		t.Fatal("expected match RFC3339")
	}
	if !MatchesCriteria(c, "CGK", "DPS", "2025-12-15T07:15:00+0700", 10) {
		t.Fatal("expected match Batik offset")
	}
	if !MatchesCriteria(c, "CGK", "DPS", "2025-12-15T05:30:00", 10) {
		t.Fatal("expected match Lion naive")
	}
	if MatchesCriteria(c, "CGK", "SUB", "2025-12-15T14:00:00+07:00", 10) {
		t.Fatal("dest mismatch")
	}
	if MatchesCriteria(c, "CGK", "DPS", "2025-12-16T06:00:00+07:00", 10) {
		t.Fatal("date mismatch")
	}
	if MatchesCriteria(c, "CGK", "DPS", "2025-12-15T06:00:00+07:00", 0) {
		t.Fatal("seats < passengers")
	}
}

func TestFilterByCabin(t *testing.T) {
	flights := []entity.Flight{
		{CabinClass: entity.CabinEconomy},
		{CabinClass: entity.CabinBusiness},
	}
	got := FilterByCabin(flights, entity.CabinEconomy)
	if len(got) != 1 || got[0].CabinClass != entity.CabinEconomy {
		t.Fatalf("got %+v", got)
	}
	if len(FilterByCabin(flights, "")) != 2 {
		t.Fatal("empty cabin should keep all")
	}
}
