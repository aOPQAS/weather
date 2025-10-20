package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type ipApiResponse struct {
	City    string `json:"city"`
	Country string `json:"country"`
}

func GetCityByIP() (string, string, error) {
	resp, err := http.Get("http://ip-api.com/json/")
	if err != nil {
		return "", "", err
	}
	defer func() { _ = resp.Body.Close() }()

	var data ipApiResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", "", err
	}
	if data.City == "" {
		return "", "", fmt.Errorf("city not found in IP API response")
	}
	return data.City, data.Country, nil
}
