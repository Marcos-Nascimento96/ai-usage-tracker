package service

import (
	"context"
	"time"
)

// EventStore é o que as regras de negócio precisam do banco.
type EventStore interface {
	Save(ctx context.Context, event Event) error
}

// Events reúne as operações sobre eventos de consumo.
type Events struct {
	store EventStore
}

func NewEvents(store EventStore) *Events {
	return &Events{store: store}
}

// Register valida e grava um evento. Dados inválidos retornam *ValidationError.
func (s *Events) Register(ctx context.Context, in EventInput) (Event, error) {
	event, err := parseEvent(in, time.Now())
	if err != nil {
		return Event{}, err
	}
	if err := s.store.Save(ctx, event); err != nil {
		return Event{}, err
	}
	return event, nil
}
