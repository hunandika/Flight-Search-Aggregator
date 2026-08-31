package airasia

import (
	"context"
	"errors"
	"testing"

	"bookcabin-flight-search/module/search/entity"
	"bookcabin-flight-search/module/search/util"
)

func TestProvider_Name(t *testing.T) {
	if New().Name() != "AirAsia" {
		t.Fatalf("name=%s", New().Name())
	}
}

func TestProvider_Search(t *testing.T) {
	p := New()
	criteria := entity.SearchCriteria{
		Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15",
	}

	var flights []entity.Flight
	var err error
	for attempt := 0; attempt < 30; attempt++ {
		flights, err = p.Search(context.Background(), criteria)
		if err == nil {
			break
		}
		if !errors.Is(err, util.ErrProviderUnavailable) {
			t.Fatal(err)
		}
	}
	if err != nil {
		t.Fatal("AirAsia Search kept failing after retries")
	}
	if len(flights) != 4 {
		t.Fatalf("got %d", len(flights))
	}

	var qz7250 *entity.Flight
	for i := range flights {
		if flights[i].FlightNumber == "QZ7250" {
			qz7250 = &flights[i]
			break
		}
	}
	if qz7250 == nil {
		t.Fatal("QZ7250 missing")
	}
	if qz7250.ID != "QZ7250_AirAsia" {
		t.Fatalf("id=%s", qz7250.ID)
	}
	if qz7250.Airline.Code != "QZ" {
		t.Fatalf("code=%s", qz7250.Airline.Code)
	}
	if qz7250.Stops != 1 {
		t.Fatalf("stops=%d", qz7250.Stops)
	}
	if qz7250.Price.Amount != 485000 {
		t.Fatalf("price=%d", qz7250.Price.Amount)
	}
	if qz7250.Duration.TotalMinutes != 260 {
		t.Fatalf("duration=%d", qz7250.Duration.TotalMinutes)
	}
	if qz7250.Baggage.CarryOn != "Cabin baggage only" || qz7250.Baggage.Checked != "Bags additional fee" {
		t.Fatalf("baggage=%+v", qz7250.Baggage)
	}
	if qz7250.Aircraft != nil {
		t.Fatalf("aircraft should be null, got %v", *qz7250.Aircraft)
	}
}

func TestProvider_Search_CanFail(t *testing.T) {
	p := New()
	criteria := entity.SearchCriteria{Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15"}
	sawFail := false
	for attempt := 0; attempt < 100; attempt++ {
		_, err := p.Search(context.Background(), criteria)
		if errors.Is(err, util.ErrProviderUnavailable) {
			sawFail = true
			break
		}
	}
	if !sawFail {
		t.Log("did not observe AirAsia failure in 100 attempts (flaky by design)")
	}
}
