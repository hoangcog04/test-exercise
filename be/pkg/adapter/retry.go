package adapter

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"time"
)

// RetryableError wraps an error that should be retried
type RetryableError struct {
	Err error
}

func (e *RetryableError) Error() string {
	return e.Err.Error()
}

func (e *RetryableError) Unwrap() error {
	return e.Err
}

func NewRetryableError(err error) *RetryableError {
	return &RetryableError{Err: err}
}

// PermanentError wraps an error that must not be retried
type PermanentError struct {
	Err error
}

func (e *PermanentError) Error() string {
	return e.Err.Error()
}

func (e *PermanentError) Unwrap() error {
	return e.Err
}

func NewPermanentError(err error) *PermanentError {
	return &PermanentError{Err: err}
}

// IsRetryable checks if an error should trigger a retry
func IsRetryable(err error) bool {
	var permanentErr *PermanentError
	if errors.As(err, &permanentErr) {
		return false
	}

	var retryableErr *RetryableError
	if errors.As(err, &retryableErr) {
		return true
	}

	// Default behavior: do not retry on unknown errors
	return false
}

type RetryConfig struct {
	MaxRetries int
	BaseDelay  time.Duration
	MaxDelay   time.Duration
	Multiplier float64
}

func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries: 5,                      // MaxRetries + 1 calls
		BaseDelay:  100 * time.Millisecond, // 100ms
		MaxDelay:   30 * time.Second,       // 30s
		Multiplier: 2.0,                    // 2x
	}
}

type RetryableFunc func(ctx context.Context) error

func Retry(ctx context.Context, config RetryConfig, operation RetryableFunc) error {
	var lastErr error

	for attempt := 0; attempt <= config.MaxRetries; attempt++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		lastErr = operation(ctx)
		if lastErr == nil {
			return nil
		}

		if !IsRetryable(lastErr) {
			log.Printf("Permanent error, not retrying: %v", lastErr)
			return lastErr
		}

		log.Printf("Retryable error on attempt %d: %v", attempt+1, lastErr)

		if attempt == config.MaxRetries {
			break
		}

		// wait_time = base_delay * (multiplier ^ attempt_number)
		delay := time.Duration(float64(config.BaseDelay) * math.Pow(config.Multiplier, float64(attempt)))
		if delay > config.MaxDelay {
			delay = config.MaxDelay
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
			continue
		}
	}

	return fmt.Errorf("operation failed after %d attempts: %w", config.MaxRetries+1, lastErr)
}
