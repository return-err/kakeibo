package router

import (
	"net/http"

	"github.com/return-err/kakeibo/internal/handler"
)

func InitRouter(h *handler.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/journal-entry", h.Create)
	mux.HandleFunc("GET /api/journal-entry/{id}", h.HandleGet)

	return mux
}
