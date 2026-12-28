#!/bin/bash
# Executado pelo LocalStack quando ele fica pronto: cria a tabela de eventos.
set -euo pipefail

awslocal dynamodb create-table \
  --table-name "$TABLE_NAME" \
  --attribute-definitions \
    AttributeName=developer_id,AttributeType=S \
    AttributeName=event_key,AttributeType=S \
  --key-schema \
    AttributeName=developer_id,KeyType=HASH \
    AttributeName=event_key,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST
