// Package repository concentra o acesso ao DynamoDB.
package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"ai-usage-tracker/api/internal/service"
)

// keyTimeLayout tem tamanho fixo porque o DynamoDB ordena a chave como texto.
const keyTimeLayout = "2006-01-02T15:04:05.000000000Z"

// item é o formato do evento na tabela.
type item struct {
	DeveloperID string    `dynamodbav:"developer_id"` // chave de partição
	EventKey    string    `dynamodbav:"event_key"`    // chave de ordenação
	EventID     string    `dynamodbav:"event_id"`
	Tool        string    `dynamodbav:"tool"`
	Quantity    float64   `dynamodbav:"quantity"`
	CostUSD     float64   `dynamodbav:"cost_usd"`
	Timestamp   time.Time `dynamodbav:"timestamp"`
}

// Events lê e grava eventos de consumo na tabela do DynamoDB.
type Events struct {
	client *dynamodb.Client
	table  string
}

func NewEvents(client *dynamodb.Client, table string) *Events {
	return &Events{client: client, table: table}
}

// Ping confirma que o DynamoDB responde e que a tabela existe.
func (r *Events) Ping(ctx context.Context) error {
	_, err := r.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(r.table),
	})
	if err != nil {
		return fmt.Errorf("consultar tabela %q: %w", r.table, err)
	}
	return nil
}

// Save grava o evento na tabela.
func (r *Events) Save(ctx context.Context, event service.Event) error {
	av, err := attributevalue.MarshalMap(item{
		DeveloperID: event.DeveloperID,
		EventKey:    eventKey(event),
		EventID:     event.EventID,
		Tool:        event.Tool,
		Quantity:    event.Quantity,
		CostUSD:     event.CostUSD,
		Timestamp:   event.Timestamp,
	})
	if err != nil {
		return fmt.Errorf("converter evento %s: %w", event.EventID, err)
	}
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.table),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("gravar evento %s: %w", event.EventID, err)
	}
	return nil
}

// eventKey ordena por data; o event_id diferencia eventos no mesmo instante.
func eventKey(event service.Event) string {
	return event.Timestamp.UTC().Format(keyTimeLayout) + "#" + event.EventID
}
