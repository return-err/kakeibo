package api

import (
	"encoding/json"
	"net/http"
)

type addAccountRequest struct {
	ParentID string `json:"parent_id"`
	Name     string `json:"name"`
}

func (h *Handler) AddAccount(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req addAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "required fromat"})
		return
	}
	id, err := h.entries.AddSubAccount(r.Context(), req.ParentID, req.Name)
	if err != nil {
		writeError(w, "add account", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}
