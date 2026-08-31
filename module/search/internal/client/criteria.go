package client

import (
	"strings"

	"bookcabin-flight-search/module/search/entity"
)

// MatchesCriteria reports whether a raw provider row matches search criteria
// (origin, destination, departure date, passengers).
//
// Real provider APIs: send departure_date as-is (YYYY-MM-DD). The provider
// interprets it as the local calendar day at the origin airport; we do not
// convert to UTC or the user's timezone. Responses are already date-filtered.
//
// mock-only date check via depDateTime[:10] (all mocks are ISO-prefixed);
func MatchesCriteria(c entity.SearchCriteria, origin, destination, depDateTime string, seats int) bool {
	if c.Origin != "" && !strings.EqualFold(strings.TrimSpace(origin), c.Origin) {
		return false
	}
	if c.Destination != "" && !strings.EqualFold(strings.TrimSpace(destination), c.Destination) {
		return false
	}
	if c.DepartureDate != "" {
		if len(depDateTime) < 10 || depDateTime[:10] != c.DepartureDate {
			return false
		}
	}
	if c.Passengers > 0 && seats < c.Passengers {
		return false
	}
	return true
}

// FilterByCabin keeps flights whose normalized cabin_class matches criteria.
func FilterByCabin(flights []entity.Flight, cabin string) []entity.Flight {
	if cabin == "" {
		return flights
	}
	out := make([]entity.Flight, 0, len(flights))
	for _, f := range flights {
		if f.CabinClass == cabin {
			out = append(out, f)
		}
	}
	return out
}
