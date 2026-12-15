package router

import (
	"net/http"

	"github.com/return-err/kakeibo/internal/handler"
)

func InitRouter(h *handler.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/journal-entrie", h.Create)
	mux.HandleFunc("GET /api/journal-entrie/{id}", h.Create)

	return mux
}
