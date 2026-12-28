package repository

import (
	"testing"
	"time"

	"ai-usage-tracker/api/internal/service"
)

// Sem tamanho fixo, "10:30:00Z" ficaria depois de "10:30:00.5Z" na ordem de texto.
func TestEventKeyFollowsTimeOrder(t *testing.T) {
	base := time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC)
	earlier := eventKey(service.Event{EventID: "b", Timestamp: base})
	later := eventKey(service.Event{EventID: "a", Timestamp: base.Add(500 * time.Millisecond)})

	if earlier >= later {
		t.Errorf("chave %q deveria vir antes de %q", earlier, later)
	}
}
