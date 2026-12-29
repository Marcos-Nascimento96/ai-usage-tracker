package service

import (
	"errors"
	"slices"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func ptr(v float64) *float64 { return &v }

func validInput() EventInput {
	return EventInput{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    ptr(12.5),
		CostUSD:     ptr(28.13),
		Timestamp:   "2026-12-15T10:30:00Z",
	}
}

func TestParseEventValid(t *testing.T) {
	tests := []struct {
		name   string
		change func(*EventInput)
	}{
		{"evento do enunciado", func(in *EventInput) {}},
		{"custo zero", func(in *EventInput) { in.CostUSD = ptr(0) }},
		{"timestamp igual ao instante atual", func(in *EventInput) { in.Timestamp = "2026-12-15T12:00:00Z" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := validInput()
			tt.change(&in)
			if _, err := parseEvent(in, now); err != nil {
				t.Errorf("erro inesperado: %v", err)
			}
		})
	}
}

func TestParseEventConvertsTimestampToUTC(t *testing.T) {
	in := validInput()
	in.Timestamp = "2026-12-15T07:30:00-03:00"

	event, err := parseEvent(in, now)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if got := event.Timestamp.Format(time.RFC3339); got != "2026-12-15T10:30:00Z" {
		t.Errorf("timestamp = %s, esperado 2026-12-15T10:30:00Z", got)
	}
}

func TestParseEventInvalid(t *testing.T) {
	tests := []struct {
		name       string
		change     func(*EventInput)
		wantFields []string
	}{
		{"event_id ausente", func(in *EventInput) { in.EventID = "" }, []string{"event_id"}},
		{"event_id não é UUID", func(in *EventInput) { in.EventID = "123" }, []string{"event_id"}},
		{"developer_id só com espaços", func(in *EventInput) { in.DeveloperID = "  " }, []string{"developer_id"}},
		{"tool desconhecida", func(in *EventInput) { in.Tool = "chatgpt" }, []string{"tool"}},
		{"quantity ausente", func(in *EventInput) { in.Quantity = nil }, []string{"quantity"}},
		{"quantity zero", func(in *EventInput) { in.Quantity = ptr(0) }, []string{"quantity"}},
		{"quantity grande demais", func(in *EventInput) { in.Quantity = ptr(1e200) }, []string{"quantity"}},
		{"quantity pequena demais", func(in *EventInput) { in.Quantity = ptr(1e-200) }, []string{"quantity"}},
		{"cost_usd grande demais", func(in *EventInput) { in.CostUSD = ptr(1e200) }, []string{"cost_usd"}},
		{"cost_usd pequeno demais", func(in *EventInput) { in.CostUSD = ptr(1e-200) }, []string{"cost_usd"}},
		{"cost_usd ausente", func(in *EventInput) { in.CostUSD = nil }, []string{"cost_usd"}},
		{"cost_usd negativo", func(in *EventInput) { in.CostUSD = ptr(-0.01) }, []string{"cost_usd"}},
		{"timestamp ausente", func(in *EventInput) { in.Timestamp = "" }, []string{"timestamp"}},
		{"timestamp em outro formato", func(in *EventInput) { in.Timestamp = "15/12/2026" }, []string{"timestamp"}},
		{"timestamp no futuro", func(in *EventInput) { in.Timestamp = "2026-12-15T12:00:01Z" }, []string{"timestamp"}},
		{
			"retorna todos os erros de uma vez",
			func(in *EventInput) { *in = EventInput{} },
			[]string{"event_id", "developer_id", "tool", "quantity", "cost_usd", "timestamp"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := validInput()
			tt.change(&in)

			_, err := parseEvent(in, now)

			var invalid *ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("erro = %v, esperado *ValidationError", err)
			}
			var got []string
			for _, f := range invalid.Fields {
				got = append(got, f.Field)
			}
			if !slices.Equal(got, tt.wantFields) {
				t.Errorf("campos = %v, esperado %v", got, tt.wantFields)
			}
		})
	}
}
