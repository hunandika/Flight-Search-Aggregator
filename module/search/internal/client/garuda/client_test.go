package garuda

import (
	"context"
	"testing"

	"bookcabin-flight-search/module/search/entity"
)

func TestProvider_Name(t *testing.T) {
	if New().Name() != "Garuda Indonesia" {
		t.Fatalf("name=%s", New().Name())
	}
}

func TestProvider_Search_CGKDPS(t *testing.T) {
	flights, err := New().Search(context.Background(), entity.SearchCriteria{
		Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(flights) != 2 {
		t.Fatalf("got %d want 2 (GA315 is CGK-SUB)", len(flights))
	}
	for _, f := range flights {
		if f.Departure.Airport != "CGK" || f.Arrival.Airport != "DPS" {
			t.Fatalf("unexpected route %s->%s", f.Departure.Airport, f.Arrival.Airport)
		}
		if f.FlightNumber == "GA315" {
			t.Fatal("GA315 should not match CGK-DPS")
		}
	}
	if flights[0].FlightNumber != "GA400" {
		t.Fatalf("flight_number=%s", flights[0].FlightNumber)
	}
	if flights[0].Price.Amount != 1250000 {
		t.Fatalf("price=%d", flights[0].Price.Amount)
	}
}

func TestProvider_Search_DPSCGK_Return(t *testing.T) {
	flights, err := New().Search(context.Background(), entity.SearchCriteria{
		Origin: "DPS", Destination: "CGK", DepartureDate: "2025-12-20",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(flights) != 2 {
		t.Fatalf("got %d want 2", len(flights))
	}
	for _, f := range flights {
		if f.Departure.Airport != "DPS" || f.Arrival.Airport != "CGK" {
			t.Fatalf("unexpected route %s->%s", f.Departure.Airport, f.Arrival.Airport)
		}
	}
	if flights[0].FlightNumber != "GA401" {
		t.Fatalf("flight_number=%s", flights[0].FlightNumber)
	}
}

func TestProvider_Search_CGKSUB(t *testing.T) {
	flights, err := New().Search(context.Background(), entity.SearchCriteria{
		Origin: "CGK", Destination: "SUB", DepartureDate: "2025-12-15",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(flights) != 1 || flights[0].FlightNumber != "GA315" {
		t.Fatalf("got %+v", flights)
	}
	if flights[0].Arrival.Airport != "SUB" || flights[0].Duration.TotalMinutes != 90 {
		t.Fatalf("%+v", flights[0])
	}
}
