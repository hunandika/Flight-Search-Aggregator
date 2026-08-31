package response

import (
	"encoding/json"
	"net/http"
)

// Meta holds pagination metadata.
type Meta struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Total   int64 `json:"total"`
}

type dataBody struct {
	Data any `json:"data"`
}

type listBody struct {
	Data any  `json:"data"`
	Meta Meta `json:"meta"`
}

// JSON writes a raw JSON response.
func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// OK writes a 200 success envelope.
func OK(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, dataBody{Data: data})
}

// Created writes a 201 success envelope.
func Created(w http.ResponseWriter, data any) {
	JSON(w, http.StatusCreated, dataBody{Data: data})
}

// OKList writes a 200 success envelope with pagination meta.
func OKList(w http.ResponseWriter, data any, meta Meta) {
	JSON(w, http.StatusOK, listBody{Data: data, Meta: meta})
}

// NoContent writes a 204 response.
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}
