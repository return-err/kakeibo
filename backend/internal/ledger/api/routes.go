package api

import "net/http"

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/journal-entry", h.Create)
	mux.HandleFunc("GET /api/journal-entry/{id}", h.Get)
	mux.HandleFunc("POST /api/journal-entry/{id}/void", h.Void)
	mux.HandleFunc("POST /api/transfer", h.Transfer)
	mux.HandleFunc("GET /api/journal-entries", h.ListEntries)
	mux.HandleFunc("GET /api/accounts", h.ListAccounts)
	mux.HandleFunc("POST /api/accounts", h.AddAccount)

	return mux
}
