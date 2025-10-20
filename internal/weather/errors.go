package weather

import (
	"errors"
	"fmt"
)

var (
	ErrUnsupportedProvider = errors.New("unsupported weather provider")
	ErrInvalidAPIKey       = errors.New("invalid API key")
	ErrNetworkError        = errors.New("network error")
	ErrRateLimited         = errors.New("rate limited")
	ErrCityNotFound        = errors.New("city not found")
	ErrInvalidConfig       = errors.New("invalid configuration")
)

type ProviderError struct {
	Provider string
	Err      error
	Message  string
}

func (e *ProviderError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("provider %s: %s", e.Provider, e.Message)
	}
	return fmt.Sprintf("provider %s: %v", e.Provider, e.Err)
}

func (e *ProviderError) Unwrap() error {
	return e.Err
}

type APIKeyError struct {
	Provider string
}

func (e *APIKeyError) Error() string {
	return fmt.Sprintf("API key required for provider %s", e.Provider)
}

type NetworkError struct {
	URL        string
	StatusCode int
	Err        error
}

func (e *NetworkError) Error() string {
	if e.StatusCode != 0 {
		return fmt.Sprintf("network error (status %d) for %s: %v", e.StatusCode, e.URL, e.Err)
	}
	return fmt.Sprintf("network error for %s: %v", e.URL, e.Err)
}

func (e *NetworkError) Unwrap() error {
	return e.Err
}

type ValidationError struct {
	Field   string
	Value   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error for field %s (value: %s): %s", e.Field, e.Value, e.Message)
}
