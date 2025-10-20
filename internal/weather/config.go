package weather

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

var providers = [...]string{
	ProviderOpenMeteo,
	ProviderOpenWeatherMap,
	ProviderYandexWeather,
}

type Config struct {
	Provider     string `toml:"provider"`
	ApiKey       string `toml:"api_key"`
	City         string `toml:"city"`
	Units        string `toml:"units"`
	ShowCityName bool   `toml:"showcityname"`
	UseColors    bool   `toml:"use_colors"`
	LiveMode     bool   `toml:"live_mode"`
	Compact      bool   `toml:"compact"`

	Advanced AdvancedConfig `toml:"advanced"`
}

type Flags struct {
	City, Units                                       string
	Compact, Help, Version, ClearCache, ListProviders bool
	ShowConfig, ShowCacheStats                        bool
	CacheTTL                                          string
	Search                                            string
	Plot                                              string
	Lang                                              string // new: language override
}

const (
	UnitMetric   = "metric"
	UnitImperial = "imperial"
)

var validUnits = [...]string{UnitMetric, UnitImperial}

func DefaultConfig() Config {
	return Config{
		Provider:     ProviderOpenMeteo,
		ApiKey:       "",
		City:         "",
		Units:        UnitMetric,
		ShowCityName: false,
		UseColors:    true,
		LiveMode:     false,
		Compact:      false,
		Advanced:     DefaultAdvancedConfig(),
	}
}

func GetConfigPath() string {
	var configDir string

	if runtime.GOOS == "windows" {
		dir, err := os.UserConfigDir()
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, "Failed to get config directory:", err)
			dir, err = os.UserHomeDir()
			if err != nil {
				_, _ = fmt.Fprintln(os.Stderr, "Failed to get home directory:", err)
				return ""
			}
		}
		configDir = filepath.Join(dir, "stormy")
	} else {
		xdgConfigHome := os.Getenv("XDG_CONFIG_HOME")
		if xdgConfigHome != "" {
			configDir = filepath.Join(xdgConfigHome, "stormy")
		} else {
			homeDir, err := os.UserHomeDir()
			if err != nil {
				_, _ = fmt.Fprintln(os.Stderr, "Failed to get home directory:", err)
				return ""
			}
			configDir = filepath.Join(homeDir, ".config", "stormy")
		}
	}

	return filepath.Join(configDir, "stormy.toml")
}

func ValidateConfig(config *Config) {
	const defaultProvider = ProviderOpenMeteo
	const defaultUnit = UnitMetric

	if !slices.Contains(providers[:], config.Provider) {
		_, _ = fmt.Fprintf(
			os.Stderr, "Warning: Invalid provider in config. Using '%s' as default.\n", defaultProvider,
		)
		config.Provider = defaultProvider
	}

	if !slices.Contains(validUnits[:], config.Units) {
		_, _ = fmt.Fprintf(os.Stderr, "Warning: Invalid units in config. Using '%s' as default.\n", defaultUnit)
		config.Units = defaultUnit
	}

	if config.Provider == ProviderOpenWeatherMap && config.ApiKey == "" {
		_, _ = fmt.Fprintf(os.Stderr, "Warning: 'api_key' is required for %s provider.\n", ProviderOpenWeatherMap)
	}
}

func ReadConfig() Config {
	configPath := GetConfigPath()
	defaultConfig := DefaultConfig()
	if configPath == "" {
		return defaultConfig
	}

	configDir := filepath.Dir(configPath)
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		if err = os.MkdirAll(configDir, 0750); err != nil { // G301: 0750 вместо 0755
			_, _ = fmt.Fprintln(os.Stderr, "Failed to create config directory:", err)
			return defaultConfig
		}
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		file, err := os.Create(configPath) // #nosec G304
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, "Failed to create config file:", err)
			return defaultConfig
		}
		defer func() {
			if err := file.Close(); err != nil {
			}
		}()

		if err = toml.NewEncoder(file).Encode(defaultConfig); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, "Failed to write default config:", err)
			return defaultConfig
		}

		fmt.Printf("No config detected, config created at %s.\n", configPath)
		fmt.Println("Please edit the configuration file to add your API key and city.")
		return defaultConfig
	}

	var config Config
	data, err := os.ReadFile(configPath) // #nosec G304
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "Failed to read config file:", err)
		return defaultConfig
	}

	if err = toml.Unmarshal(data, &config); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "Failed to parse config file, using defaults with available values:", err)
		config = defaultConfig
	}

	if config.Advanced.Cache.TTL == 0 {
		config.Advanced = DefaultAdvancedConfig()
	}

	ValidateConfig(&config)
	return config
}

func ParseFlags() Flags {
	var flags Flags

	flag.StringVar(&flags.City, "city", "", "City to get weather for")
	flag.StringVar(&flags.Units, "units", "", fmt.Sprintf("Units (%s)", strings.Join(validUnits[:], ", ")))
	flag.BoolVar(&flags.Compact, "compact", false, "Compact display mode")
	flag.BoolVar(&flags.ClearCache, "clear-cache", false, "Clear weather data cache")
	flag.BoolVar(&flags.ListProviders, "list-providers", false, "List available weather providers")
	flag.BoolVar(&flags.ShowConfig, "show-config", false, "Show current configuration")
	flag.BoolVar(&flags.ShowCacheStats, "cache-stats", false, "Show cache statistics")
	flag.StringVar(&flags.CacheTTL, "cache-ttl", "", "Cache TTL duration (e.g., 15m, 1h)")
	flag.BoolVar(&flags.Help, "help", false, "Show help")
	flag.BoolVar(&flags.Version, "version", false, "Show version information")
	flag.StringVar(&flags.Search, "search", "", "Search for city names by prefix (autocomplete)")
	flag.StringVar(&flags.Plot, "plot", "", "Plot weather data as ASCII graph (temp, wind, precip)")
	flag.StringVar(&flags.Lang, "lang", "", "Language for interface (en, ru, auto)")

	flag.Usage = func() {
		_, _ = fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		_, _ = fmt.Fprintln(os.Stderr, "Options:")
		flag.PrintDefaults()
		_, _ = fmt.Fprintln(os.Stderr, "\nConfig file is located at:", GetConfigPath())
		_, _ = fmt.Fprintln(os.Stderr, "\nSupported providers:")
		for _, provider := range providers {
			_, _ = fmt.Fprintf(os.Stderr, "  - %s\n", provider)
		}
		_, _ = fmt.Fprintln(os.Stderr, "\nExamples:")
		_, _ = fmt.Fprintf(os.Stderr, "  %s --city \"New York\"\n", os.Args[0])
		_, _ = fmt.Fprintf(os.Stderr, "  %s --city \"London\" --units imperial\n", os.Args[0])
		_, _ = fmt.Fprintf(os.Stderr, "  %s --list-providers\n", os.Args[0])
		_, _ = fmt.Fprintf(os.Stderr, "  %s --show-config\n", os.Args[0])
	}

	flag.Parse()

	if flags.Help {
		flag.Usage()
		os.Exit(0)
	}

	if flags.ListProviders {
		ShowProviders()
		os.Exit(0)
	}

	if flags.ShowCacheStats {
		ShowCacheStats()
		os.Exit(0)
	}

	return flags
}

func ApplyFlags(config *Config, flags Flags) {
	if flags.ShowConfig {
		ShowConfigInfo(*config)
		os.Exit(0)
	}

	if flags.City != "" {
		config.City = flags.City
	}
	if flags.Units != "" {
		config.Units = flags.Units
		ValidateConfig(config)
	}
	if flags.Compact {
		config.Compact = true
	}
	if flags.CacheTTL != "" {
		if duration, err := time.ParseDuration(flags.CacheTTL); err == nil {
			config.Advanced.Cache.TTL = duration
		}
	}
	if flags.ClearCache {
		UpdateGlobalProviderManager(*config)
		globalProviderManager.cache.Clear()
		fmt.Println("Cache cleared successfully")
	}
}
