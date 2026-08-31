package entity

import "strings"

// SearchRequest is the POST /flights/search JSON body.
type SearchRequest struct {
	Origin        string         `json:"origin"`
	Destination   string         `json:"destination"`
	DepartureDate string         `json:"departure_date"`
	ReturnDate    *string        `json:"return_date"`
	Passengers    int            `json:"passengers"`
	CabinClass    string         `json:"cabin_class"`
	Filters       *FilterRequest `json:"filters"`
	SortBy        string         `json:"sort_by"`
}

// SearchCriteria is echoed in the search response.
type SearchCriteria struct {
	Origin        string  `json:"origin"`
	Destination   string  `json:"destination"`
	DepartureDate string  `json:"departure_date"`
	ReturnDate    *string `json:"return_date,omitempty"`
	Passengers    int     `json:"passengers"`
	CabinClass    string  `json:"cabin_class"`
}

// SearchMetadata describes aggregation outcome for a search.
type SearchMetadata struct {
	TotalResults       int   `json:"total_results"`
	ProvidersQueried   int   `json:"providers_queried"`
	ProvidersSucceeded int   `json:"providers_succeeded"`
	ProvidersFailed    int   `json:"providers_failed"`
	SearchTimeMs       int64 `json:"search_time_ms"`
	CacheHit           bool  `json:"cache_hit"`
}

// ProviderStats summarizes parallel provider outcomes during aggregation.
type ProviderStats struct {
	Queried   int
	Succeeded int
	Failed    int
}

// SearchResult is the flat search API response.
type SearchResult struct {
	SearchCriteria  SearchCriteria `json:"search_criteria"`
	Metadata        SearchMetadata `json:"metadata"`
	OutboundFlights []Flight       `json:"outbound_flights"`
	ReturnFlights   []Flight       `json:"return_flights"`
}

const (
	CabinEconomy        = "economy"
	CabinBusiness       = "business"
	CabinPremiumEconomy = "premium_economy"
	CabinFirstClass     = "first_class"
)

// ValidCabinClass reports whether s is an allowed request cabin_class (empty OK → defaulted later).
func ValidCabinClass(s string) bool {
	switch s {
	case "", CabinEconomy, CabinBusiness, CabinPremiumEconomy, CabinFirstClass:
		return true
	default:
		return false
	}
}

// IsRoundTrip reports whether the search includes a return flight.
func (c SearchCriteria) IsRoundTrip() bool {
	return c.ReturnDate != nil && strings.TrimSpace(*c.ReturnDate) != ""
}

// OutboundCriteria is the provider/cache query for the outbound trip.
func (c SearchCriteria) OutboundCriteria() SearchCriteria {
	outbound := c
	outbound.ReturnDate = nil
	return outbound
}

// ReturnCriteria is the provider/cache query for the return trip.
func (c SearchCriteria) ReturnCriteria() SearchCriteria {
	if !c.IsRoundTrip() {
		return SearchCriteria{}
	}
	return SearchCriteria{
		Origin:        c.Destination,
		Destination:   c.Origin,
		DepartureDate: strings.TrimSpace(*c.ReturnDate),
		Passengers:    c.Passengers,
		CabinClass:    c.CabinClass,
	}
}

// ToCriteria maps a request to response criteria.
func (r SearchRequest) ToCriteria() SearchCriteria {
	passengers := r.Passengers
	if passengers <= 0 {
		passengers = 1
	}
	cabin := r.CabinClass
	if cabin == "" {
		cabin = CabinEconomy
	}
	var returnDate *string
	if r.ReturnDate != nil && strings.TrimSpace(*r.ReturnDate) != "" {
		s := strings.TrimSpace(*r.ReturnDate)
		returnDate = &s
	}
	return SearchCriteria{
		Origin:        r.Origin,
		Destination:   r.Destination,
		DepartureDate: r.DepartureDate,
		ReturnDate:    returnDate,
		Passengers:    passengers,
		CabinClass:    cabin,
	}
}
