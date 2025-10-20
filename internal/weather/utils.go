package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func fetchAndUnmarshal[T any](u string, args ...any) (out T, err error) {
	var resp *http.Response
	resp, err = http.Get(fmt.Sprintf(u, args...))
	if err != nil {
		return
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		switch resp.StatusCode {
		case http.StatusUnauthorized:
			err = fmt.Errorf("invalid API key - please check your configuration")
		case http.StatusNotFound:
			err = fmt.Errorf("no data found - please check your input")
		default:
			err = fmt.Errorf("API returned status code %d", resp.StatusCode)
		}
		return
	}

	err = json.NewDecoder(resp.Body).Decode(&out)
	return
}

func GetFirstGeoResult(encodedCity string) (*GeoResult, error) {
	geo, err := fetchAndUnmarshal[GeoResponse](
		"https://geocoding-api.open-meteo.com/v1/search?name=%s&count=1&language=en&format=json", encodedCity,
	)
	if err != nil {
		return nil, err
	}

	if len(geo.Results) == 0 {
		return nil, fmt.Errorf("no results found for city query \"%s\"", encodedCity)
	}

	return &geo.Results[0], nil
}

func getWindDirectionSymbol(degrees int) string {
	switch {
	case degrees >= 0 && degrees < 45:
		return directionSymbols[0]
	case degrees >= 45 && degrees < 90:
		return directionSymbols[1]
	case degrees >= 90 && degrees < 135:
		return directionSymbols[2]
	case degrees >= 135 && degrees < 180:
		return directionSymbols[3]
	case degrees >= 180 && degrees < 225:
		return directionSymbols[4]
	case degrees >= 225 && degrees < 270:
		return directionSymbols[5]
	case degrees >= 270 && degrees < 315:
		return directionSymbols[6]
	case degrees >= 315 && degrees < 360:
		return directionSymbols[7]
	default:
		return directionSymbols[0]
	}
}
