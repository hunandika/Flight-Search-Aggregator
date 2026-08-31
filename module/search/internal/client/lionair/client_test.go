package lionair

import (
	"context"
	"testing"

	"bookcabin-flight-search/module/search/entity"
)

func TestProvider_Name(t *testing.T) {
	if New().Name() != "Lion Air" {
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
	if f.FlightNumber != "JT740" || f.Airline.Code != "JT" {
		t.Fatalf("%+v", f)
	}
	if f.Departure.Timestamp == 0 || f.Arrival.Timestamp == 0 {
		t.Fatal("timestamps missing (timezone parse)")
	}
	if f.Duration.TotalMinutes != 105 {
		t.Fatalf("duration=%d", f.Duration.TotalMinutes)
	}

	var jt650 *entity.Flight
	for i := range flights {
		if flights[i].FlightNumber == "JT650" {
			jt650 = &flights[i]
			break
		}
	}
	if jt650 == nil {
		t.Fatal("JT650 missing")
	}
	if jt650.Stops != 1 {
		t.Fatalf("JT650 stops=%d", jt650.Stops)
	}
	if jt650.Price.Amount != 780000 {
		t.Fatalf("JT650 price=%d", jt650.Price.Amount)
	}
}
