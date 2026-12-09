package handler

import "net/http"

func InitRouter(h *Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/expenses", h.CreateExpense)
	mux.HandleFunc("GET /api/expenses", h.ListExpenses)
	mux.HandleFunc("DELETE /api/expenses/{id}", h.DeleteExpense)
	mux.HandleFunc("GET /api/summary", h.Summary)

	return mux
}
