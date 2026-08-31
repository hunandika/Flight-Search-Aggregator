package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"bookcabin-flight-search/internal/response"
	"bookcabin-flight-search/module/search/entity"
	"bookcabin-flight-search/module/search/internal/usecase"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// Handler exposes flight search HTTP endpoints.
type Handler struct {
	uc  usecase.SearchUsecase
	log *zap.Logger
}

func New(uc usecase.SearchUsecase, log *zap.Logger) *Handler {
	return &Handler{uc: uc, log: log}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/search", h.Search)
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	var req entity.SearchRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		response.Fail(w, http.StatusBadRequest, response.CodeValidationError, "invalid JSON body")
		return
	}

	if msg := validateRequest(req); msg != "" {
		response.Fail(w, http.StatusBadRequest, response.CodeValidationError, msg)
		return
	}

	sortBy := req.SortBy
	if sortBy == "" {
		sortBy = entity.SortBestValue
	}
	if !entity.ValidSortBy(sortBy) {
		response.Fail(w, http.StatusBadRequest, response.CodeValidationError, "invalid sort_by")
		return
	}

	criteria := req.ToCriteria()
	var filters entity.FilterOptions
	if req.Filters != nil {
		filters = req.Filters.ToOptions()
	}

	result, err := h.uc.Search(r.Context(), usecase.SearchInput{
		Criteria: criteria,
		Filters:  filters,
		SortBy:   sortBy,
	})
	if err != nil {
		h.log.Error("search failed", zap.Error(err))
		response.Fail(w, http.StatusInternalServerError, response.CodeInternalError, "search failed")
		return
	}
	response.JSON(w, http.StatusOK, result)
}

func validateRequest(req entity.SearchRequest) string {
	if strings.TrimSpace(req.Origin) == "" {
		return "origin is required"
	}
	if strings.TrimSpace(req.Destination) == "" {
		return "destination is required"
	}
	if strings.TrimSpace(req.DepartureDate) == "" {
		return "departure_date is required"
	}
	if _, err := time.Parse("2006-01-02", req.DepartureDate); err != nil {
		return "departure_date must be YYYY-MM-DD"
	}
	if req.ReturnDate != nil && strings.TrimSpace(*req.ReturnDate) != "" {
		ret, err := time.Parse("2006-01-02", strings.TrimSpace(*req.ReturnDate))
		if err != nil {
			return "return_date must be YYYY-MM-DD"
		}
		dep, _ := time.Parse("2006-01-02", req.DepartureDate)
		if ret.Before(dep) {
			return "return_date must be on or after departure_date"
		}
	}
	if req.Passengers < 0 {
		return "passengers must be >= 0"
	}
	if !entity.ValidCabinClass(req.CabinClass) {
		return "invalid cabin_class"
	}
	return ""
}
