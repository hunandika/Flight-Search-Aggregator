package batikair

import (
	"context"
	"strings"
	"testing"

	"bookcabin-flight-search/module/search/entity"
)

func TestProvider_Name(t *testing.T) {
	if New().Name() != "Batik Air" {
		t.Fatalf("name=%s", New().Name())
	}
}

func TestProvider_Search(t *testing.T) {
	flights, err := New().Search(context.Background(), entity.SearchCriteria{
		Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(flights) != 3 {
		t.Fatalf("got %d", len(flights))
	}

	f := flights[0]
	if f.FlightNumber != "ID6514" || f.Airline.Code != "ID" {
		t.Fatalf("%+v", f)
	}
	if f.Price.Amount != 1100000 {
		t.Fatalf("price=%d", f.Price.Amount)
	}
	if f.Duration.TotalMinutes != 105 {
		t.Fatalf("duration=%d", f.Duration.TotalMinutes)
	}
	if !strings.Contains(f.Departure.Datetime, "+07:00") {
		t.Fatalf("departure datetime not normalized: %s", f.Departure.Datetime)
	}

	var connecting *entity.Flight
	for i := range flights {
		if flights[i].FlightNumber == "ID7042" {
			connecting = &flights[i]
			break
		}
	}
	if connecting == nil {
		t.Fatal("ID7042 missing")
	}
	if connecting.Stops != 1 {
		t.Fatalf("stops=%d", connecting.Stops)
	}
	if connecting.Duration.TotalMinutes != 185 {
		t.Fatalf("duration=%d want 185 (3h 5m)", connecting.Duration.TotalMinutes)
	}
}
