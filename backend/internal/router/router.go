package router

import (
	"net/http"

	"github.com/return-err/kakeibo/internal/ledger/api"
)

func InitRouter(entries *api.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/journal-entry", entries.Create)
	mux.HandleFunc("GET /api/journal-entry/{id}", entries.Get)

	return mux
}
