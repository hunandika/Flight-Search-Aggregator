package util

import (
	"testing"

	"bookcabin-flight-search/module/search/entity"
)

func flight(price int64, stops, minutes int) entity.Flight {
	return entity.Flight{
		Price:    entity.Price{Amount: price},
		Stops:    stops,
		Duration: entity.Duration{TotalMinutes: minutes},
	}
}

func TestBestValueScore(t *testing.T) {
	tests := []struct {
		name  string
		f     entity.Flight
		score int64
	}{
		{
			name:  "direct mock-like",
			f:     flight(595_000, 0, 100),
			score: 1_095_000,
		},
		{
			name:  "connecting mock-like",
			f:     flight(485_000, 1, 260),
			score: 1_985_000,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BestValueScore(tt.f); got != tt.score {
				t.Fatalf("BestValueScore() = %d, want %d", got, tt.score)
			}
		})
	}
}

func TestSortFlights_BestValue(t *testing.T) {
	direct := flight(595_000, 0, 100)
	transit := flight(485_000, 1, 260)
	flights := []entity.Flight{transit, direct}

	SortFlights(flights, entity.SortBestValue)

	if flights[0].Stops != 0 {
		t.Fatalf("expected direct first, got stops=%d", flights[0].Stops)
	}
	if flights[1].Stops != 1 {
		t.Fatalf("expected connecting second, got stops=%d", flights[1].Stops)
	}
}

func TestSortFlights_PriceAscUnchanged(t *testing.T) {
	cheap := flight(400_000, 0, 120)
	expensive := flight(800_000, 0, 60)
	flights := []entity.Flight{expensive, cheap}

	SortFlights(flights, entity.SortPriceAsc)

	if flights[0].Price.Amount != 400_000 {
		t.Fatalf("expected cheapest first, got %d", flights[0].Price.Amount)
	}
}

func TestSortFlights_BestValueTieBreaker(t *testing.T) {
	// Same score: 500k + 0 + 100*5k = 1M for both; tie-break by lower price.
	a := flight(400_000, 0, 120)
	b := flight(500_000, 0, 100)
	if BestValueScore(a) != BestValueScore(b) {
		t.Fatal("fixture must have equal best-value scores")
	}

	flights := []entity.Flight{b, a}
	SortFlights(flights, entity.SortBestValue)

	if flights[0].Price.Amount != 400_000 {
		t.Fatalf("expected lower price first on tie, got %d", flights[0].Price.Amount)
	}
}

func TestSortFlights_DefaultBestValue(t *testing.T) {
	direct := flight(595_000, 0, 100)
	transit := flight(485_000, 1, 260)
	flights := []entity.Flight{transit, direct}

	SortFlights(flights, "")

	if flights[0].Stops != 0 {
		t.Fatalf("expected default best_value, got stops=%d first", flights[0].Stops)
	}
}
