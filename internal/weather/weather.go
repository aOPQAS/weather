package weather

import (
	"context"
	"errors"
	"time"
)

var ErrUnsupportedQuery = errors.New("unsupported query for this provider")

var globalProviderManager *ProviderManager

func init() {
	globalProviderManager = NewProviderManager()
}

func UpdateGlobalProviderManager(config Config) {
	if globalProviderManager != nil {
		globalProviderManager.UpdateCacheConfig(config.Advanced.Cache)
	}
}

func FetchWeather(config Config) (*Weather, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	UpdateGlobalProviderManager(config)

	return globalProviderManager.FetchWeatherWithCache(ctx, config)
}

func FetchWeatherOpenMeteo(config Config) (*Weather, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	provider := NewOpenMeteoProvider()
	return provider.FetchWeather(ctx, config)
}

func FetchWeatherOpenWeatherMap(config Config) (*Weather, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	provider := NewOpenWeatherMapProvider()
	return provider.FetchWeather(ctx, config)
}

func FetchWeatherYandex(config Config) (*Weather, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	provider := NewYandexWeatherProvider()
	return provider.FetchWeather(ctx, config)
}
