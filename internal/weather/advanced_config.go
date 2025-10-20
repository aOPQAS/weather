package weather

import (
	"time"
)

type CacheConfig struct {
	Enabled    bool          `toml:"cache_enabled"`
	TTL        time.Duration `toml:"cache_ttl"`
	MaxEntries int           `toml:"cache_max_entries"`
}

type RetryConfig struct {
	Enabled      bool          `toml:"retry_enabled"`
	MaxAttempts  int           `toml:"retry_max_attempts"`
	InitialDelay time.Duration `toml:"retry_initial_delay"`
	MaxDelay     time.Duration `toml:"retry_max_delay"`
}

type DisplayConfig struct {
	Theme       string `toml:"theme"`
	DateFormat  string `toml:"date_format"`
	TimeFormat  string `toml:"time_format"`
	Language    string `toml:"language"`
	ASCIICharts bool   `toml:"ascii_charts"`
}

type AdvancedConfig struct {
	Cache   CacheConfig   `toml:"cache"`
	Retry   RetryConfig   `toml:"retry"`
	Display DisplayConfig `toml:"display"`
}

func DefaultAdvancedConfig() AdvancedConfig {
	return AdvancedConfig{
		Cache: CacheConfig{
			Enabled:    true,
			TTL:        15 * time.Minute,
			MaxEntries: 100,
		},
		Retry: RetryConfig{
			Enabled:      true,
			MaxAttempts:  3,
			InitialDelay: 1 * time.Second,
			MaxDelay:     10 * time.Second,
		},
		Display: DisplayConfig{
			Theme:       "default",
			DateFormat:  "2006-01-02",
			TimeFormat:  "15:04",
			Language:    "en",
			ASCIICharts: false,
		},
	}
}
