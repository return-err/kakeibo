package api

import (
	"net/http"
	"time"
)

type accountResponse struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	ParentID    string `json:"parent_id,omitempty"`
	Selecatable bool   `json:"selectable"`
}

func (h *Handler) ListAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := h.entries.ListAccounts(r.Context())
	if err != nil {
		writeError(w, "list accounts", err)
		return
	}
	resp := make([]accountResponse, 0, len(accounts))
	for _, a := range accounts {
		resp = append(resp, accountResponse{ID: a.ID, Code: a.Code, Name: a.Name, Type: a.Type, ParentID: a.ParentID, Selecatable: a.Selectable})
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) ListEntries(w http.ResponseWriter, r *http.Request) {
	month, err := time.Parse("2006-01", r.URL.Query().Get("month"))
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "month must be YYYY-MM"})
		return
	}
	entries, err := h.entries.ListMonth(r.Context(), month.Year(), month.Month())
	if err != nil {
		writeError(w, "list journal entries", err)
		return
	}
	resp := make([]entryResponse, 0, len(entries))
	for _, e := range entries {
		resp = append(resp, toEntryResponse(e))
	}
	writeJSON(w, http.StatusOK, resp)
}
