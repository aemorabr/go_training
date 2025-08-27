package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/example/go_training/12_api_docker/models"
	"github.com/example/go_training/12_api_docker/store"
)

type Handlers struct {
	Store *store.Store
}

func New(s *store.Store) *Handlers { return &Handlers{Store: s} }

func (h *Handlers) Messages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodPost:
		var m models.Msg
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		out := h.Store.Create(m)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(out)
	case http.MethodGet:
		json.NewEncoder(w).Encode(h.Store.List())
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handlers) Message(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := strings.TrimPrefix(r.URL.Path, "/messages/")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if out, ok := h.Store.Get(id); ok {
			json.NewEncoder(w).Encode(out)
			return
		}
		http.Error(w, "not found", http.StatusNotFound)
	case http.MethodPut:
		var m models.Msg
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if out, ok := h.Store.Update(id, m); ok {
			json.NewEncoder(w).Encode(out)
			return
		}
		http.Error(w, "not found", http.StatusNotFound)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
