package entity

// Flight is the unified flight result returned by the search API.
type Flight struct {
	ID             string       `json:"id"`
	Provider       string       `json:"provider"`
	Airline        Airline      `json:"airline"`
	FlightNumber   string       `json:"flight_number"`
	Departure      LocationTime `json:"departure"`
	Arrival        LocationTime `json:"arrival"`
	Duration       Duration     `json:"duration"`
	Stops          int          `json:"stops"`
	Price          Price        `json:"price"`
	AvailableSeats int          `json:"available_seats"`
	CabinClass     string       `json:"cabin_class"`
	Aircraft       *string      `json:"aircraft"`
	Amenities      []string     `json:"amenities"`
	Baggage        Baggage      `json:"baggage"`
}

// Airline identifies the operating carrier.
type Airline struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

// LocationTime is a departure or arrival point in time.
type LocationTime struct {
	Airport   string `json:"airport"`
	City      string `json:"city"`
	Datetime  string `json:"datetime"`
	TzLabel   string `json:"tz_label,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

// Duration is total trip time including layovers.
type Duration struct {
	TotalMinutes int    `json:"total_minutes"`
	Formatted    string `json:"formatted"`
}

// Price is the ticket price in a single currency.
type Price struct {
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
	Formatted string `json:"formatted,omitempty"`
}

// Baggage describes carry-on and checked allowances as display strings.
type Baggage struct {
	CarryOn string `json:"carry_on"`
	Checked string `json:"checked"`
}
