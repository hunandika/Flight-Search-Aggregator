package usecase

import (
	"context"
	"sync"
	"time"

	"bookcabin-flight-search/module/search/entity"
	"bookcabin-flight-search/module/search/util"
)

// SearchUsecase is the flight search business API.
type SearchUsecase interface {
	Search(ctx context.Context, in SearchInput) (*entity.SearchResult, error)
}

// SearchInput is the usecase input for flight search.
type SearchInput struct {
	Criteria entity.SearchCriteria
	Filters  entity.FilterOptions
	SortBy   string
}

// FlightProvider is an airline search data source.
type FlightProvider interface {
	Name() string
	Search(ctx context.Context, criteria entity.SearchCriteria) ([]entity.Flight, error)
}

// FlightAggregator fans out search to all providers in parallel.
type FlightAggregator interface {
	SearchAll(ctx context.Context, criteria entity.SearchCriteria) ([]entity.Flight, entity.ProviderStats)
}

// SearchCache stores aggregated search results with TTL.
type SearchCache interface {
	Get(criteria entity.SearchCriteria) ([]entity.Flight, entity.ProviderStats, bool)
	Set(criteria entity.SearchCriteria, flights []entity.Flight, stats entity.ProviderStats)
}

const CacheTTL = 60 * time.Second // fixed 60s; env/Redis if ops need a knob

// Usecase orchestrates aggregation, optional filters, and sort.
type Usecase struct {
	agg   FlightAggregator
	cache SearchCache
}

func New(agg FlightAggregator, cache SearchCache) SearchUsecase {
	return &Usecase{agg: agg, cache: cache}
}

// searchFlights runs one direction
func (u *Usecase) searchFlights(ctx context.Context, criteria entity.SearchCriteria, filters entity.FilterOptions, sortBy string) ([]entity.Flight, entity.ProviderStats, bool) {
	flights, providerStats, cacheHit := u.cache.Get(criteria)
	if !cacheHit {
		flights, providerStats = u.agg.SearchAll(ctx, criteria)
		if providerStats.Succeeded > 0 {
			u.cache.Set(criteria, flights, providerStats)
		}
	}

	flights = util.FilterFlights(flights, filters)
	util.SortFlights(flights, sortBy)
	if flights == nil {
		flights = []entity.Flight{}
	}
	return flights, providerStats, cacheHit
}

func (u *Usecase) Search(ctx context.Context, in SearchInput) (*entity.SearchResult, error) {
	startedAt := time.Now()
	outboundCriteria := in.Criteria.OutboundCriteria()

	if !in.Criteria.IsRoundTrip() {
		outboundFlights, providerStats, cacheHit := u.searchFlights(ctx, outboundCriteria, in.Filters, in.SortBy)
		return &entity.SearchResult{
			SearchCriteria: in.Criteria,
			Metadata: entity.SearchMetadata{
				TotalResults:       len(outboundFlights),
				ProvidersQueried:   providerStats.Queried,
				ProvidersSucceeded: providerStats.Succeeded,
				ProvidersFailed:    providerStats.Failed,
				SearchTimeMs:       time.Since(startedAt).Milliseconds(),
				CacheHit:           cacheHit,
			},
			OutboundFlights: outboundFlights,
			ReturnFlights:   []entity.Flight{},
		}, nil
	}

	var (
		outboundFlights []entity.Flight
		returnFlights   []entity.Flight
		outboundStats   entity.ProviderStats
		returnStats     entity.ProviderStats
		outboundCached  bool
		returnCached    bool
	)
	returnCriteria := in.Criteria.ReturnCriteria()
	var waitGroup sync.WaitGroup
	waitGroup.Add(2)

	go func() {
		defer waitGroup.Done()
		outboundFlights, outboundStats, outboundCached = u.searchFlights(ctx, outboundCriteria, in.Filters, in.SortBy)
	}()
	go func() {
		defer waitGroup.Done()
		returnFlights, returnStats, returnCached = u.searchFlights(ctx, returnCriteria, in.Filters, in.SortBy)
	}()
	waitGroup.Wait()

	return &entity.SearchResult{
		SearchCriteria: in.Criteria,
		Metadata: entity.SearchMetadata{
			TotalResults:       len(outboundFlights) + len(returnFlights),
			ProvidersQueried:   outboundStats.Queried + returnStats.Queried,
			ProvidersSucceeded: outboundStats.Succeeded + returnStats.Succeeded,
			ProvidersFailed:    outboundStats.Failed + returnStats.Failed,
			SearchTimeMs:       time.Since(startedAt).Milliseconds(),
			CacheHit:           outboundCached && returnCached,
		},
		OutboundFlights: outboundFlights,
		ReturnFlights:   returnFlights,
	}, nil
}
