package weather

import (
	"encoding/json"
	"net/http"
	"net/url"
)

type geoSearchResult struct {
	Name    string  `json:"name"`
	Country string  `json:"country"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	State   string  `json:"state"`
}

func SearchCities(query, apiKey string) ([]geoSearchResult, error) {
	endpoint := "https://api.openweathermap.org/geo/1.0/direct?q=" + url.QueryEscape(query) + "&limit=10&appid=" + apiKey
	resp, err := http.Get(endpoint) // #nosec G107
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	var results []geoSearchResult
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, err
	}
	return results, nil
}
