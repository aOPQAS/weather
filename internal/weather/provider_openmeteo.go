package weather

import (
	"context"
	"fmt"
	"net/url"
)

type OpenMeteoProvider struct{}

func NewOpenMeteoProvider() *OpenMeteoProvider {
	return &OpenMeteoProvider{}
}

func (p *OpenMeteoProvider) Name() string {
	return ProviderOpenMeteo
}
func (p *OpenMeteoProvider) RequiresAPIKey() bool {
	return false
}

func (p *OpenMeteoProvider) SupportedFeatures() []string {
	return []string{
		"current_weather",
		"temperature",
		"apparent_temperature",
		"humidity",
		"wind_speed",
		"wind_direction",
		"wind_gusts",
		"precipitation",
		"rain",
		"snowfall",
		"weather_code",
		"surface_pressure",
		"cloud_cover",
		"visibility",
		"uv_index",
		"is_day",
	}
}

func (p *OpenMeteoProvider) FetchWeather(ctx context.Context, config Config) (*Weather, error) {
	encodedCity := url.QueryEscape(config.City)
	cityGeo, err := GetFirstGeoResult(encodedCity)
	if err != nil {
		return nil, &ProviderError{
			Provider: p.Name(),
			Err:      ErrCityNotFound,
			Message:  fmt.Sprintf("geocoding failed for city %s", config.City),
		}
	}

	openMeteoWeather, err := fetchAndUnmarshal[OpenMeteoWeather](
		"https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&current=temperature_2m,apparent_temperature,weather_code,precipitation,rain,showers,snowfall,relative_humidity_2m,wind_speed_10m,wind_direction_10m,wind_gusts_10m,surface_pressure,cloud_cover,visibility,uv_index,is_day&wind_speed_unit=kmh&temperature_unit=celsius&precipitation_unit=mm",
		cityGeo.Latitude,
		cityGeo.Longitude,
	)
	if err != nil {
		return nil, &ProviderError{
			Provider: p.Name(),
			Err:      err,
		}
	}

	weather := ConvertOpenMeteoToWeather(openMeteoWeather, cityGeo)
	return &weather, nil
}
