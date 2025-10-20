package weather

import (
	"context"
)

type WeatherProvider interface {
	FetchWeather(ctx context.Context, config Config) (*Weather, error)

	Name() string

	RequiresAPIKey() bool

	SupportedFeatures() []string
}

type ProviderManager struct {
	providers    map[string]WeatherProvider
	cache        *Cache
	retryManager *RetryManager
}

func NewProviderManager() *ProviderManager {
	defaultConfig := DefaultAdvancedConfig()

	pm := &ProviderManager{
		providers:    make(map[string]WeatherProvider),
		cache:        NewCache(defaultConfig.Cache.TTL),
		retryManager: NewRetryManager(defaultConfig.Retry),
	}

	pm.RegisterProvider(NewOpenMeteoProvider())
	pm.RegisterProvider(NewOpenWeatherMapProvider())
	pm.RegisterProvider(NewYandexWeatherProvider())

	return pm
}

func (pm *ProviderManager) RegisterProvider(provider WeatherProvider) {
	pm.providers[provider.Name()] = provider
}

func (pm *ProviderManager) GetProvider(name string) (WeatherProvider, bool) {
	provider, exists := pm.providers[name]
	return provider, exists
}

func (pm *ProviderManager) ListProviders() []string {
	names := make([]string, 0, len(pm.providers))
	for name := range pm.providers {
		names = append(names, name)
	}
	return names
}

func (pm *ProviderManager) FetchWeatherWithCache(ctx context.Context, config Config) (*Weather, error) {
	if config.Advanced.Cache.Enabled {
		if weather := pm.cache.Get(config.City, config.Provider); weather != nil {
			return weather, nil
		}
	}

	provider, exists := pm.GetProvider(config.Provider)
	if !exists {
		return nil, &ProviderError{
			Provider: config.Provider,
			Err:      ErrUnsupportedProvider,
		}
	}

	if provider.RequiresAPIKey() && config.ApiKey == "" {
		return nil, &APIKeyError{
			Provider: config.Provider,
		}
	}

	retryManager := NewRetryManager(config.Advanced.Retry)

	weather, err := retryManager.ExecuteWithRetry(ctx, func() (*Weather, error) {
		return provider.FetchWeather(ctx, config)
	})

	if err != nil {
		return nil, err
	}

	if config.Advanced.Cache.Enabled {
		pm.cache.Set(config.City, config.Provider, weather)
	}

	return weather, nil
}
func (pm *ProviderManager) UpdateCacheConfig(config CacheConfig) {
	pm.cache.ttl = config.TTL
}
