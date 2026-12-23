package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/return-err/kakeibo/internal/ledger/app"
	"github.com/shopspring/decimal"
)

type transferRequest struct {
	TransactionDate string          `json:"transaction_date"`
	Description     string          `json:"description"`
	FromAccountID   string          `json:"from_account_id"`
	ToAccountID     string          `json:"to_account_id"`
	Amount          decimal.Decimal `json:"amount"`
}

func (h *Handler) Transfer(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req transferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "required format"})
		return
	}
	date, err := time.Parse("2006-01-02", req.TransactionDate)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "transaction_date must be YYYY-MM-DD"})
		return
	}

	id, err := h.entries.Transfer(r.Context(), app.TransferCommand{
		Date:          date,
		Description:   req.Description,
		FromAccountID: req.FromAccountID,
		ToAccountID:   req.ToAccountID,
		Amount:        req.Amount,
	})
	if err != nil {
		writeError(w, "transfer", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}
