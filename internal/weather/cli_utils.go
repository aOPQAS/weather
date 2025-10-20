package weather

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
)

func ShowProviders() {
	pm := NewProviderManager()
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	if _, err := fmt.Fprintln(w, "PROVIDER\tAPI KEY\tFEATURES"); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	if _, err := fmt.Fprintln(w, "--------\t-------\t--------"); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	for _, providerName := range pm.ListProviders() {
		provider, _ := pm.GetProvider(providerName)
		apiKeyRequired := "No"
		if provider.RequiresAPIKey() {
			apiKeyRequired = "Yes"
		}

		features := strings.Join(provider.SupportedFeatures(), ", ")
		if len(features) > 50 {
			features = features[:47] + "..."
		}

		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\n", providerName, apiKeyRequired, features); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}

	if err := w.Flush(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func ShowCacheStats() {
	if globalProviderManager == nil {
		fmt.Println("Cache not initialized")
		return
	}

	fmt.Printf("Cache Statistics:\n")
	fmt.Printf("  Size: %d entries\n", globalProviderManager.cache.Size())
	fmt.Printf("  TTL: %v\n", globalProviderManager.cache.ttl)
}
func ShowConfigInfo(config Config) {
	fmt.Println("Current Configuration:")
	fmt.Printf("  Provider: %s\n", config.Provider)
	fmt.Printf("  City: %s\n", config.City)
	fmt.Printf("  Units: %s\n", config.Units)
	fmt.Printf("  Show City Name: %s\n", boolToString(config.ShowCityName))
	fmt.Printf("  Use Colors: %s\n", boolToString(config.UseColors))
	fmt.Printf("  Live Mode: %s\n", boolToString(config.LiveMode))
	fmt.Printf("  Compact: %s\n", boolToString(config.Compact))

	fmt.Println("\nAdvanced Settings:")
	fmt.Printf("  Cache Enabled: %s\n", boolToString(config.Advanced.Cache.Enabled))
	fmt.Printf("  Cache TTL: %v\n", config.Advanced.Cache.TTL)
	fmt.Printf("  Cache Max Entries: %d\n", config.Advanced.Cache.MaxEntries)
	fmt.Printf("  Retry Enabled: %s\n", boolToString(config.Advanced.Retry.Enabled))
	fmt.Printf("  Retry Max Attempts: %d\n", config.Advanced.Retry.MaxAttempts)
	fmt.Printf("  Theme: %s\n", config.Advanced.Display.Theme)
	fmt.Printf("  Language: %s\n", config.Advanced.Display.Language)
}

func boolToString(b bool) string {
	if b {
		return "enabled"
	}
	return "disabled"
}

func ValidateCity(city string) error {
	if city == "" {
		return &ValidationError{
			Field:   "city",
			Value:   city,
			Message: "city name cannot be empty",
		}
	}

	if len(city) > 100 {
		return &ValidationError{
			Field:   "city",
			Value:   city,
			Message: "city name too long (max 100 characters)",
		}
	}

	if strings.ContainsAny(city, "<>\"'&") {
		return &ValidationError{
			Field:   "city",
			Value:   city,
			Message: "city name contains invalid characters",
		}
	}

	return nil
}

func SuggestSimilarCities(city string) []string {
	return []string{}
}

func FormatTemperature(temp float64, units string) string {
	switch units {
	case UnitImperial:
		fahrenheit := temp*9/5 + 32
		return fmt.Sprintf("%.1f°F", fahrenheit)
	case UnitMetric:
		return fmt.Sprintf("%.1f°C", temp)
	default:
		return fmt.Sprintf("%.1f°C", temp)
	}
}

func FormatWindSpeed(speed float64, units string) string {
	switch units {
	case UnitImperial:
		mph := speed * 0.621371
		return fmt.Sprintf("%.1f mph", mph)
	case UnitMetric:
		return fmt.Sprintf("%.1f km/h", speed)
	default:
		return fmt.Sprintf("%.1f km/h", speed)
	}
}

func ParseCacheTTL(ttl string) (int, error) {
	if ttl == "" {
		return 15, nil
	}

	if minutes, err := strconv.Atoi(ttl); err == nil {
		return minutes, nil
	}

	return 0, fmt.Errorf("invalid cache TTL format: %s", ttl)
}
