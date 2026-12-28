package repository

import (
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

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

func TestIsDuplicate(t *testing.T) {
	canceled := func(code string) error {
		return &types.TransactionCanceledException{
			CancellationReasons: []types.CancellationReason{{Code: aws.String(code)}, {Code: aws.String("None")}},
		}
	}
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"sem erro", nil, false},
		{"event_id já existe", canceled("ConditionalCheckFailed"), true},
		{"cancelada por outro motivo", canceled("ThrottlingError"), false},
		{"falha de conexão", errors.New("timeout"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isDuplicate(tt.err); got != tt.want {
				t.Errorf("isDuplicate = %v, esperado %v", got, tt.want)
			}
		})
	}
}
