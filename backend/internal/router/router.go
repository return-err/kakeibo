package router

import (
	"net/http"

	"github.com/return-err/kakeibo/internal/handler"
)

func InitRouter(h *handler.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/create", h.Create)

	return mux
}
