// Package repository concentra o acesso ao DynamoDB.
package repository

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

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
