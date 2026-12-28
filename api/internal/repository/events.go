// Package repository concentra o acesso ao DynamoDB.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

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

// Events lê e grava eventos de consumo no DynamoDB.
type Events struct {
	client   *dynamodb.Client
	table    string
	idsTable string // guarda os event_id já registrados
}

func NewEvents(client *dynamodb.Client, table, idsTable string) *Events {
	return &Events{client: client, table: table, idsTable: idsTable}
}

// Ping confirma que o DynamoDB responde e que as tabelas existem.
func (r *Events) Ping(ctx context.Context) error {
	for _, table := range []string{r.table, r.idsTable} {
		_, err := r.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{
			TableName: aws.String(table),
		})
		if err != nil {
			return fmt.Errorf("consultar tabela %q: %w", table, err)
		}
	}
	return nil
}

// Save grava o evento e reserva o event_id em uma única transação: ou as duas
// gravações acontecem, ou nenhuma. Se o ID já existir, retorna ErrDuplicateEvent.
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
	_, err = r.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{Put: &types.Put{
				TableName: aws.String(r.idsTable),
				Item: map[string]types.AttributeValue{
					"event_id": &types.AttributeValueMemberS{Value: event.EventID},
				},
				ConditionExpression: aws.String("attribute_not_exists(event_id)"),
			}},
			{Put: &types.Put{
				TableName: aws.String(r.table),
				Item:      av,
			}},
		},
	})
	if isDuplicate(err) {
		return service.ErrDuplicateEvent
	}
	if err != nil {
		return fmt.Errorf("gravar evento %s: %w", event.EventID, err)
	}
	return nil
}

// isDuplicate informa se a transação foi cancelada porque o event_id já existia.
func isDuplicate(err error) bool {
	var canceled *types.TransactionCanceledException
	if !errors.As(err, &canceled) {
		return false
	}
	for _, reason := range canceled.CancellationReasons {
		if aws.ToString(reason.Code) == "ConditionalCheckFailed" {
			return true
		}
	}
	return false
}

// eventKey ordena por data; o event_id diferencia eventos no mesmo instante.
func eventKey(event service.Event) string {
	return event.Timestamp.UTC().Format(keyTimeLayout) + "#" + event.EventID
}

// ListRecent retorna até limit eventos, do mais recente para o mais antigo.
func (r *Events) ListRecent(ctx context.Context, developerID string, limit int) ([]service.Event, error) {
	out, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.table),
		KeyConditionExpression: aws.String("developer_id = :dev"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":dev": &types.AttributeValueMemberS{Value: developerID},
		},
		ScanIndexForward: aws.Bool(false), // ordem decrescente da chave
		Limit:            aws.Int32(int32(limit)),
	})
	if err != nil {
		return nil, fmt.Errorf("listar eventos de %q: %w", developerID, err)
	}
	return toEvents(out.Items)
}

// ListMonth retorna todos os eventos do mês.
func (r *Events) ListMonth(ctx context.Context, developerID string, month time.Time) ([]service.Event, error) {
	// A chave começa pela data, então o prefixo "2026-12" seleciona o mês.
	pages := dynamodb.NewQueryPaginator(r.client, &dynamodb.QueryInput{
		TableName:              aws.String(r.table),
		KeyConditionExpression: aws.String("developer_id = :dev AND begins_with(event_key, :month)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":dev":   &types.AttributeValueMemberS{Value: developerID},
			":month": &types.AttributeValueMemberS{Value: month.Format(service.MonthLayout)},
		},
	})

	// Cada resposta traz no máximo 1 MB: sem ler todas as páginas, o total sairia errado.
	var events []service.Event
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("consultar mês de %q: %w", developerID, err)
		}
		pageEvents, err := toEvents(page.Items)
		if err != nil {
			return nil, err
		}
		events = append(events, pageEvents...)
	}
	return events, nil
}

// toEvents converte os itens da tabela para o modelo da aplicação.
func toEvents(avs []map[string]types.AttributeValue) ([]service.Event, error) {
	var items []item
	if err := attributevalue.UnmarshalListOfMaps(avs, &items); err != nil {
		return nil, fmt.Errorf("ler eventos da tabela: %w", err)
	}
	events := make([]service.Event, len(items))
	for i, it := range items {
		events[i] = service.Event{
			EventID:     it.EventID,
			DeveloperID: it.DeveloperID,
			Tool:        it.Tool,
			Quantity:    it.Quantity,
			CostUSD:     it.CostUSD,
			Timestamp:   it.Timestamp,
		}
	}
	return events, nil
}
