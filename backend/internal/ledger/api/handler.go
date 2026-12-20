package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/return-err/kakeibo/internal/ledger/app"
	"github.com/return-err/kakeibo/internal/ledger/domain"
	"github.com/shopspring/decimal"
)

type createLineRequest struct {
	AccountID string          `json:"account_id"`
	Debit     decimal.Decimal `json:"debit"`
	Credit    decimal.Decimal `json:"credit"`
}

type createEntryRequest struct {
	TransactionDate string              `json:"transaction_date"`
	Description     string              `json:"description"`
	Lines           []createLineRequest `json:"lines"`
}

type Handler struct {
	entries *app.EntryService
}

func NewHandler(entries *app.EntryService) *Handler {
	return &Handler{entries: entries}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req createEntryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "required format"})
		return
	}

	date, err := time.Parse("2006-01-02", req.TransactionDate)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "transaction_date must be YYYY-MM-DD"})
		return
	}

	cmd := app.RecordEntryCommand{
		Date:        date,
		Description: req.Description,
	}
	for _, l := range req.Lines {
		cmd.Lines = append(cmd.Lines, app.LineInput{
			AccountID: l.AccountID,
			Debit:     l.Debit,
			Credit:    l.Credit,
		})
	}

	id, err := h.entries.Record(r.Context(), cmd)
	if err != nil {
		if errors.Is(err, domain.ErrInvalid) {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
			return
		}
		log.Println("record journal entry:", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server error"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
