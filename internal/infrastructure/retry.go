package infrastructure

import (
	"context"
	"time"
)

type RetryPolicy struct {
	Attempts     int
	InitialDelay time.Duration
	MaximumDelay time.Duration
}

func (p RetryPolicy) Do(ctx context.Context, fn func(context.Context) error) error {
	attempts := p.Attempts
	if attempts < 1 {
		attempts = 1
	}
	delay := p.InitialDelay
	var err error
	for i := 0; i < attempts; i++ {
		if err = fn(ctx); err == nil {
			return nil
		}
		if i+1 == attempts {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		delay *= 2
		if p.MaximumDelay > 0 && delay > p.MaximumDelay {
			delay = p.MaximumDelay
		}
	}
	return err
}
