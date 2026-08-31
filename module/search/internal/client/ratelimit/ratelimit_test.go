package ratelimit

import (
	"context"
	"testing"
	"time"

	"bookcabin-flight-search/module/search/entity"
	"bookcabin-flight-search/module/search/internal/client/retry"
	"bookcabin-flight-search/module/search/util"

	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

type limitedProvider struct {
	lim    *rate.Limiter
	calls  int
	flight entity.Flight
}

func (p *limitedProvider) Name() string { return "AirAsia" }

func (p *limitedProvider) Search(ctx context.Context, _ entity.SearchCriteria) ([]entity.Flight, error) {
	if err := p.lim.Wait(ctx); err != nil {
		return nil, err
	}
	p.calls++
	if p.calls < 3 {
		return nil, util.ErrProviderUnavailable
	}
	return []entity.Flight{p.flight}, nil
}

func TestWait_WaitsWhenLimited(t *testing.T) {
	lim := rate.NewLimiter(1, 1)
	ctx := context.Background()
	if err := lim.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if err := lim.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed < 900*time.Millisecond {
		t.Fatalf("expected rate limit wait, got %v", elapsed)
	}
}

func TestRetry_EachAttemptAcquiresToken(t *testing.T) {
	inner := &limitedProvider{
		lim:    rate.NewLimiter(10, 10),
		flight: entity.Flight{ID: "ok"},
	}
	p := retry.New(inner, zap.NewNop())
	flights, err := p.Search(context.Background(), entity.SearchCriteria{})
	if err != nil {
		t.Fatal(err)
	}
	if len(flights) != 1 {
		t.Fatalf("flights=%d", len(flights))
	}
	if inner.calls != 3 {
		t.Fatalf("calls=%d want 3 (rate limit per attempt inside provider)", inner.calls)
	}
}

func TestLimiterFor(t *testing.T) {
	tests := []struct {
		name  string
		limit rate.Limit
		burst int
	}{
		{"Garuda Indonesia", 10, 5},
		{"Lion Air", 8, 4},
		{"Batik Air", 8, 4},
		{"AirAsia", 5, 3},
		{"Unknown Provider", 10, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lim := LimiterFor(tt.name)
			if lim.Limit() != tt.limit {
				t.Fatalf("limit=%v want %v", lim.Limit(), tt.limit)
			}
			if lim.Burst() != tt.burst {
				t.Fatalf("burst=%d want %d", lim.Burst(), tt.burst)
			}
		})
	}
}
