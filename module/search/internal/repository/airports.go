package repository

import (
	_ "embed"
	"encoding/json"
	"sync"
)

//go:embed data/airports.json
var airportsJSON []byte

type airportRecord struct {
	IATACode     string `json:"iata_code"`
	Municipality string `json:"municipality"`
}

var (
	airportCitiesOnce sync.Once
	airportCities     map[string]string
)

func loadAirportCities() {
	airportCitiesOnce.Do(func() {
		airportCities = make(map[string]string)
		var rows []airportRecord
		if err := json.Unmarshal(airportsJSON, &rows); err != nil {
			return
		}
		for _, row := range rows {
			if row.IATACode == "" || row.Municipality == "" {
				continue
			}
			if _, exists := airportCities[row.IATACode]; !exists {
				airportCities[row.IATACode] = row.Municipality
			}
		}
	})
}

// CityByIATA returns municipality for an IATA code from embedded airports.json.
func CityByIATA(code string) string {
	loadAirportCities()
	return airportCities[code]
}
