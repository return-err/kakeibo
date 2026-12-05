package handler

import "net/http"

func InitRouter(h *Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /expenses", h.CreateExpense)
	mux.HandleFunc("GET /expenses", h.ListExpenses)
	mux.HandleFunc("DELETE /expenses/{id}", h.DeleteExpense)
	mux.HandleFunc("GET /api/summary", h.Summary)

	return mux
}
