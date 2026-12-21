package api

import "net/http"

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/journal-entry", h.Create)
	mux.HandleFunc("GET /api/journal-entry/{id}", h.Get)

	return mux
}
