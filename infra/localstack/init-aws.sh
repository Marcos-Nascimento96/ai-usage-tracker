#!/bin/bash
# Executado pelo LocalStack quando ele fica pronto: cria as tabelas.
set -euo pipefail

# IDs já registrados, para recusar eventos duplicados.
awslocal dynamodb create-table \
  --table-name "$EVENT_IDS_TABLE_NAME" \
  --attribute-definitions AttributeName=event_id,AttributeType=S \
  --key-schema AttributeName=event_id,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST

# Eventos. É a última porque o healthcheck do docker-compose.yml espera por ela.
awslocal dynamodb create-table \
  --table-name "$TABLE_NAME" \
  --attribute-definitions \
    AttributeName=developer_id,AttributeType=S \
    AttributeName=event_key,AttributeType=S \
  --key-schema \
    AttributeName=developer_id,KeyType=HASH \
    AttributeName=event_key,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST
