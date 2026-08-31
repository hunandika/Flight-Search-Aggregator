package usecase

import (
	"context"
	"sync"
	"time"

	"bookcabin-flight-search/module/search/entity"
)

const providerTimeout = 500 * time.Millisecond

// Aggregator fans out search to all providers in parallel.
type Aggregator struct {
	providers []FlightProvider
}

func NewAggregator(providers []FlightProvider) *Aggregator {
	return &Aggregator{providers: providers}
}

// SearchAll queries all providers and merges successful results.
func (a *Aggregator) SearchAll(ctx context.Context, criteria entity.SearchCriteria) ([]entity.Flight, entity.ProviderStats) {
	stats := entity.ProviderStats{Queried: len(a.providers)}
	if len(a.providers) == 0 {
		return nil, stats
	}

	type result struct {
		flights []entity.Flight
		err     error
	}

	ch := make(chan result, len(a.providers))
	var wg sync.WaitGroup
	for _, p := range a.providers {
		wg.Add(1)
		go func(prov FlightProvider) {
			defer wg.Done()
			pctx, cancel := context.WithTimeout(ctx, providerTimeout)
			defer cancel()
			flights, err := prov.Search(pctx, criteria)
			ch <- result{flights: flights, err: err}
		}(p)
	}
	wg.Wait()
	close(ch)

	var all []entity.Flight
	for r := range ch {
		if r.err != nil {
			stats.Failed++
			continue
		}
		stats.Succeeded++
		all = append(all, r.flights...)
	}
	return all, stats
}
