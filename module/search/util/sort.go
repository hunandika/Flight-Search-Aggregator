package util

import (
	"sort"

	"bookcabin-flight-search/module/search/entity"
)

const (
	stopPenaltyIDR     = 200_000
	durationPenaltyIDR = 5_000
)

// BestValueScore ranks flights by price plus convenience penalties (lower is better).
func BestValueScore(f entity.Flight) int64 {
	return f.Price.Amount +
		int64(f.Stops)*stopPenaltyIDR +
		int64(f.Duration.TotalMinutes)*durationPenaltyIDR
}

// SortFlights sorts flights in place by sortBy (default best_value).
func SortFlights(flights []entity.Flight, sortBy string) {
	if sortBy == "" {
		sortBy = entity.SortBestValue
	}
	sort.SliceStable(flights, func(i, j int) bool {
		a, b := flights[i], flights[j]
		switch sortBy {
		case entity.SortBestValue:
			sa, sb := BestValueScore(a), BestValueScore(b) // best-value scores for a vs b (lower is better)
			if sa != sb {
				return sa < sb // different scores — lower score ranks higher
			}
			if a.Price.Amount != b.Price.Amount {
				return a.Price.Amount < b.Price.Amount // tied score — cheaper ticket wins
			}
			return a.Duration.TotalMinutes < b.Duration.TotalMinutes // still tied — shorter trip wins
		case entity.SortPriceDesc:
			return a.Price.Amount > b.Price.Amount
		case entity.SortDurationAsc:
			return a.Duration.TotalMinutes < b.Duration.TotalMinutes
		case entity.SortDurationDesc:
			return a.Duration.TotalMinutes > b.Duration.TotalMinutes
		case entity.SortDepartureAsc:
			return a.Departure.Timestamp < b.Departure.Timestamp
		case entity.SortArrivalAsc:
			return a.Arrival.Timestamp < b.Arrival.Timestamp
		default: // price_asc
			return a.Price.Amount < b.Price.Amount
		}
	})
}
