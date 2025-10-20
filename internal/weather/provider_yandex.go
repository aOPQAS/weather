package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type YandexWeatherProvider struct{}

func NewYandexWeatherProvider() *YandexWeatherProvider {
	return &YandexWeatherProvider{}
}

func (p *YandexWeatherProvider) Name() string {
	return ProviderYandexWeather
}

func (p *YandexWeatherProvider) RequiresAPIKey() bool {
	return true
}

func (p *YandexWeatherProvider) SupportedFeatures() []string {
	return []string{
		"current_weather",
		"temperature",
		"feels_like",
		"humidity",
		"wind_speed",
		"wind_direction",
		"precipitation",
		"condition",
	}
}

func (p *YandexWeatherProvider) FetchWeather(ctx context.Context, config Config) (*Weather, error) {
	encodedCity := url.QueryEscape(config.City)
	cityGeo, err := GetFirstGeoResult(encodedCity)
	if err != nil {
		return nil, &ProviderError{
			Provider: p.Name(),
			Err:      ErrCityNotFound,
			Message:  fmt.Sprintf("geocoding failed for city %s", config.City),
		}
	}

	reqURL := fmt.Sprintf("https://api.weather.yandex.ru/v2/forecast?lat=%f&lon=%f", cityGeo.Latitude, cityGeo.Longitude)
	client := &http.Client{}
	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return nil, &ProviderError{
			Provider: p.Name(),
			Err:      err,
		}
	}
	req.Header.Set("X-Yandex-API-Key", config.ApiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, &ProviderError{
			Provider: p.Name(),
			Err:      err,
		}
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, &ProviderError{
			Provider: p.Name(),
			Err:      ErrInvalidAPIKey,
		}
	}

	if resp.StatusCode != http.StatusOK {
		return nil, &ProviderError{
			Provider: p.Name(),
			Err:      fmt.Errorf("API returned status code %d", resp.StatusCode),
		}
	}

	var yw YandexWeather
	if err := json.NewDecoder(resp.Body).Decode(&yw); err != nil {
		return nil, &ProviderError{
			Provider: p.Name(),
			Err:      err,
		}
	}

	w := Weather{
		Weather: []struct {
			ID          int
			Main        string
			Description string
		}{
			{
				ID:          0,
				Main:        yw.Fact.Condition,
				Description: yw.Fact.Condition,
			},
		},
		Main: struct {
			Temp       float64
			FeelsLike  float64
			TempMin    float64
			TempMax    float64
			Pressure   float64
			Humidity   int
			Visibility float64
		}{
			Temp:       float64(yw.Fact.Temp),
			FeelsLike:  float64(yw.Fact.FeelsLike),
			TempMin:    float64(yw.Fact.Temp),
			TempMax:    float64(yw.Fact.Temp),
			Pressure:   0,
			Humidity:   yw.Fact.Humidity,
			Visibility: 0,
		},
		Wind: struct {
			Speed float64
			Deg   int
			Gust  float64
		}{
			Speed: yw.Fact.WindSpeed,
			Deg:   0,
			Gust:  0,
		},
		Rain: struct {
			OneHour float64
		}{
			OneHour: yw.Fact.PrecMm,
		},
		Snow: struct {
			OneHour float64
		}{
			OneHour: 0,
		},
		Clouds: struct {
			All int
		}{All: 0},
		UV: struct {
			Index float64
		}{
			Index: 0,
		},
		Name:    cityGeo.Name,
		Country: cityGeo.Country,
		Dt:      int64(yw.Now),
		IsDay:   true,
	}

	return &w, nil
}
