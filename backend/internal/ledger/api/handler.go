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

type createEntryRequest struct {
	TransactionDate string              `json:"transaction_date"`
	Description     string              `json:"description"`
	Lines           []createLineRequest `json:"lines"`
}

type createLineRequest struct {
	AccountID string          `json:"account_id"`
	Debit     decimal.Decimal `json:"debit"`
	Credit    decimal.Decimal `json:"credit"`
}

type entryResponse struct {
	ID              string         `json:"id"`
	TransactionDate string         `json:"transaction_date"`
	Description     string         `json:"description"`
	Status          string         `json:"status"`
	Lines           []lineResponse `json:"lines"`
}

type lineResponse struct {
	AccountID   string          `json:"account_id"`
	AccountName string          `json:"account_name"`
	Debit       decimal.Decimal `json:"debit"`
	Credit      decimal.Decimal `json:"credit"`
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

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	view, err := h.entries.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		log.Println("get journal entry:", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server error"})
		return
	}

	resp := toEntryResponse(*view)
	writeJSON(w, http.StatusOK, resp)
}

func toEntryResponse(view app.EntryView) entryResponse {
	resp := entryResponse{
		ID:              view.ID,
		TransactionDate: view.Date.Format("2006-01-02"),
		Description:     view.Description,
		Status:          view.Status,
		Lines:           make([]lineResponse, 0, len(view.Lines)),
	}
	for _, l := range view.Lines {
		resp.Lines = append(resp.Lines, lineResponse{
			AccountID:   l.AccountID,
			AccountName: l.AccountName,
			Debit:       l.Debit,
			Credit:      l.Credit,
		})
	}
	return resp
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
