package handler

import "net/http"

func InitRouter(h *Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/create", h.Create)

	return mux
}
