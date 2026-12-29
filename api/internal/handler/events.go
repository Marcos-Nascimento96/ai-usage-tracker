package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"ai-usage-tracker/api/internal/service"
)

const maxBodyBytes = 1 << 20 // 1 MiB

type errorsResponse struct {
	Errors []service.FieldError `json:"errors"`
}

func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) {
	var in service.EventInput
	body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(&in); err != nil {
		h.writeInvalid(w, decodeError(err))
		return
	}
	// Depois do objeto só pode haver espaços: a próxima leitura precisa dar EOF.
	if _, err := decoder.Token(); err != io.EOF {
		h.writeInvalid(w, service.FieldError{Field: "body", Message: "deve conter um único objeto JSON"})
		return
	}

	event, err := h.events.Register(r.Context(), in)
	var invalid *service.ValidationError
	if errors.As(err, &invalid) {
		h.writeInvalid(w, invalid.Fields...)
		return
	}
	if errors.Is(err, service.ErrDuplicateEvent) {
		h.writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		h.writeInternalError(w, "falha ao registrar evento", err)
		return
	}
	h.writeJSON(w, http.StatusCreated, event)
}

// decodeError explica por que o corpo não pôde ser lido.
func decodeError(err error) service.FieldError {
	var wrongType *json.UnmarshalTypeError
	if errors.As(err, &wrongType) && wrongType.Field != "" {
		return service.FieldError{Field: wrongType.Field, Message: "tipo de dado inválido"}
	}
	return service.FieldError{Field: "body", Message: "deve ser um JSON válido"}
}
