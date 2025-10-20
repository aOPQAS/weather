package weather

const (
	ProviderOpenWeatherMap = "OpenWeatherMap"
	ProviderOpenMeteo      = "OpenMeteo"
	ProviderYandexWeather  = "YandexWeather"
)

type GeoResult struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Country   string  `json:"country"`
	Admin1    string  `json:"admin1"`
	Admin2    string  `json:"admin2"`
	Timezone  string  `json:"timezone"`
}

type GeoResponse struct {
	Results []GeoResult `json:"results"`
}

type OpenMeteoWeather struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Current   struct {
		Time                string  `json:"time"`
		Interval            int     `json:"interval"`
		Temperature2m       float64 `json:"temperature_2m"`
		ApparentTemperature float64 `json:"apparent_temperature"`
		WeatherCode         int     `json:"weather_code"`
		Precipitation       float64 `json:"precipitation"`
		Rain                float64 `json:"rain"`
		Showers             float64 `json:"showers"`
		Snowfall            float64 `json:"snowfall"`
		RelativeHumidity2m  int     `json:"relative_humidity_2m"`
		WindSpeed10m        float64 `json:"wind_speed_10m"`
		WindDirection10m    int     `json:"wind_direction_10m"`
		WindGusts10m        float64 `json:"wind_gusts_10m"`
		SurfacePressure     float64 `json:"surface_pressure"`
		CloudCover          int     `json:"cloud_cover"`
		Visibility          float64 `json:"visibility"`
		UvIndex             float64 `json:"uv_index"`
		IsDay               int     `json:"is_day"`
	} `json:"current"`
}

type OpenWeatherMapGeolocationResult struct {
	City       string            `json:"name"`
	LocalNames map[string]string `json:"local_names"`
	Latitude   float64           `json:"lat"`
	Longitude  float64           `json:"lon"`
	Country    string            `json:"country"`
	State      string            `json:"state"`
}

type OpenWeatherMapWeather struct {
	Coordinates struct {
		Lon float64 `json:"lon"`
		Lat float64 `json:"lat"`
	} `json:"coord"`
	Weather []struct {
		ID          int    `json:"id"`
		Main        string `json:"main"`
		Description string `json:"description"`
	} `json:"weather"`
	Base string `json:"base"`
	Main struct {
		Temperature          float64 `json:"temp"`
		FeelsLikeTemperature float64 `json:"feels_like"`
		TempMin              float64 `json:"temp_min"`
		TempMax              float64 `json:"temp_max"`
		Pressure             int     `json:"pressure"`
		Humidity             int     `json:"humidity"`
		SeaLevelPressure     int     `json:"sea_level"`
		GroundLevelPressure  int     `json:"grnd_level"`
	} `json:"main"`
	VisibilityDistance int `json:"visibility"`
	Wind               struct {
		Speed   float64 `json:"speed"`
		Degrees int     `json:"deg"`
		Gust    float64 `json:"gust"`
	} `json:"wind"`
	Clouds struct {
		All int `json:"all"`
	} `json:"clouds"`
	Rain struct {
		Precipitations float64 `json:"1h,omitempty"`
	} `json:"rain,omitempty"`
	Snow struct {
		Precipitations float64 `json:"1h,omitempty"`
	} `json:"snow,omitempty"`
	CalculationDate int `json:"dt"`
	Sys             struct {
		Type        int    `json:"type"`
		Id          int    `json:"id"`
		Country     string `json:"country"`
		SunriseTime int    `json:"sunrise"`
		SunsetTime  int    `json:"sunset"`
	} `json:"sys"`
	TimezoneShift int    `json:"timezone"`
	ID            int    `json:"id"`
	City          string `json:"name"`
	Cod           int    `json:"cod"`
}

type YandexWeather struct {
	Now  int `json:"now"`
	Fact struct {
		Temp      int     `json:"temp"`
		FeelsLike int     `json:"feels_like"`
		Condition string  `json:"condition"`
		WindSpeed float64 `json:"wind_speed"`
		WindDir   string  `json:"wind_dir"`
		Humidity  int     `json:"humidity"`
		PrecMm    float64 `json:"prec_mm"`
	} `json:"fact"`
	Info struct {
		Tzinfo struct {
			Offset int `json:"offset"`
		} `json:"tzinfo"`
	} `json:"info"`
}

type Weather struct {
	Weather []struct {
		ID          int
		Main        string
		Description string
	}
	Main struct {
		Temp       float64
		FeelsLike  float64
		TempMin    float64
		TempMax    float64
		Pressure   float64
		Humidity   int
		Visibility float64
	}
	Wind struct {
		Speed float64
		Deg   int
		Gust  float64
	}
	Rain struct {
		OneHour float64
	}
	Snow struct {
		OneHour float64
	}
	Clouds struct {
		All int
	}
	UV struct {
		Index float64
	}
	Pop      float64
	Name     string
	Country  string
	Timezone string
	Dt       int64
	IsDay    bool
}
