package service

import (
	"context"
	"errors"
	"time"
)

// ErrNoData indica que a pessoa não tem eventos no período consultado.
var ErrNoData = errors.New("nenhum evento encontrado")

// ErrDuplicateEvent indica que o event_id já foi registrado.
var ErrDuplicateEvent = errors.New("evento já registrado")

// EventStore é o que as regras de negócio precisam do banco.
type EventStore interface {
	// Save grava o evento, ou retorna ErrDuplicateEvent se o event_id já existir.
	Save(ctx context.Context, event Event) error
	// ListRecent retorna até limit eventos, do mais recente para o mais antigo.
	ListRecent(ctx context.Context, developerID string, limit int) ([]Event, error)
	// ListMonth retorna todos os eventos do mês.
	ListMonth(ctx context.Context, developerID string, month time.Time) ([]Event, error)
}

// Events reúne as operações sobre eventos de consumo.
type Events struct {
	store EventStore
}

func NewEvents(store EventStore) *Events {
	return &Events{store: store}
}

// Register valida e grava um evento. Dados inválidos retornam *ValidationError
// e um event_id repetido retorna ErrDuplicateEvent.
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

// Recent lista os últimos eventos da pessoa, ou ErrNoData se não houver.
// Um developer_id inválido retorna *ValidationError.
func (s *Events) Recent(ctx context.Context, developerID string, limit int) ([]Event, error) {
	developerID, idErr := parseDeveloperID(developerID)
	if idErr != nil {
		return nil, &ValidationError{Fields: []FieldError{*idErr}}
	}
	events, err := s.store.ListRecent(ctx, developerID, limit)
	if err != nil {
		return nil, err
	}
	if len(events) == 0 {
		return nil, ErrNoData
	}
	return events, nil
}

// Summary resume o consumo da pessoa no mês, ou ErrNoData se não houver.
// Um developer_id inválido retorna *ValidationError.
func (s *Events) Summary(ctx context.Context, developerID string, month time.Time) (Summary, error) {
	developerID, idErr := parseDeveloperID(developerID)
	if idErr != nil {
		return Summary{}, &ValidationError{Fields: []FieldError{*idErr}}
	}
	events, err := s.store.ListMonth(ctx, developerID, month)
	if err != nil {
		return Summary{}, err
	}
	if len(events) == 0 {
		return Summary{}, ErrNoData
	}
	return summarize(developerID, month, events), nil
}
