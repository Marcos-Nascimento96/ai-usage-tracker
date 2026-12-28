package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"ai-usage-tracker/api/internal/handler"
	"ai-usage-tracker/api/internal/repository"
	"ai-usage-tracker/api/internal/service"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("API encerrada", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	// Região e credenciais vêm das variáveis AWS_* padrão do SDK.
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		return err
	}
	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		// Sem endpoint definido, o SDK usa a AWS real.
		if endpoint := os.Getenv("DYNAMODB_ENDPOINT"); endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
	})
	events := repository.NewEvents(
		client,
		getenv("TABLE_NAME", "usage-events"),
		getenv("EVENT_IDS_TABLE_NAME", "usage-event-ids"),
	)

	server := &http.Server{
		Addr:              ":" + getenv("PORT", "8080"),
		Handler:           handler.New(service.NewEvents(events), events, log),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Info("API no ar", "addr", server.Addr)
	return server.ListenAndServe()
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
