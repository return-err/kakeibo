package main

import "net/http"

func initRouter(h *Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /expenses", h.CreateExpense)
	mux.HandleFunc("GET /expenses", h.ListExpenses)
	mux.HandleFunc("DELETE /expenses/{id}", h.DeleteExpenses)

	return mux
}
