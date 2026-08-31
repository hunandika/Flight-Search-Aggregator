package batikair

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"bookcabin-flight-search/module/search/entity"
	"bookcabin-flight-search/module/search/internal/client"
	"bookcabin-flight-search/module/search/internal/client/ratelimit"
	"bookcabin-flight-search/module/search/internal/repository"
	"bookcabin-flight-search/module/search/util"

	"golang.org/x/time/rate"
)

const providerName = "Batik Air"

var fareClassCabin = map[string]string{
	"F": entity.CabinFirstClass,
	"A": entity.CabinFirstClass,
	"J": entity.CabinBusiness,
	"C": entity.CabinBusiness,
	"D": entity.CabinBusiness,
	"W": entity.CabinPremiumEconomy,
	"Y": entity.CabinEconomy,
	"B": entity.CabinEconomy,
	"M": entity.CabinEconomy,
	"K": entity.CabinEconomy,
	"V": entity.CabinEconomy,
}

// Provider simulates the Batik Air search API.
type Provider struct {
	lim *rate.Limiter
}

func New() *Provider {
	return &Provider{lim: ratelimit.LimiterFor(providerName)}
}

func (p *Provider) Name() string { return providerName }

func (p *Provider) Search(ctx context.Context, criteria entity.SearchCriteria) ([]entity.Flight, error) {
	if err := p.lim.Wait(ctx); err != nil {
		return nil, err
	}
	// 200-400ms delay to simulate network latency
	if err := client.SleepRandom(ctx, 200, 400); err != nil {
		return nil, err
	}

	raw, err := client.MockFS.ReadFile("mockdata/batik_air_search_response.json")
	if err != nil {
		return nil, err
	}
	var resp rawResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}

	matched := make([]rawFlight, 0, len(resp.Results))
	for _, rf := range resp.Results {
		if !client.MatchesCriteria(criteria, rf.Origin, rf.Destination, rf.DepartureDateTime, rf.SeatsAvailable) {
			continue
		}
		matched = append(matched, rf)
	}
	flights, err := normalize(matched)
	return client.FilterByCabin(flights, criteria.CabinClass), err
}

type rawResponse struct {
	Results []rawFlight `json:"results"`
}

type rawFlight struct {
	FlightNumber      string   `json:"flightNumber"`
	AirlineName       string   `json:"airlineName"`
	AirlineIATA       string   `json:"airlineIATA"`
	Origin            string   `json:"origin"`
	Destination       string   `json:"destination"`
	DepartureDateTime string   `json:"departureDateTime"`
	ArrivalDateTime   string   `json:"arrivalDateTime"`
	TravelTime        string   `json:"travelTime"`
	NumberOfStops     int      `json:"numberOfStops"`
	Fare              rawFare  `json:"fare"`
	SeatsAvailable    int      `json:"seatsAvailable"`
	AircraftModel     string   `json:"aircraftModel"`
	BaggageInfo       string   `json:"baggageInfo"`
	OnboardServices   []string `json:"onboardServices"`
}

type rawFare struct {
	TotalPrice   int64  `json:"totalPrice"`
	CurrencyCode string `json:"currencyCode"`
	Class        string `json:"class"`
}

func normalize(flights []rawFlight) ([]entity.Flight, error) {
	out := make([]entity.Flight, 0, len(flights))
	for _, rf := range flights {
		f, err := normalizeOne(rf)
		// Validate flight data (e.g., arrival time after departure time)
		if err != nil || !util.ValidFlight(f) {
			continue
		}
		out = append(out, f)
	}
	return out, nil
}

func normalizeOne(rf rawFlight) (entity.Flight, error) {
	dep, err := util.ParseDateTime(rf.DepartureDateTime, repository.CityByIATA(rf.Origin), rf.Origin, "")
	if err != nil {
		return entity.Flight{}, err
	}
	arr, err := util.ParseDateTime(rf.ArrivalDateTime, repository.CityByIATA(rf.Destination), rf.Destination, "")
	if err != nil {
		return entity.Flight{}, err
	}

	duration, err := util.ParseTravelTime(rf.TravelTime)
	if err != nil || duration.TotalMinutes <= 0 {
		duration = util.DurationBetweenTimestamps(dep.Timestamp, arr.Timestamp)
	}

	cabin, ok := fareClassCabin[strings.ToUpper(rf.Fare.Class)]
	if !ok {
		cabin = entity.CabinEconomy
	}

	amenities := rf.OnboardServices
	if amenities == nil {
		amenities = []string{}
	}
	var aircraft *string
	if rf.AircraftModel != "" {
		a := rf.AircraftModel
		aircraft = &a
	}

	carryOn, checked := splitBaggageInfo(rf.BaggageInfo)

	return entity.Flight{
		ID:           fmt.Sprintf("%s_%s", rf.FlightNumber, providerName),
		Provider:     providerName,
		Airline:      entity.Airline{Name: rf.AirlineName, Code: rf.AirlineIATA},
		FlightNumber: rf.FlightNumber,
		Departure:    dep,
		Arrival:      arr,
		Duration:     duration,
		Stops:        rf.NumberOfStops,
		Price: entity.Price{
			Amount:    rf.Fare.TotalPrice,
			Currency:  rf.Fare.CurrencyCode,
			Formatted: util.FormatIDR(rf.Fare.TotalPrice),
		},
		AvailableSeats: rf.SeatsAvailable,
		CabinClass:     cabin,
		Aircraft:       aircraft,
		Amenities:      amenities,
		Baggage:        entity.Baggage{CarryOn: carryOn, Checked: checked},
	}, nil
}

func splitBaggageInfo(info string) (carryOn, checked string) {
	info = strings.TrimSpace(info)
	if info == "" {
		return "", ""
	}
	parts := strings.Split(info, ",")
	if len(parts) >= 2 {
		return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	}
	return info, ""
}
