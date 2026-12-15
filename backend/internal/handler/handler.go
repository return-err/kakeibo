package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/return-err/kakeibo/internal/apperror"
	"github.com/return-err/kakeibo/internal/model"
	"github.com/return-err/kakeibo/internal/service"
	"github.com/return-err/kakeibo/internal/store"
)

type Handler struct {
	service *service.JournalService
}

func NewHandler(service *service.JournalService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req model.CreateEntryReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "required format"})
		return
	}

	id, err := h.service.Create(r.Context(), &req)
	if err != nil {
		if ve, ok := errors.AsType[*apperror.ValidationError](err); ok {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": ve.Msg})
			return
		}
		fmt.Println("create journal entry:", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server error"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (h *Handler) HandleGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	entry, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not fount"})
			return
		}
		fmt.Println("get journal entry:", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server error"})
		return
	}

	writeJSON(w, http.StatusOK, entry)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
