package service

import (
	"reflect"
	"testing"
	"time"
)

func TestSummarize(t *testing.T) {
	december := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	day := func(d int) time.Time { return time.Date(2026, 12, d, 10, 0, 0, 0, time.UTC) }

	// A data mais recente está no meio: o resultado não pode depender da ordem.
	events := []Event{
		{Tool: "devin", Quantity: 0.1, CostUSD: 0.1, Timestamp: day(3)},
		{Tool: "copilot", Quantity: 15, CostUSD: 0.6, Timestamp: day(20)},
		{Tool: "devin", Quantity: 0.2, CostUSD: 0.2, Timestamp: day(5)},
	}

	got := summarize("dev-123", december, events)

	want := Summary{
		DeveloperID:  "dev-123",
		Month:        "2026-12",
		TotalCostUSD: 0.9,
		TotalEvents:  3,
		ByTool: map[string]ToolUsage{
			"devin":   {Quantity: 0.3, CostUSD: 0.3, Events: 2},
			"copilot": {Quantity: 15, CostUSD: 0.6, Events: 1},
		},
		LastActivity: day(20),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("resumo =\n%+v\nesperado\n%+v", got, want)
	}
}

// Custos menores que um centavo não podem sumir na soma.
func TestSummarizeRoundsOnlyAtTheEnd(t *testing.T) {
	events := make([]Event, 10)
	for i := range events {
		events[i] = Event{Tool: "bedrock", Quantity: 100, CostUSD: 0.004}
	}

	got := summarize("dev-123", time.Time{}, events)

	if got.TotalCostUSD != 0.04 {
		t.Errorf("custo total = %v, esperado 0.04", got.TotalCostUSD)
	}
}
