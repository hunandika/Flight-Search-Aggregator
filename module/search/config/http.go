package config

import (
	"bookcabin-flight-search/internal/server"
	"bookcabin-flight-search/module/search/internal/client/airasia"
	"bookcabin-flight-search/module/search/internal/client/batikair"
	"bookcabin-flight-search/module/search/internal/client/garuda"
	"bookcabin-flight-search/module/search/internal/client/lionair"
	"bookcabin-flight-search/module/search/internal/client/retry"
	"bookcabin-flight-search/module/search/internal/handler"
	"bookcabin-flight-search/module/search/internal/repository"
	"bookcabin-flight-search/module/search/internal/usecase"

	"go.uber.org/zap"
)

// Module is the search DI bundle.
type Module struct {
	Handler server.RouteRegistrar
}

// New wires providers (rate limit inside each client) → retry → aggregator → cache → usecase → handler.
func New(log *zap.Logger) *Module {
	plog := log.Named("provider")
	providers := []usecase.FlightProvider{
		retry.New(garuda.New(), plog),
		retry.New(lionair.New(), plog),
		retry.New(batikair.New(), plog),
		retry.New(airasia.New(), plog),
	}
	agg := usecase.NewAggregator(providers)
	cache := repository.NewCache(usecase.CacheTTL)
	uc := usecase.New(agg, cache)
	return &Module{
		Handler: handler.New(uc, log.Named("search")),
	}
}
