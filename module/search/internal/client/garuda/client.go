package garuda

import (
	"context"
	"encoding/json"
	"fmt"

	"bookcabin-flight-search/module/search/entity"
	"bookcabin-flight-search/module/search/internal/client"
	"bookcabin-flight-search/module/search/internal/client/ratelimit"
	"bookcabin-flight-search/module/search/util"

	"golang.org/x/time/rate"
)

const providerName = "Garuda Indonesia"

// Provider simulates the Garuda Indonesia search API.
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
	// 50-100ms delay to simulate network latency
	if err := client.SleepRandom(ctx, 50, 100); err != nil {
		return nil, err
	}
	raw, err := client.MockFS.ReadFile("mockdata/garuda_indonesia_search_response.json")
	if err != nil {
		return nil, err
	}
	var resp rawResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}

	matched := make([]rawFlight, 0, len(resp.Flights))
	for _, rf := range resp.Flights {
		if !client.MatchesCriteria(criteria, rf.Departure.Airport, rf.Arrival.Airport, rf.Departure.Time, rf.AvailableSeats) {
			continue
		}
		matched = append(matched, rf)
	}
	flights, err := normalize(matched)
	return client.FilterByCabin(flights, criteria.CabinClass), err
}

type rawResponse struct {
	Flights []rawFlight `json:"flights"`
}

type rawFlight struct {
	FlightID       string     `json:"flight_id"`
	Airline        string     `json:"airline"`
	AirlineCode    string     `json:"airline_code"`
	Departure      rawPoint   `json:"departure"`
	Arrival        rawPoint   `json:"arrival"`
	DurationMins   int        `json:"duration_minutes"`
	Stops          int        `json:"stops"`
	Aircraft       string     `json:"aircraft"`
	Price          rawPrice   `json:"price"`
	AvailableSeats int        `json:"available_seats"`
	FareClass      string     `json:"fare_class"`
	Baggage        rawBaggage `json:"baggage"`
	Amenities      []string   `json:"amenities"`
	Segments       []rawSeg   `json:"segments"`
}

type rawPoint struct {
	Airport  string `json:"airport"`
	City     string `json:"city"`
	Time     string `json:"time"`
	Terminal string `json:"terminal"`
}

type rawPrice struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type rawBaggage struct {
	CarryOn int `json:"carry_on"`
	Checked int `json:"checked"`
}

type rawSeg struct {
	FlightNumber    string      `json:"flight_number"`
	Departure       rawSegPoint `json:"departure"`
	Arrival         rawSegPoint `json:"arrival"`
	DurationMinutes int         `json:"duration_minutes"`
	LayoverMinutes  int         `json:"layover_minutes"`
}

type rawSegPoint struct {
	Airport string `json:"airport"`
	Time    string `json:"time"`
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
	dep, err := util.ParseDateTime(rf.Departure.Time, rf.Departure.City, rf.Departure.Airport, "")
	if err != nil {
		return entity.Flight{}, err
	}
	arr, err := util.ParseDateTime(rf.Arrival.Time, rf.Arrival.City, rf.Arrival.Airport, "")
	if err != nil {
		return entity.Flight{}, err
	}

	durationMins := rf.DurationMins
	if durationMins <= 0 {
		durationMins = util.DurationBetweenTimestamps(dep.Timestamp, arr.Timestamp).TotalMinutes
	}

	cabin := rf.FareClass
	if cabin == "" {
		cabin = entity.CabinEconomy
	}
	amenities := rf.Amenities
	if amenities == nil {
		amenities = []string{}
	}
	var aircraft *string
	if rf.Aircraft != "" {
		a := rf.Aircraft
		aircraft = &a
	}

	return entity.Flight{
		ID:           fmt.Sprintf("%s_%s", rf.FlightID, providerName),
		Provider:     providerName,
		Airline:      entity.Airline{Name: rf.Airline, Code: rf.AirlineCode},
		FlightNumber: rf.FlightID,
		Departure:    dep,
		Arrival:      arr,
		Duration:     util.DurationFromMinutes(durationMins),
		Stops:        rf.Stops,
		Price: entity.Price{
			Amount:    rf.Price.Amount,
			Currency:  rf.Price.Currency,
			Formatted: util.FormatIDR(rf.Price.Amount),
		},
		AvailableSeats: rf.AvailableSeats,
		CabinClass:     cabin,
		Aircraft:       aircraft,
		Amenities:      amenities,
		Baggage: entity.Baggage{
			CarryOn: fmt.Sprintf("%d piece(s)", rf.Baggage.CarryOn),
			Checked: fmt.Sprintf("%d piece(s)", rf.Baggage.Checked),
		},
	}, nil
}
