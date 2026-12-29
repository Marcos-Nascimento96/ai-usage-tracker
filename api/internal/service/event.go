// Package service contém as regras de negócio, sem depender de HTTP nem de banco.
package service

import (
	"regexp"
	"strings"
	"time"
)

// Event é um evento de consumo já validado.
type Event struct {
	EventID     string    `json:"event_id"`
	DeveloperID string    `json:"developer_id"`
	Tool        string    `json:"tool"`
	Quantity    float64   `json:"quantity"`
	CostUSD     float64   `json:"cost_usd"`
	Timestamp   time.Time `json:"timestamp"`
}

// EventInput são os dados recebidos, ainda não confiáveis.
// Os números são ponteiros para diferenciar "não enviado" de zero.
type EventInput struct {
	EventID     string   `json:"event_id"`
	DeveloperID string   `json:"developer_id"`
	Tool        string   `json:"tool"`
	Quantity    *float64 `json:"quantity"`
	CostUSD     *float64 `json:"cost_usd"`
	Timestamp   string   `json:"timestamp"`
}

// FieldError descreve o problema de um campo.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationError reúne todos os problemas encontrados em um evento.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	messages := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		messages[i] = f.Field + ": " + f.Message
	}
	return "evento inválido: " + strings.Join(messages, "; ")
}

const required = "é obrigatório"

// Faixa aceita para quantity e cost_usd. Valores extremos, como 1e200, são
// recusados pelo DynamoDB e virariam erro 500.
const (
	minNumber = 0.000001
	maxNumber = 1_000_000_000_000
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

// O developer_id vai na URL e na chave do DynamoDB, por isso só aceita
// caracteres que passam sem alteração pelo proxy e tem tamanho limitado.
var developerIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)

// parseDeveloperID remove os espaços das pontas e valida o ID. A mesma regra
// vale para gravar e consultar. "." e ".." são recusados porque, numa URL,
// significam "pasta atual" e "pasta anterior".
func parseDeveloperID(raw string) (string, *FieldError) {
	id := strings.TrimSpace(raw)
	switch {
	case id == "":
		return "", &FieldError{Field: "developer_id", Message: required}
	case !developerIDPattern.MatchString(id) || id == "." || id == "..":
		return "", &FieldError{Field: "developer_id", Message: "deve ter até 100 caracteres: letras sem acento, números, ponto, hífen ou underscore"}
	}
	return id, nil
}

// parseEvent valida todos os campos e só então monta o Event.
// Recebe o instante atual para que os testes não dependam do relógio.
func parseEvent(in EventInput, now time.Time) (Event, error) {
	var errs []FieldError
	add := func(field, message string) {
		errs = append(errs, FieldError{Field: field, Message: message})
	}

	eventID := strings.ToLower(in.EventID)
	if eventID == "" {
		add("event_id", required)
	} else if !uuidPattern.MatchString(eventID) {
		add("event_id", "deve ser um UUID válido")
	}

	developerID, idErr := parseDeveloperID(in.DeveloperID)
	if idErr != nil {
		errs = append(errs, *idErr)
	}

	switch in.Tool {
	case "devin", "copilot", "bedrock":
	default:
		add("tool", "deve ser um de: devin, copilot, bedrock")
	}

	if in.Quantity == nil {
		add("quantity", required)
	} else if *in.Quantity <= 0 {
		add("quantity", "deve ser maior que 0")
	} else if *in.Quantity < minNumber || *in.Quantity > maxNumber {
		add("quantity", "deve estar entre 0.000001 e 1 trilhão")
	}

	if in.CostUSD == nil {
		add("cost_usd", required)
	} else if *in.CostUSD < 0 {
		add("cost_usd", "deve ser maior ou igual a 0")
	} else if *in.CostUSD != 0 && (*in.CostUSD < minNumber || *in.CostUSD > maxNumber) {
		add("cost_usd", "deve ser 0 ou estar entre 0.000001 e 1 trilhão")
	}

	timestamp, err := time.Parse(time.RFC3339, in.Timestamp)
	if in.Timestamp == "" {
		add("timestamp", required)
	} else if err != nil {
		add("timestamp", "deve estar no formato ISO-8601, ex.: 2026-12-15T10:30:00Z")
	} else if timestamp.After(now) {
		add("timestamp", "não pode estar no futuro")
	} else if timestamp.UTC().Year() < 1 {
		// Ex.: 0001-01-01T00:00:00+01:00 cai no ano 0 em UTC. O ano -1 não pode
		// ser lido de volta do banco, e o ano 0 é anterior ao "zero" do Go.
		add("timestamp", "deve ser a partir do ano 0001 em UTC")
	}

	if len(errs) > 0 {
		return Event{}, &ValidationError{Fields: errs}
	}
	return Event{
		EventID:     eventID,
		DeveloperID: developerID,
		Tool:        in.Tool,
		Quantity:    *in.Quantity,
		CostUSD:     *in.CostUSD,
		Timestamp:   timestamp.UTC(),
	}, nil
}
