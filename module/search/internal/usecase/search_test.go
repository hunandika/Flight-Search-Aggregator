package usecase

import (
	"context"
	"errors"
	"testing"

	"bookcabin-flight-search/module/search/entity"
	"bookcabin-flight-search/module/search/internal/client/airasia"
	"bookcabin-flight-search/module/search/internal/client/batikair"
	"bookcabin-flight-search/module/search/internal/client/garuda"
	"bookcabin-flight-search/module/search/internal/client/lionair"
	"bookcabin-flight-search/module/search/internal/repository"
)

func TestSearch_FilterAndSort(t *testing.T) {
	agg := NewAggregator([]FlightProvider{
		garuda.New(),
		lionair.New(),
		batikair.New(),
		airasia.New(),
	})
	uc := New(agg, repository.NewCache(CacheTTL))

	maxStops := 0
	result, err := uc.Search(context.Background(), SearchInput{
		Criteria: entity.SearchCriteria{
			Origin:        "CGK",
			Destination:   "DPS",
			DepartureDate: "2025-12-15",
			Passengers:    1,
			CabinClass:    "economy",
		},
		Filters: entity.FilterOptions{MaxStops: &maxStops},
		SortBy:  entity.SortPriceAsc,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Metadata.ProvidersQueried != 4 {
		t.Fatalf("queried=%d", result.Metadata.ProvidersQueried)
	}
	if result.Metadata.ProvidersSucceeded+result.Metadata.ProvidersFailed != 4 {
		t.Fatalf("stats=%+v", result.Metadata)
	}
	if len(result.OutboundFlights) == 0 {
		t.Fatal("expected outbound flights")
	}
	if len(result.ReturnFlights) != 0 {
		t.Fatal("one-way should have empty return_flights")
	}
	for _, f := range result.OutboundFlights {
		if f.Stops != 0 {
			t.Fatalf("expected direct only, got stops=%d id=%s", f.Stops, f.ID)
		}
	}
	for i := 1; i < len(result.OutboundFlights); i++ {
		if result.OutboundFlights[i].Price.Amount < result.OutboundFlights[i-1].Price.Amount {
			t.Fatal("not sorted by price_asc")
		}
	}
}

func TestSearch_RoundTrip(t *testing.T) {
	agg := NewAggregator([]FlightProvider{
		garuda.New(),
		lionair.New(),
		batikair.New(),
		airasia.New(),
	})
	uc := New(agg, repository.NewCache(CacheTTL))
	retDate := "2025-12-20"
	result, err := uc.Search(context.Background(), SearchInput{
		Criteria: entity.SearchCriteria{
			Origin:        "CGK",
			Destination:   "DPS",
			DepartureDate: "2025-12-15",
			ReturnDate:    &retDate,
			Passengers:    1,
			CabinClass:    "economy",
		},
		SortBy: entity.SortPriceAsc,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.SearchCriteria.ReturnDate == nil || *result.SearchCriteria.ReturnDate != "2025-12-20" {
		t.Fatalf("return_date not echoed: %+v", result.SearchCriteria)
	}
	if len(result.OutboundFlights) == 0 {
		t.Fatal("expected outbound flights")
	}
	if len(result.ReturnFlights) == 0 {
		t.Fatal("expected return flights")
	}
	for _, f := range result.OutboundFlights {
		if f.Departure.Airport != "CGK" || f.Arrival.Airport != "DPS" {
			t.Fatalf("outbound route %s->%s", f.Departure.Airport, f.Arrival.Airport)
		}
	}
	for _, f := range result.ReturnFlights {
		if f.Departure.Airport != "DPS" || f.Arrival.Airport != "CGK" {
			t.Fatalf("return route %s->%s", f.Departure.Airport, f.Arrival.Airport)
		}
	}
	if result.Metadata.ProvidersQueried != 8 {
		t.Fatalf("queried=%d want 8 (4 per leg)", result.Metadata.ProvidersQueried)
	}
	if result.Metadata.TotalResults != len(result.OutboundFlights)+len(result.ReturnFlights) {
		t.Fatalf("total=%d out=%d ret=%d", result.Metadata.TotalResults, len(result.OutboundFlights), len(result.ReturnFlights))
	}
}

func TestSearch_CacheHit(t *testing.T) {
	agg := NewAggregator([]FlightProvider{garuda.New()})
	uc := New(agg, repository.NewCache(CacheTTL))
	in := SearchInput{
		Criteria: entity.SearchCriteria{
			Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15",
			Passengers: 1, CabinClass: "economy",
		},
		SortBy: entity.SortPriceAsc,
	}
	first, err := uc.Search(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if first.Metadata.CacheHit {
		t.Fatal("first search should miss")
	}
	second, err := uc.Search(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if !second.Metadata.CacheHit {
		t.Fatal("second search should hit")
	}
	if len(second.OutboundFlights) != len(first.OutboundFlights) {
		t.Fatalf("flights %d vs %d", len(second.OutboundFlights), len(first.OutboundFlights))
	}
}

type failProv struct{}

var errProviderDown = errors.New("provider down")

func (failProv) Name() string { return "fail" }

func (failProv) Search(context.Context, entity.SearchCriteria) ([]entity.Flight, error) {
	return nil, errProviderDown
}

func TestSearch_AllFailNotCached(t *testing.T) {
	agg := NewAggregator([]FlightProvider{failProv{}})
	uc := New(agg, repository.NewCache(CacheTTL))
	in := SearchInput{
		Criteria: entity.SearchCriteria{
			Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15",
			Passengers: 1, CabinClass: "economy",
		},
	}
	first, err := uc.Search(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if first.Metadata.CacheHit || first.Metadata.ProvidersSucceeded != 0 {
		t.Fatalf("expected all-fail miss, got %+v", first.Metadata)
	}
	second, err := uc.Search(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if second.Metadata.CacheHit {
		t.Fatal("all-fail must not be cached")
	}
}
