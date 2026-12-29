package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ai-usage-tracker/api/internal/service"
)

// fakeStore guarda os eventos em memória, recusa event_id repetido
// ou falha com o erro configurado.
type fakeStore struct {
	saved    []service.Event
	err      error
	gotLimit int
	gotMonth time.Time
	gotCtx   context.Context
	gotID    string
}

func (f *fakeStore) Save(_ context.Context, event service.Event) error {
	if f.err != nil {
		return f.err
	}
	for _, saved := range f.saved {
		if saved.EventID == event.EventID {
			return service.ErrDuplicateEvent
		}
	}
	f.saved = append(f.saved, event)
	return nil
}

func (f *fakeStore) ListRecent(ctx context.Context, id string, limit int) ([]service.Event, error) {
	f.gotCtx, f.gotID, f.gotLimit = ctx, id, limit
	return f.saved, f.err
}

func (f *fakeStore) ListMonth(ctx context.Context, id string, month time.Time) ([]service.Event, error) {
	f.gotCtx, f.gotID, f.gotMonth = ctx, id, month
	return f.saved, f.err
}

const validBody = `{
	"event_id": "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
	"developer_id": "dev-123",
	"tool": "devin",
	"quantity": 12.5,
	"cost_usd": 28.13,
	"timestamp": "2025-12-15T10:30:00Z"
}`

func postEvent(store *fakeStore, body string) *httptest.ResponseRecorder {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	api := New(service.NewEvents(store), fakeDB{}, log)
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body)))
	return rec
}

func TestCreateEventSavesValidEvent(t *testing.T) {
	store := &fakeStore{}

	rec := postEvent(store, validBody)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, esperado 201; corpo: %s", rec.Code, rec.Body)
	}
	if len(store.saved) != 1 || store.saved[0].DeveloperID != "dev-123" {
		t.Errorf("eventos gravados = %+v, esperado um de dev-123", store.saved)
	}
}

func TestCreateEventAcceptsTrailingSpaces(t *testing.T) {
	rec := postEvent(&fakeStore{}, validBody+" \r\n\t ")

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, esperado 201; corpo: %s", rec.Code, rec.Body)
	}
}

func TestCreateEventRejectsDuplicate(t *testing.T) {
	store := &fakeStore{}
	postEvent(store, validBody)

	// Outra data e o ID em maiúsculas: continua sendo o mesmo evento.
	repeated := strings.NewReplacer("12-15", "12-10", "8f14e45f", "8F14E45F").Replace(validBody)
	rec := postEvent(store, repeated)

	if rec.Code != http.StatusConflict {
		t.Errorf("status = %d, esperado 409; corpo: %s", rec.Code, rec.Body)
	}
	if len(store.saved) != 1 {
		t.Errorf("eventos gravados = %d, esperado 1", len(store.saved))
	}
}

func TestCreateEventRejectsInvalidBody(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantFields []string
	}{
		{
			"vários campos inválidos",
			strings.NewReplacer(`"devin"`, `"chatgpt"`, `12.5`, `0`).Replace(validBody),
			[]string{"tool", "quantity"},
		},
		{"tipo errado", strings.Replace(validBody, `12.5`, `"doze"`, 1), []string{"quantity"}},
		{"JSON malformado", `{"event_id":`, []string{"body"}},
		{"corpo vazio", ``, []string{"body"}},
		{"dois objetos", validBody + validBody, []string{"body"}},
		{"texto depois do objeto", validBody + " lixo", []string{"body"}},
		{"chave sobrando", validBody + "}", []string{"body"}},
		{"objeto incompleto", strings.TrimSuffix(validBody, "}"), []string{"body"}},
		{"developer_id com barra", strings.Replace(validBody, "dev-123", "time/ana", 1), []string{"developer_id"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{}

			rec := postEvent(store, tt.body)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, esperado 400", rec.Code)
			}
			var got errorsResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("resposta não é JSON: %v", err)
			}
			if len(got.Errors) != len(tt.wantFields) {
				t.Fatalf("erros = %+v, esperado campos %v", got.Errors, tt.wantFields)
			}
			for i, field := range tt.wantFields {
				if got.Errors[i].Field != field {
					t.Errorf("campo %d = %q, esperado %q", i, got.Errors[i].Field, field)
				}
			}
			if len(store.saved) != 0 {
				t.Error("evento inválido não deveria ser gravado")
			}
		})
	}
}

func TestCreateEventHidesInternalError(t *testing.T) {
	rec := postEvent(&fakeStore{err: errors.New("senha do banco")}, validBody)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, esperado 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "senha") {
		t.Errorf("resposta expõe detalhe interno: %s", rec.Body)
	}
}
