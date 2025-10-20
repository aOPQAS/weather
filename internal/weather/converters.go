package weather

import (
	"time"
)

func CodeToSentence(code int) string {
	switch code {
	case 0:
		return ConditionClear
	case 1, 2:
		return ConditionPartlyCloudy
	case 3:
		return ConditionVeryCloudy
	case 45, 48:
		return ConditionFog
	case 51, 53, 55:
		return ConditionLightShowers
	case 56, 57:
		return ConditionLightShowers
	case 61, 63, 65:
		return ConditionRain
	case 66, 67:
		return ConditionRain
	case 71, 73, 75:
		return ConditionSnow
	case 77:
		return ConditionSnow
	case 80, 81, 82:
		return ConditionHeavyShowers
	case 85, 86:
		return ConditionHeavySnow
	case 95:
		return ConditionThunderstorm
	case 96, 99:
		return ConditionThunderstorm
	default:
		return ConditionUnknown
	}
}

func GetDetailedWeatherDescription(code int) string {
	switch code {
	case 0:
		return "Clear sky"
	case 1:
		return "Mainly clear"
	case 2:
		return "Partly cloudy"
	case 3:
		return "Overcast"
	case 45:
		return "Fog"
	case 48:
		return "Depositing rime fog"
	case 51:
		return "Light drizzle"
	case 53:
		return "Moderate drizzle"
	case 55:
		return "Dense drizzle"
	case 56:
		return "Light freezing drizzle"
	case 57:
		return "Dense freezing drizzle"
	case 61:
		return "Slight rain"
	case 63:
		return "Moderate rain"
	case 65:
		return "Heavy rain"
	case 66:
		return "Light freezing rain"
	case 67:
		return "Heavy freezing rain"
	case 71:
		return "Slight snow fall"
	case 73:
		return "Moderate snow fall"
	case 75:
		return "Heavy snow fall"
	case 77:
		return "Snow grains"
	case 80:
		return "Slight rain showers"
	case 81:
		return "Moderate rain showers"
	case 82:
		return "Violent rain showers"
	case 85:
		return "Slight snow showers"
	case 86:
		return "Heavy snow showers"
	case 95:
		return "Thunderstorm"
	case 96:
		return "Thunderstorm with slight hail"
	case 99:
		return "Thunderstorm with heavy hail"
	default:
		return "Unknown weather condition"
	}
}

func ConvertOpenMeteoToWeather(om OpenMeteoWeather, geoResult *GeoResult) Weather {
	var timestamp int64
	if parsedTime, err := time.Parse("2006-01-02T15:04", om.Current.Time); err == nil {
		timestamp = parsedTime.Unix()
	}

	totalPrecip := om.Current.Rain + om.Current.Snowfall + om.Current.Showers
	if totalPrecip == 0 {
		totalPrecip = om.Current.Precipitation
	}

	return Weather{
		Weather: []struct {
			ID          int
			Main        string
			Description string
		}{
			{
				ID:          om.Current.WeatherCode,
				Main:        CodeToSentence(om.Current.WeatherCode),
				Description: GetDetailedWeatherDescription(om.Current.WeatherCode),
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
			Temp:       om.Current.Temperature2m,
			FeelsLike:  om.Current.ApparentTemperature,
			TempMin:    om.Current.Temperature2m,
			TempMax:    om.Current.Temperature2m,
			Pressure:   om.Current.SurfacePressure,
			Humidity:   om.Current.RelativeHumidity2m,
			Visibility: om.Current.Visibility * 1000,
		},
		Wind: struct {
			Speed float64
			Deg   int
			Gust  float64
		}{
			Speed: om.Current.WindSpeed10m,
			Deg:   om.Current.WindDirection10m,
			Gust:  om.Current.WindGusts10m,
		},
		Rain: struct {
			OneHour float64
		}{
			OneHour: om.Current.Rain + om.Current.Showers,
		},
		Snow: struct {
			OneHour float64
		}{
			OneHour: om.Current.Snowfall,
		},
		Clouds: struct {
			All int
		}{
			All: om.Current.CloudCover,
		},
		UV: struct {
			Index float64
		}{
			Index: om.Current.UvIndex,
		},
		Pop:      totalPrecip,
		Name:     geoResult.Name,
		Country:  geoResult.Country,
		Timezone: geoResult.Timezone,
		Dt:       timestamp,
		IsDay:    om.Current.IsDay == 1,
	}
}

func ConvertOpenWeatherMapToWeather(om OpenWeatherMapWeather, cityName string, timezone string) Weather {
	return Weather{
		Weather: []struct {
			ID          int
			Main        string
			Description string
		}(om.Weather),
		Main: struct {
			Temp       float64
			FeelsLike  float64
			TempMin    float64
			TempMax    float64
			Pressure   float64
			Humidity   int
			Visibility float64
		}{
			Temp:       om.Main.Temperature,
			FeelsLike:  om.Main.FeelsLikeTemperature,
			TempMin:    om.Main.TempMin,
			TempMax:    om.Main.TempMax,
			Pressure:   float64(om.Main.Pressure),
			Humidity:   om.Main.Humidity,
			Visibility: float64(om.VisibilityDistance),
		},
		Wind: struct {
			Speed float64
			Deg   int
			Gust  float64
		}{
			Speed: om.Wind.Speed,
			Deg:   om.Wind.Degrees,
			Gust:  om.Wind.Gust,
		},
		Rain: struct {
			OneHour float64
		}{
			OneHour: om.Rain.Precipitations,
		},
		Snow: struct {
			OneHour float64
		}{
			OneHour: om.Snow.Precipitations,
		},
		Clouds: struct {
			All int
		}{
			All: om.Clouds.All,
		},
		UV: struct {
			Index float64
		}{
			Index: 0,
		},
		Pop:      0,
		Name:     cityName,
		Country:  om.Sys.Country,
		Timezone: timezone,
		Dt:       int64(om.CalculationDate),
		IsDay:    true,
	}
}
