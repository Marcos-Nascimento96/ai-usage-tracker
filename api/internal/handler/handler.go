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
	mux.HandleFunc("GET /developers/{id}/events", h.listEvents)
	mux.HandleFunc("GET /developers/{id}/summary", h.monthSummary)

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

// writeInvalid responde 400 com a lista de erros.
func (h *Handler) writeInvalid(w http.ResponseWriter, errs ...service.FieldError) {
	h.writeJSON(w, http.StatusBadRequest, errorsResponse{errs})
}

// writeInternalError deixa o detalhe no log; o cliente recebe só uma mensagem genérica.
func (h *Handler) writeInternalError(w http.ResponseWriter, message string, err error) {
	h.log.Error(message, "error", err)
	h.writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro interno"})
}
