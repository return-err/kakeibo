package api

import (
	"errors"
	"log"
	"net/http"

	"github.com/return-err/kakeibo/internal/ledger/domain"
)

func (h *Handler) Void(w http.ResponseWriter, r *http.Request) {
	if err := h.entries.Void(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, "void journal entry", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeError(w http.ResponseWriter, action string, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalid):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	default:
		log.Println(action+":", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server error"})
	}
}
