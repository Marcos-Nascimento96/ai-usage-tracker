#!/usr/bin/env bash
# Popula o sistema pela API: 18 eventos válidos, 3 inválidos e 1 duplicado.
# Cada execução cria eventos novos. Para zerar os dados: docker compose down
set -euo pipefail

API_URL="${API_URL:-http://localhost:8080}"
NOW=$(date +%s)
count=0
last_event=""

# Data em UTC, N horas atrás. O "date" do Linux usa -d e o do macOS usa -r.
hours_ago() {
  local seconds=$((NOW - $1 * 3600)) format="+%Y-%m-%dT%H:%M:%SZ"
  date -u -d "@$seconds" "$format" 2>/dev/null || date -u -r "$seconds" "$format"
}

# Envia um corpo e interrompe o seed se o status não for o esperado.
post() {
  local expected=$1 body=$2 response status
  response=$(curl -sS -w '\n%{http_code}' -X POST "$API_URL/events" \
    -H 'Content-Type: application/json' -d "$body")
  status=${response##*$'\n'}
  echo "$status ${response%%$'\n'*}"
  if [ "$status" != "$expected" ]; then
    echo "Esperado: $expected" >&2
    exit 1
  fi
}

# Uso: event <horas atrás> <developer> <tool> <quantity> <cost_usd>
event() {
  count=$((count + 1))
  local id
  id=$(printf '%08x-0000-4000-8000-%012x' "$NOW" "$count")
  last_event="{\"event_id\":\"$id\",\"developer_id\":\"$2\",\"tool\":\"$3\",\"quantity\":$4,\"cost_usd\":$5,\"timestamp\":\"$(hours_ago "$1")\"}"
  post 201 "$last_event"
}

echo "== Eventos válidos (201) =="
# As datas são relativas a hoje, para a tela sempre ter dados recentes.
event 1    dev-123 devin   12.5   28.13
event 3    dev-123 copilot 15     0.60
event 6    dev-123 bedrock 52000  19.84
event 28   dev-123 devin   4      9.00
event 50   dev-123 copilot 40     1.60
event 800  dev-123 devin   8.5    19.13
event 850  dev-123 bedrock 100000 38.24
event 1500 dev-123 copilot 120    4.80

event 2    dev-456 copilot 60     2.40
event 5    dev-456 copilot 25     1.00
event 30   dev-456 bedrock 8000   3.05
event 820  dev-456 devin   2      4.50
event 900  dev-456 copilot 200    8.00

event 4    dev-789 bedrock 250000 95.60
event 27   dev-789 bedrock 1200   0.0046
event 52   dev-789 devin   20     45.00
event 810  dev-789 bedrock 90000  34.41
event 1600 dev-789 devin   6      13.50

echo
echo "== Eventos inválidos (400) =="
post 400 '{"event_id":"abc","developer_id":"dev-123","tool":"chatgpt","quantity":0,"cost_usd":1,"timestamp":"2026-12-15T10:30:00Z"}'
post 400 '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"","tool":"devin","quantity":1,"cost_usd":-5,"timestamp":"2099-01-01T00:00:00Z"}'
post 400 '{}'

echo
echo "== Evento duplicado (409) =="
post 409 "$last_event"

echo
echo "Pronto: $count eventos criados. Veja http://localhost:4200 com dev-123, dev-456 ou dev-789."
