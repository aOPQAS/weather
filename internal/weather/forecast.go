package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type OpenMeteoForecast struct {
	Hourly struct {
		Time        []string  `json:"time"`
		Temperature []float64 `json:"temperature_2m"`
		Wind        []float64 `json:"windspeed_10m"`
		Precip      []float64 `json:"precipitation"`
	} `json:"hourly"`
}

func FetchOpenMeteoForecast(city string) (OpenMeteoForecast, error) {
	geoUrl := "https://geocoding-api.open-meteo.com/v1/search?name=" + url.QueryEscape(city) + "&count=1"
	resp, err := http.Get(geoUrl) // #nosec G107
	if err != nil {
		return OpenMeteoForecast{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	var geo struct {
		Results []struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		}
	}
	if err := json.NewDecoder(resp.Body).Decode(&geo); err != nil || len(geo.Results) == 0 {
		return OpenMeteoForecast{}, fmt.Errorf("city not found")
	}
	lat := geo.Results[0].Latitude
	lon := geo.Results[0].Longitude

	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&hourly=temperature_2m,windspeed_10m,precipitation&forecast_days=1&timezone=auto",
		lat, lon,
	)
	resp2, err := http.Get(url) // #nosec G107
	if err != nil {
		return OpenMeteoForecast{}, err
	}
	defer func() { _ = resp2.Body.Close() }()
	var forecast OpenMeteoForecast
	if err := json.NewDecoder(resp2.Body).Decode(&forecast); err != nil {
		return OpenMeteoForecast{}, err
	}
	return forecast, nil
}
