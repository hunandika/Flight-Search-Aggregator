package entity

// SortBy values for search result ordering.
const (
	SortBestValue    = "best_value"
	SortPriceAsc     = "price_asc"
	SortPriceDesc    = "price_desc"
	SortDurationAsc  = "duration_asc"
	SortDurationDesc = "duration_desc"
	SortDepartureAsc = "departure_asc"
	SortArrivalAsc   = "arrival_asc"
)

// FilterRequest is the optional filters object on SearchRequest.
type FilterRequest struct {
	MinPrice        *int64   `json:"min_price"`
	MaxPrice        *int64   `json:"max_price"`
	MaxStops        *int     `json:"max_stops"`
	Airlines        []string `json:"airlines"`
	DepartureAfter  *string  `json:"departure_after"`
	DepartureBefore *string  `json:"departure_before"`
	ArrivalAfter    *string  `json:"arrival_after"`
	ArrivalBefore   *string  `json:"arrival_before"`
	MaxDuration     *int     `json:"max_duration"`
}

// FilterOptions is the internal filter representation used by usecase/util.
type FilterOptions struct {
	MinPrice        *int64
	MaxPrice        *int64
	MaxStops        *int
	Airlines        []string
	DepartureAfter  *string // "HH:MM"
	DepartureBefore *string
	ArrivalAfter    *string
	ArrivalBefore   *string
	MaxDuration     *int // minutes
}

// ToOptions maps FilterRequest to FilterOptions.
func (f *FilterRequest) ToOptions() FilterOptions {
	if f == nil {
		return FilterOptions{}
	}
	return FilterOptions{
		MinPrice:        f.MinPrice,
		MaxPrice:        f.MaxPrice,
		MaxStops:        f.MaxStops,
		Airlines:        f.Airlines,
		DepartureAfter:  f.DepartureAfter,
		DepartureBefore: f.DepartureBefore,
		ArrivalAfter:    f.ArrivalAfter,
		ArrivalBefore:   f.ArrivalBefore,
		MaxDuration:     f.MaxDuration,
	}
}

// ValidSortBy reports whether s is a supported sort key.
func ValidSortBy(s string) bool {
	switch s {
	case "", SortBestValue, SortPriceAsc, SortPriceDesc, SortDurationAsc, SortDurationDesc, SortDepartureAsc, SortArrivalAsc:
		return true
	default:
		return false
	}
}
