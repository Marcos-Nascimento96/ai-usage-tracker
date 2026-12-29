package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ai-usage-tracker/api/internal/service"
)

func get(store *fakeStore, path string) *httptest.ResponseRecorder {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	api := New(service.NewEvents(store), fakeDB{}, log)
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func storeWithEvent() *fakeStore {
	return &fakeStore{saved: []service.Event{{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    2,
		CostUSD:     4.5,
		Timestamp:   time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC),
	}}}
}

func TestQueriesStatus(t *testing.T) {
	tests := []struct {
		name  string
		store *fakeStore
		path  string
		want  int
	}{
		{"lista com dados", storeWithEvent(), "/developers/dev-123/events", 200},
		{"lista sem dados", &fakeStore{}, "/developers/dev-123/events", 404},
		{"limit máximo", storeWithEvent(), "/developers/dev-123/events?limit=100", 200},
		{"limit acima do máximo", storeWithEvent(), "/developers/dev-123/events?limit=101", 400},
		{"limit zero", storeWithEvent(), "/developers/dev-123/events?limit=0", 400},
		{"limit não numérico", storeWithEvent(), "/developers/dev-123/events?limit=abc", 400},
		{"resumo com dados", storeWithEvent(), "/developers/dev-123/summary?month=2026-12", 200},
		{"resumo sem dados", &fakeStore{}, "/developers/dev-123/summary?month=2026-12", 404},
		{"mês em texto", storeWithEvent(), "/developers/dev-123/summary?month=abc", 400},
		{"mês inexistente", storeWithEvent(), "/developers/dev-123/summary?month=2026-13", 400},
		{"lista com ID inválido", storeWithEvent(), "/developers/time%2Fana/events", 400},
		{"resumo com ID inválido", storeWithEvent(), "/developers/jo%C3%A3o/summary", 400},
		{"ID só com espaços", storeWithEvent(), "/developers/%20/events", 400},
		{"ID com 101 caracteres", storeWithEvent(), "/developers/" + strings.Repeat("a", 101) + "/events", 400},
		{"banco lento na lista", &fakeStore{err: fmt.Errorf("query: %w", context.DeadlineExceeded)}, "/developers/dev-123/events", 503},
		{"banco lento no resumo", &fakeStore{err: fmt.Errorf("query: %w", context.DeadlineExceeded)}, "/developers/dev-123/summary", 503},
		{"falha do banco", &fakeStore{err: errors.New("timeout")}, "/developers/dev-123/summary", 500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if rec := get(tt.store, tt.path); rec.Code != tt.want {
				t.Errorf("status = %d, esperado %d; corpo: %s", rec.Code, tt.want, rec.Body)
			}
		})
	}
}

func TestQueriesUseDefaults(t *testing.T) {
	store := storeWithEvent()

	get(store, "/developers/dev-123/events")
	if store.gotLimit != 20 {
		t.Errorf("limit padrão = %d, esperado 20", store.gotLimit)
	}

	before := time.Now().UTC().Format(service.MonthLayout)
	get(store, "/developers/dev-123/summary")
	after := time.Now().UTC().Format(service.MonthLayout)
	if got := store.gotMonth.Format(service.MonthLayout); got != before && got != after {
		t.Errorf("mês padrão = %s, esperado o mês corrente %s", got, after)
	}
}

func TestQueriesTrimDeveloperID(t *testing.T) {
	for _, path := range []string{"/developers/%20dev-123%20/events", "/developers/%20dev-123%20/summary"} {
		store := storeWithEvent()

		get(store, path)

		if store.gotID != "dev-123" {
			t.Errorf("%s: ID consultado = %q, esperado dev-123", path, store.gotID)
		}
	}
}

func TestQueriesHaveTimeout(t *testing.T) {
	for _, path := range []string{"/developers/dev-123/events", "/developers/dev-123/summary"} {
		store := storeWithEvent()

		get(store, path)

		deadline, ok := store.gotCtx.Deadline()
		if !ok || time.Until(deadline) > queryTimeout {
			t.Errorf("%s: consulta sem o tempo limite", path)
		}
		if !errors.Is(store.gotCtx.Err(), context.Canceled) {
			t.Errorf("%s: contexto não foi cancelado ao terminar", path)
		}
	}
}

func TestListEventsBody(t *testing.T) {
	rec := get(storeWithEvent(), "/developers/dev-123/events")

	var got struct{ Items []map[string]any }
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("resposta não é JSON: %v", err)
	}
	if len(got.Items) != 1 || got.Items[0]["timestamp"] != "2026-12-15T10:30:00Z" {
		t.Errorf("itens = %v", got.Items)
	}
}
