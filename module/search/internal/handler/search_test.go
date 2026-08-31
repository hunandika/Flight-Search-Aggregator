package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"bookcabin-flight-search/module/search/entity"
	"bookcabin-flight-search/module/search/internal/usecase"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type stubUsecase struct {
	result *entity.SearchResult
	err    error
}

func (s *stubUsecase) Search(_ context.Context, _ usecase.SearchInput) (*entity.SearchResult, error) {
	return s.result, s.err
}

func TestSearch_OK(t *testing.T) {
	uc := &stubUsecase{result: &entity.SearchResult{
		SearchCriteria: entity.SearchCriteria{Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15", Passengers: 1, CabinClass: "economy"},
		Metadata:       entity.SearchMetadata{TotalResults: 0, ProvidersQueried: 4, CacheHit: false},
		OutboundFlights: []entity.Flight{},
		ReturnFlights:   []entity.Flight{},
	}}
	h := New(uc, zap.NewNop())
	r := chi.NewRouter()
	h.RegisterRoutes(r)

	body := `{"origin":"CGK","destination":"DPS","departure_date":"2025-12-15","passengers":1,"cabin_class":"economy"}`
	req := httptest.NewRequest(http.MethodPost, "/search", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	var got entity.SearchResult
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.SearchCriteria.Origin != "CGK" {
		t.Fatalf("%+v", got.SearchCriteria)
	}
}

func TestSearch_Validation(t *testing.T) {
	h := New(&stubUsecase{}, zap.NewNop())
	r := chi.NewRouter()
	h.RegisterRoutes(r)

	req := httptest.NewRequest(http.MethodPost, "/search", bytes.NewBufferString(`{"origin":"CGK"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rr.Code)
	}
}

func TestSearch_ValidationReturnDateBeforeDeparture(t *testing.T) {
	h := New(&stubUsecase{}, zap.NewNop())
	r := chi.NewRouter()
	h.RegisterRoutes(r)

	body := `{"origin":"CGK","destination":"DPS","departure_date":"2025-12-15","return_date":"2025-12-10"}`
	req := httptest.NewRequest(http.MethodPost, "/search", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestSearch_MalformedJSON(t *testing.T) {
	h := New(&stubUsecase{}, zap.NewNop())
	r := chi.NewRouter()
	h.RegisterRoutes(r)

	req := httptest.NewRequest(http.MethodPost, "/search", bytes.NewBufferString(`{`))
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rr.Code)
	}
}
