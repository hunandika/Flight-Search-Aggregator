package server

import (
	"net/http"

	appmw "bookcabin-flight-search/internal/middleware"
	"bookcabin-flight-search/internal/response"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// RouteRegistrar mounts domain HTTP routes onto a Chi router.
type RouteRegistrar interface {
	RegisterRoutes(r chi.Router)
}

// Handlers groups domain HTTP handlers.
type Handlers struct {
	Search RouteRegistrar
}

// New builds the Chi router with middleware and mounted routes.
func New(h Handlers, log *zap.Logger) http.Handler {
	r := chi.NewRouter()

	r.Use(appmw.RequestID)
	r.Use(appmw.Logger(log))
	r.Use(appmw.Recover(log))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		response.OK(w, map[string]string{"status": "ok"})
	})

	r.Route("/api/v1/flights", h.Search.RegisterRoutes)

	return r
}
