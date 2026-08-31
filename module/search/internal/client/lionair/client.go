package lionair

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"bookcabin-flight-search/module/search/entity"
	"bookcabin-flight-search/module/search/internal/client"
	"bookcabin-flight-search/module/search/internal/client/ratelimit"
	"bookcabin-flight-search/module/search/util"

	"golang.org/x/time/rate"
)

const providerName = "Lion Air"

// Provider simulates the Lion Air search API.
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
	// 100-200ms delay to simulate network latency
	if err := client.SleepRandom(ctx, 100, 200); err != nil {
		return nil, err
	}
	raw, err := client.MockFS.ReadFile("mockdata/lion_air_search_response.json")
	if err != nil {
		return nil, err
	}
	var resp rawResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}

	matched := make([]rawFlight, 0, len(resp.Data.AvailableFlights))
	for _, rf := range resp.Data.AvailableFlights {
		if !client.MatchesCriteria(criteria, rf.Route.From.Code, rf.Route.To.Code, rf.Schedule.Departure, rf.SeatsLeft) {
			continue
		}
		matched = append(matched, rf)
	}
	flights, err := normalize(matched)
	return client.FilterByCabin(flights, criteria.CabinClass), err
}

type rawResponse struct {
	Data rawData `json:"data"`
}

type rawData struct {
	AvailableFlights []rawFlight `json:"available_flights"`
}

type rawFlight struct {
	ID         string      `json:"id"`
	Carrier    rawCarrier  `json:"carrier"`
	Route      rawRoute    `json:"route"`
	Schedule   rawSchedule `json:"schedule"`
	FlightTime int         `json:"flight_time"`
	IsDirect   bool        `json:"is_direct"`
	StopCount  int         `json:"stop_count"`
	Pricing    rawPricing  `json:"pricing"`
	SeatsLeft  int         `json:"seats_left"`
	PlaneType  string      `json:"plane_type"`
	Services   rawServices `json:"services"`
}

type rawCarrier struct {
	Name string `json:"name"`
	IATA string `json:"iata"`
}

type rawRoute struct {
	From rawAirport `json:"from"`
	To   rawAirport `json:"to"`
}

type rawAirport struct {
	Code string `json:"code"`
	City string `json:"city"`
}

type rawSchedule struct {
	Departure         string `json:"departure"`
	DepartureTimezone string `json:"departure_timezone"`
	Arrival           string `json:"arrival"`
	ArrivalTimezone   string `json:"arrival_timezone"`
}

type rawPricing struct {
	Total    int64  `json:"total"`
	Currency string `json:"currency"`
	FareType string `json:"fare_type"`
}

type rawServices struct {
	WifiAvailable    bool       `json:"wifi_available"`
	MealsIncluded    bool       `json:"meals_included"`
	BaggageAllowance rawBaggage `json:"baggage_allowance"`
}

type rawBaggage struct {
	Cabin string `json:"cabin"`
	Hold  string `json:"hold"`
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
	dep, err := util.ParseDateTime(rf.Schedule.Departure, rf.Route.From.City, rf.Route.From.Code, rf.Schedule.DepartureTimezone)
	if err != nil {
		return entity.Flight{}, err
	}
	arr, err := util.ParseDateTime(rf.Schedule.Arrival, rf.Route.To.City, rf.Route.To.Code, rf.Schedule.ArrivalTimezone)
	if err != nil {
		return entity.Flight{}, err
	}

	stops := rf.StopCount
	if rf.IsDirect {
		stops = 0
	}

	duration := util.DurationFromMinutes(rf.FlightTime)
	if duration.TotalMinutes <= 0 {
		duration = util.DurationBetweenTimestamps(dep.Timestamp, arr.Timestamp)
	}

	cabin := strings.ToLower(rf.Pricing.FareType)
	if cabin == "" {
		cabin = entity.CabinEconomy
	}

	amenities := []string{}
	if rf.Services.WifiAvailable {
		amenities = append(amenities, "wifi")
	}
	if rf.Services.MealsIncluded {
		amenities = append(amenities, "meal")
	}

	var aircraft *string
	if rf.PlaneType != "" {
		a := rf.PlaneType
		aircraft = &a
	}

	return entity.Flight{
		ID:           fmt.Sprintf("%s_%s", rf.ID, providerName),
		Provider:     providerName,
		Airline:      entity.Airline{Name: rf.Carrier.Name, Code: rf.Carrier.IATA},
		FlightNumber: rf.ID,
		Departure:    dep,
		Arrival:      arr,
		Duration:     duration,
		Stops:        stops,
		Price: entity.Price{
			Amount:    rf.Pricing.Total,
			Currency:  rf.Pricing.Currency,
			Formatted: util.FormatIDR(rf.Pricing.Total),
		},
		AvailableSeats: rf.SeatsLeft,
		CabinClass:     cabin,
		Aircraft:       aircraft,
		Amenities:      amenities,
		Baggage: entity.Baggage{
			CarryOn: rf.Services.BaggageAllowance.Cabin,
			Checked: rf.Services.BaggageAllowance.Hold,
		},
	}, nil
}
