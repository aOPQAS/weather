package weather

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"
)

type RetryableFunc[T any] func() (T, error)

type RetryManager struct {
	config RetryConfig
}

func NewRetryManager(config RetryConfig) *RetryManager {
	return &RetryManager{config: config}
}

func (rm *RetryManager) ExecuteWithRetry(ctx context.Context, fn RetryableFunc[*Weather]) (*Weather, error) {
	if !rm.config.Enabled {
		return fn()
	}

	var lastErr error

	for attempt := 1; attempt <= rm.config.MaxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		result, err := fn()
		if err == nil {
			return result, nil
		}

		lastErr = err

		if !rm.shouldRetry(err) {
			return nil, err
		}

		if attempt < rm.config.MaxAttempts {
			delay := rm.calculateDelay(attempt)

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}
	}

	return nil, fmt.Errorf("max retry attempts (%d) exceeded: %w", rm.config.MaxAttempts, lastErr)
}

func (rm *RetryManager) shouldRetry(err error) bool {
	if _, ok := err.(*APIKeyError); ok {
		return false
	}
	if _, ok := err.(*ValidationError); ok {
		return false
	}

	if netErr, ok := err.(*NetworkError); ok {
		return netErr.StatusCode >= 500 || netErr.StatusCode == 0
	}

	return true
}

func (rm *RetryManager) calculateDelay(attempt int) time.Duration {
	delay := rm.config.InitialDelay * time.Duration(math.Pow(2, float64(attempt-1)))

	if delay > rm.config.MaxDelay {
		delay = rm.config.MaxDelay
	}

	jitter := 0.5 + rand.Float64() // #nosec G404
	delay = time.Duration(float64(delay) * jitter)

	return delay
}
