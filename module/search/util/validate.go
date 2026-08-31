package util

import (
	"strings"

	"bookcabin-flight-search/module/search/entity"
)

// ValidFlight reports whether a normalized flight is usable in results.
func ValidFlight(f entity.Flight) bool {
	if strings.TrimSpace(f.FlightNumber) == "" {
		return false
	}
	if strings.TrimSpace(f.Departure.Airport) == "" || strings.TrimSpace(f.Arrival.Airport) == "" {
		return false
	}
	if f.Arrival.Timestamp <= f.Departure.Timestamp {
		return false
	}
	if f.Price.Amount <= 0 {
		return false
	}
	if f.Duration.TotalMinutes <= 0 {
		return false
	}
	return true
}
