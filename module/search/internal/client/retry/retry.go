package retry

import (
	"context"
	"errors"
	"time"

	"bookcabin-flight-search/module/search/entity"
	"bookcabin-flight-search/module/search/internal/usecase"
	"bookcabin-flight-search/module/search/util"

	"go.uber.org/zap"
)

const (
	maxAttempts    = 3
	initialBackoff = 20 * time.Millisecond
)

// Provider retries inner Search on transient provider failures.
type Provider struct {
	provider usecase.FlightProvider
	log      *zap.Logger
}

func New(provider usecase.FlightProvider, log *zap.Logger) usecase.FlightProvider {
	return &Provider{provider: provider, log: log}
}

func (r *Provider) Name() string {
	return r.provider.Name()
}

func (r *Provider) Search(ctx context.Context, criteria entity.SearchCriteria) ([]entity.Flight, error) {
	var lastErr error
	for attempt := range maxAttempts {
		flights, err := r.provider.Search(ctx, criteria)
		if err == nil {
			return flights, nil
		}
		lastErr = err
		r.log.Warn("provider search failed",
			zap.String("provider", r.provider.Name()),
			zap.Int("attempt", attempt+1),
			zap.Int("max_attempts", maxAttempts),
			zap.Error(err),
		)
		if !errors.Is(err, util.ErrProviderUnavailable) || attempt == maxAttempts-1 {
			break
		}
		if err := sleepBackoff(ctx, attempt); err != nil {
			return nil, err
		}
	}
	if lastErr != nil {
		r.log.Warn("provider search exhausted retries",
			zap.String("provider", r.provider.Name()),
			zap.Error(lastErr),
		)
	}
	return nil, lastErr
}

func sleepBackoff(ctx context.Context, attempt int) error {
	d := initialBackoff * time.Duration(1<<attempt)
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
