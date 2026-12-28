package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"ai-usage-tracker/api/internal/service"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

// eventItem omite o developer_id, que já está na URL.
type eventItem struct {
	EventID   string    `json:"event_id"`
	Tool      string    `json:"tool"`
	Quantity  float64   `json:"quantity"`
	CostUSD   float64   `json:"cost_usd"`
	Timestamp time.Time `json:"timestamp"`
}

type eventsResponse struct {
	Items []eventItem `json:"items"`
}

func (h *Handler) listEvents(w http.ResponseWriter, r *http.Request) {
	limit := defaultLimit
	if value := r.URL.Query().Get("limit"); value != "" {
		var err error
		limit, err = strconv.Atoi(value)
		if err != nil || limit < 1 || limit > maxLimit {
			h.writeInvalid(w, service.FieldError{Field: "limit", Message: "deve ser um número inteiro de 1 a 100"})
			return
		}
	}

	events, err := h.events.Recent(r.Context(), r.PathValue("id"), limit)
	if err != nil {
		h.writeQueryError(w, err)
		return
	}

	items := make([]eventItem, len(events))
	for i, e := range events {
		items[i] = eventItem{e.EventID, e.Tool, e.Quantity, e.CostUSD, e.Timestamp}
	}
	h.writeJSON(w, http.StatusOK, eventsResponse{items})
}

func (h *Handler) monthSummary(w http.ResponseWriter, r *http.Request) {
	month := time.Now().UTC()
	if value := r.URL.Query().Get("month"); value != "" {
		var err error
		month, err = time.Parse(service.MonthLayout, value)
		if err != nil {
			h.writeInvalid(w, service.FieldError{Field: "month", Message: "deve estar no formato AAAA-MM, ex.: 2026-12"})
			return
		}
	}

	summary, err := h.events.Summary(r.Context(), r.PathValue("id"), month)
	if err != nil {
		h.writeQueryError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, summary)
}

// writeQueryError responde 404 quando não há dados e 500 para falhas do banco.
func (h *Handler) writeQueryError(w http.ResponseWriter, err error) {
	if errors.Is(err, service.ErrNoData) {
		h.writeJSON(w, http.StatusNotFound, map[string]string{"error": service.ErrNoData.Error()})
		return
	}
	h.writeInternalError(w, "falha ao consultar eventos", err)
}
