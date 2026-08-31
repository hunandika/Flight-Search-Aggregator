package retry

import (
	"context"
	"errors"
	"testing"
	"time"

	"bookcabin-flight-search/module/search/entity"
	"bookcabin-flight-search/module/search/util"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"
)

type stubProvider struct {
	name   string
	calls  int
	errs   []error
	flight entity.Flight
}

func (s *stubProvider) Name() string { return s.name }

func (s *stubProvider) Search(context.Context, entity.SearchCriteria) ([]entity.Flight, error) {
	s.calls++
	if len(s.errs) > 0 {
		err := s.errs[0]
		s.errs = s.errs[1:]
		return nil, err
	}
	return []entity.Flight{s.flight}, nil
}

func TestProvider_SucceedsAfterRetries(t *testing.T) {
	inner := &stubProvider{
		name: "AirAsia",
		errs: []error{util.ErrProviderUnavailable, util.ErrProviderUnavailable},
		flight: entity.Flight{ID: "ok"},
	}
	start := time.Now()
	p := New(inner, zaptest.NewLogger(t))
	flights, err := p.Search(context.Background(), entity.SearchCriteria{})
	if err != nil {
		t.Fatal(err)
	}
	if len(flights) != 1 || inner.calls != 3 {
		t.Fatalf("flights=%d calls=%d", len(flights), inner.calls)
	}
	if elapsed := time.Since(start); elapsed < 60*time.Millisecond {
		t.Fatalf("expected backoff delay, got %v", elapsed)
	}
}

func TestProvider_NoRetryOnOtherErrors(t *testing.T) {
	inner := &stubProvider{
		name: "Garuda",
		errs: []error{errors.New("boom")},
	}
	p := New(inner, zaptest.NewLogger(t))
	_, err := p.Search(context.Background(), entity.SearchCriteria{})
	if err == nil || err.Error() != "boom" {
		t.Fatalf("err=%v", err)
	}
	if inner.calls != 1 {
		t.Fatalf("calls=%d", inner.calls)
	}
}

func TestProvider_Exhausted(t *testing.T) {
	inner := &stubProvider{
		name: "AirAsia",
		errs: []error{
			util.ErrProviderUnavailable,
			util.ErrProviderUnavailable,
			util.ErrProviderUnavailable,
		},
	}
	p := New(inner, zap.NewNop())
	_, err := p.Search(context.Background(), entity.SearchCriteria{})
	if !errors.Is(err, util.ErrProviderUnavailable) {
		t.Fatalf("err=%v", err)
	}
	if inner.calls != 3 {
		t.Fatalf("calls=%d", inner.calls)
	}
}
