package weather

import (
	"context"
	"fmt"
	"net/url"
)

type OpenWeatherMapProvider struct{}

func NewOpenWeatherMapProvider() *OpenWeatherMapProvider {
	return &OpenWeatherMapProvider{}
}

func (p *OpenWeatherMapProvider) Name() string {
	return ProviderOpenWeatherMap
}

func (p *OpenWeatherMapProvider) RequiresAPIKey() bool {
	return true
}

func (p *OpenWeatherMapProvider) SupportedFeatures() []string {
	return []string{
		"current_weather",
		"temperature",
		"feels_like",
		"humidity",
		"pressure",
		"wind_speed",
		"wind_direction",
		"visibility",
		"clouds",
		"rain",
		"snow",
		"sunrise_sunset",
	}
}

func (p *OpenWeatherMapProvider) FetchWeather(ctx context.Context, config Config) (*Weather, error) {
	encodedCity := url.QueryEscape(config.City)

	geoResult, err := fetchAndUnmarshal[[]OpenWeatherMapGeolocationResult](
		"https://api.openweathermap.org/geo/1.0/direct?q=%s&limit=1&appid=%s",
		encodedCity, config.ApiKey,
	)
	if err != nil {
		return nil, &ProviderError{
			Provider: p.Name(),
			Err:      err,
			Message:  "failed to fetch geocoding data",
		}
	}

	if len(geoResult) == 0 {
		return nil, &ProviderError{
			Provider: p.Name(),
			Err:      ErrCityNotFound,
			Message:  fmt.Sprintf("no results for city %s", config.City),
		}
	}

	openWeatherMapWeather, err := fetchAndUnmarshal[OpenWeatherMapWeather](
		"https://api.openweathermap.org/data/2.5/weather?lat=%f&lon=%f&units=metric&appid=%s",
		geoResult[0].Latitude, geoResult[0].Longitude, config.ApiKey,
	)
	if err != nil {
		return nil, &ProviderError{
			Provider: p.Name(),
			Err:      err,
			Message:  "failed to fetch weather data",
		}
	}

	weather := ConvertOpenWeatherMapToWeather(openWeatherMapWeather, geoResult[0].City, "")
	return &weather, nil
}
