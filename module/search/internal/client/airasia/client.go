package airasia

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"

	"bookcabin-flight-search/module/search/entity"
	"bookcabin-flight-search/module/search/internal/client"
	"bookcabin-flight-search/module/search/internal/client/ratelimit"
	"bookcabin-flight-search/module/search/internal/repository"
	"bookcabin-flight-search/module/search/util"

	"golang.org/x/time/rate"
)

const providerName = "AirAsia"

// Provider simulates the AirAsia search API (10% failure rate).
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
	// 50-150ms delay to simulate network latency
	if err := client.SleepRandom(ctx, 50, 150); err != nil {
		return nil, err
	}

	// 10% failure rate to simulate transient provider errors
	if rand.Float64() < 0.10 {
		return nil, util.ErrProviderUnavailable
	}
	raw, err := client.MockFS.ReadFile("mockdata/airasia_search_response.json")
	if err != nil {
		return nil, err
	}
	var resp rawResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}

	matched := make([]rawFlight, 0, len(resp.Flights))
	for _, rf := range resp.Flights {
		if !client.MatchesCriteria(criteria, rf.FromAirport, rf.ToAirport, rf.DepartTime, rf.Seats) {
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
	FlightCode    string    `json:"flight_code"`
	Airline       string    `json:"airline"`
	FromAirport   string    `json:"from_airport"`
	ToAirport     string    `json:"to_airport"`
	DepartTime    string    `json:"depart_time"`
	ArriveTime    string    `json:"arrive_time"`
	DurationHours float64   `json:"duration_hours"`
	DirectFlight  bool      `json:"direct_flight"`
	Stops         []rawStop `json:"stops"`
	PriceIDR      int64     `json:"price_idr"`
	Seats         int       `json:"seats"`
	CabinClass    string    `json:"cabin_class"`
	BaggageNote   string    `json:"baggage_note"`
}

type rawStop struct {
	Airport         string `json:"airport"`
	WaitTimeMinutes int    `json:"wait_time_minutes"`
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
	dep, err := util.ParseDateTime(rf.DepartTime, repository.CityByIATA(rf.FromAirport), rf.FromAirport, "")
	if err != nil {
		return entity.Flight{}, err
	}
	arr, err := util.ParseDateTime(rf.ArriveTime, repository.CityByIATA(rf.ToAirport), rf.ToAirport, "")
	if err != nil {
		return entity.Flight{}, err
	}

	stops := 0
	if !rf.DirectFlight {
		stops = len(rf.Stops)
		if stops == 0 {
			stops = 1
		}
	}

	duration := util.DurationFromHours(rf.DurationHours)
	if duration.TotalMinutes <= 0 {
		duration = util.DurationBetweenTimestamps(dep.Timestamp, arr.Timestamp)
	}

	cabin := rf.CabinClass
	if cabin == "" {
		cabin = entity.CabinEconomy
	}

	code := airlineCode(rf.FlightCode)
	carryOn, checked := splitBaggageNote(rf.BaggageNote)

	return entity.Flight{
		ID:           fmt.Sprintf("%s_%s", rf.FlightCode, providerName),
		Provider:     providerName,
		Airline:      entity.Airline{Name: rf.Airline, Code: code},
		FlightNumber: rf.FlightCode,
		Departure:    dep,
		Arrival:      arr,
		Duration:     duration,
		Stops:        stops,
		Price: entity.Price{
			Amount:    rf.PriceIDR,
			Currency:  "IDR",
			Formatted: util.FormatIDR(rf.PriceIDR),
		},
		AvailableSeats: rf.Seats,
		CabinClass:     cabin,
		Aircraft:       nil,
		Amenities:      []string{},
		Baggage:        entity.Baggage{CarryOn: carryOn, Checked: checked},
	}, nil
}

func airlineCode(flightCode string) string {
	if len(flightCode) >= 2 {
		return flightCode[:2]
	}
	return "QZ"
}

func splitBaggageNote(note string) (carryOn, checked string) {
	note = strings.TrimSpace(note)
	if note == "" {
		return "", ""
	}
	parts := strings.Split(note, ",")
	if len(parts) < 2 {
		return note, ""
	}
	carryOn = strings.TrimSpace(parts[0])
	checked = strings.TrimSpace(parts[1])
	checked = strings.TrimSpace(strings.ReplaceAll(strings.ToLower(checked), "checked", ""))
	if checked != "" {
		checked = strings.ToUpper(checked[:1]) + checked[1:]
	}
	return carryOn, checked
}
