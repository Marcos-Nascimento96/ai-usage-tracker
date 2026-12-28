// Package handler traduz HTTP para as operações da aplicação.
package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"ai-usage-tracker/api/internal/service"
)

const healthTimeout = 2 * time.Second

// Pinger verifica se uma dependência está acessível.
type Pinger interface {
	Ping(ctx context.Context) error
}

type Handler struct {
	events *service.Events
	db     Pinger
	log    *slog.Logger
}

// New monta as rotas da API, já com o log de requisições.
func New(events *service.Events, db Pinger, log *slog.Logger) http.Handler {
	h := &Handler{events: events, db: db, log: log}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /events", h.createEvent)

	return logRequests(log, mux)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), healthTimeout)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		h.log.Error("health check falhou", "error", err)
		h.writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		h.log.Error("falha ao escrever resposta", "error", err)
	}
}
