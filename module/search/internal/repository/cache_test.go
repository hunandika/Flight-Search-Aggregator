package repository

import (
	"testing"
	"time"

	"bookcabin-flight-search/module/search/entity"
)

func TestNewCache_Disabled(t *testing.T) {
	if NewCache(0) != nil || NewCache(-time.Second) != nil {
		t.Fatal("ttl <= 0 should return nil")
	}
}

func TestResultCache_HitMissExpiry(t *testing.T) {
	c := NewCache(50 * time.Millisecond)
	criteria := entity.SearchCriteria{
		Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15",
		Passengers: 1, CabinClass: "economy",
	}
	flights := []entity.Flight{{ID: "ga1", Price: entity.Price{Amount: 100}}}
	stats := entity.ProviderStats{Queried: 4, Succeeded: 3, Failed: 1}

	if _, _, ok := c.Get(criteria); ok {
		t.Fatal("expected miss")
	}

	c.Set(criteria, flights, stats)
	got, gotStats, ok := c.Get(criteria)
	if !ok {
		t.Fatal("expected hit")
	}
	if gotStats != stats || len(got) != 1 || got[0].ID != "ga1" {
		t.Fatalf("got flights=%+v stats=%+v", got, gotStats)
	}

	got[0].ID = "mutated"
	again, _, ok := c.Get(criteria)
	if !ok || again[0].ID != "ga1" {
		t.Fatal("Get must copy so callers cannot mutate the stored entry")
	}

	time.Sleep(60 * time.Millisecond)
	if _, _, ok := c.Get(criteria); ok {
		t.Fatal("expected miss after TTL")
	}
}

func TestResultCache_NilReceiver(t *testing.T) {
	var c *ResultCache
	c.Set(entity.SearchCriteria{Origin: "CGK"}, nil, entity.ProviderStats{Succeeded: 1})
	if _, _, ok := c.Get(entity.SearchCriteria{Origin: "CGK"}); ok {
		t.Fatal("nil cache must miss")
	}
}
