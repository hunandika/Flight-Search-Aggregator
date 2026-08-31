package util

import (
	"strings"

	"bookcabin-flight-search/module/search/entity"
)

func FilterFlights(flights []entity.Flight, opts entity.FilterOptions) []entity.Flight {
	out := make([]entity.Flight, 0, len(flights))
	airlineSet := make(map[string]struct{}, len(opts.Airlines))
	for _, a := range opts.Airlines {
		airlineSet[strings.ToUpper(strings.TrimSpace(a))] = struct{}{}
	}

	for _, f := range flights {
		if opts.MinPrice != nil && f.Price.Amount < *opts.MinPrice {
			continue
		}
		if opts.MaxPrice != nil && f.Price.Amount > *opts.MaxPrice {
			continue
		}
		if opts.MaxStops != nil && f.Stops > *opts.MaxStops {
			continue
		}
		if len(airlineSet) > 0 {
			if _, ok := airlineSet[strings.ToUpper(f.Airline.Code)]; !ok {
				continue
			}
		}
		if opts.MaxDuration != nil && f.Duration.TotalMinutes > *opts.MaxDuration {
			continue
		}
		if opts.DepartureAfter != nil {
			clock, err := ClockMinutes(f.Departure.Datetime)
			bound, err2 := ParseClockHM(*opts.DepartureAfter)
			if err != nil || err2 != nil || clock < bound {
				continue
			}
		}
		if opts.DepartureBefore != nil {
			clock, err := ClockMinutes(f.Departure.Datetime)
			bound, err2 := ParseClockHM(*opts.DepartureBefore)
			if err != nil || err2 != nil || clock > bound {
				continue
			}
		}
		if opts.ArrivalAfter != nil {
			clock, err := ClockMinutes(f.Arrival.Datetime)
			bound, err2 := ParseClockHM(*opts.ArrivalAfter)
			if err != nil || err2 != nil || clock < bound {
				continue
			}
		}
		if opts.ArrivalBefore != nil {
			clock, err := ClockMinutes(f.Arrival.Datetime)
			bound, err2 := ParseClockHM(*opts.ArrivalBefore)
			if err != nil || err2 != nil || clock > bound {
				continue
			}
		}
		out = append(out, f)
	}
	return out
}
