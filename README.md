# AI Usage Tracker

Registra o consumo de ferramentas de IA (Devin, Copilot e Bedrock) e mostra quanto cada pessoa desenvolvedora usou no mês.

- **API** em Go: recebe, valida e consulta eventos.
- **DynamoDB** no LocalStack: guarda os eventos, sem precisar de conta AWS.
- **Frontend** em Angular: tela de consulta por pessoa e mês.

## Como rodar

Você precisa do Git e do Docker, com as portas 4200, 4566 e 8080 livres.

```bash
git clone https://github.com/Marcos-Nascimento96/ai-usage-tracker.git
cd ai-usage-tracker
docker compose up --build
```

| Serviço | Endereço |
|---|---|
| Tela | http://localhost:4200 |
| API | http://localhost:8080 |

Em outro terminal, popule os dados de demonstração:

```bash
./scripts/seed.sh
```

No Windows, use o Git Bash. Pelo PowerShell: `& "C:\Program Files\Git\bin\bash.exe" scripts/seed.sh`

Depois consulte `dev-123`, `dev-456` ou `dev-789` na tela. As datas do seed são relativas ao dia em que ele roda, e cada execução soma eventos novos. Para zerar os dados, use `docker compose down` e suba de novo.

## Como testar

```bash
# API (Go 1.27+)
cd api && go test ./...

# Frontend (Node 22.12+)
cd frontend && npm ci && npm test -- --watch=false
```

Sem Go instalado, a partir da raiz do projeto:

```bash
docker run --rm $(docker build -q --target build api) go test ./...
```

Os testes cobrem a validação do evento, o cálculo do resumo, os status HTTP, a recusa de duplicados, a ordem da chave do DynamoDB, o service do Angular e os estados da tela.

## API

| Endpoint | Resposta |
|---|---|
| `POST /events` | `201` com o evento gravado, `400` com todos os erros de validação ou `409` se o `event_id` já existir |
| `GET /developers/{id}/events?limit=20` | Eventos do mais recente para o mais antigo. `limit` de 1 a 100 |
| `GET /developers/{id}/summary?month=2026-12` | Resumo do mês. Sem `month`, usa o mês corrente em UTC |
| `GET /health` | `200` se a API acessa a tabela, ou `503` |

As consultas respondem `404` quando não há dados, `400` quando o `developer_id` ou um parâmetro é inválido e `503` quando o banco demora mais de 5 segundos. O `POST /events` aceita um único objeto JSON por requisição.

Registrar um evento:

```bash
curl -i -X POST http://localhost:8080/events \
  -H 'Content-Type: application/json' \
  -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'
```

Repetir o mesmo comando responde `409`, porque o `event_id` já foi registrado.

Um evento inválido recebe todos os erros de uma vez:

```bash
curl -i -X POST http://localhost:8080/events \
  -H 'Content-Type: application/json' \
  -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"chatgpt","quantity":0,"cost_usd":1,"timestamp":"2026-12-15T10:30:00Z"}'
```

```json
{
  "errors": [
    { "field": "tool", "message": "deve ser um de: devin, copilot, bedrock" },
    { "field": "quantity", "message": "deve ser maior que 0" }
  ]
}
```

Consultar:

```bash
curl "http://localhost:8080/developers/dev-123/events?limit=2"
curl "http://localhost:8080/developers/dev-123/summary?month=2026-12"
```

## Organização do código

```
api/
  cmd/api/              configuração e inicialização
  internal/handler/     HTTP: rotas, parâmetros e status
  internal/service/     regras: validação e cálculo do resumo
  internal/repository/  acesso ao DynamoDB
frontend/src/app/
  app.ts                busca e estado da tela
  usage/                service, tipos e componentes de exibição
infra/localstack/       criação da tabela
scripts/                seed
docs/PRD.md             escopo e planejamento
```

O `service` não conhece HTTP nem DynamoDB. Ele define a interface de que precisa, e o `repository` a implementa. Por isso, os testes usam um repositório em memória.

## Modelagem do DynamoDB

### Tabela de eventos: `usage-events`

| Chave | Valor | Exemplo |
|---|---|---|
| Partição | `developer_id` | `dev-123` |
| Ordenação | `event_key` = `timestamp#event_id` | `2026-12-15T10:30:00.000000000Z#8f14e45f-...` |

**Por que essas chaves:** todas as consultas são de uma pessoa, e a data vem primeiro na chave de ordenação. Assim, esta tabela atende às três consultas do case, sem índice extra e sem `Scan`.

| Consulta | Como é feita |
|---|---|
| Gravar um evento | `TransactWriteItems`, junto com o ID (veja abaixo) |
| Listar os mais recentes | `Query` pela pessoa, em ordem decrescente e com limite |
| Eventos de um mês | `Query` pela pessoa com `begins_with(event_key, "2026-12")` |

- **`event_id` na chave:** diferencia eventos da mesma pessoa no mesmo instante.
- **Data em UTC e com tamanho fixo:** o DynamoDB ordena essa chave como texto, então tamanhos diferentes quebrariam a ordem.
- **Todas as páginas são lidas no resumo:** cada resposta do DynamoDB traz no máximo 1 MB.

### Tabela de IDs: `usage-event-ids`

Guarda só o `event_id`, que é a chave de partição, e serve para recusar eventos duplicados.

**Por que outra tabela:** o DynamoDB só garante unicidade pela chave completa. Na tabela de eventos, o mesmo `event_id` com outra data ou pessoa seria uma chave diferente e entraria de novo.

As duas gravações acontecem em uma transação, com a condição `attribute_not_exists(event_id)`. Se o ID já existir, nada é gravado e a API responde `409`. Consultar antes de gravar não bastaria, porque dois envios simultâneos poderiam passar pela consulta ao mesmo tempo.

## Decisões

| Decisão | Motivo |
|---|---|
| Mês calculado em UTC | Uma regra só para todos. Um evento às 22h do dia 30/11 em Brasília conta em dezembro |
| Resumo calculado a cada consulta | Simples e sempre correto. Com muito volume, eu guardaria totais por mês |
| Duplicado recusado com transação | Impede contar duas vezes, mesmo com envios simultâneos. Em troca, a escrita custa mais do que um `PutItem` |
| Arredondamento só no fim da soma | Arredondar cada evento faria sumir custos menores que um centavo |
| `404` para mês sem dados | Segue a regra do case para pessoa sem dados. A tela mostra uma mensagem, e não um erro |
| `400` para `limit` acima de 100 | Melhor avisar do que ajustar em silêncio |
| `quantity` e `cost_usd` entre 0.000001 e 1 trilhão (`cost_usd` pode ser 0) | O case não define limites, mas valores extremos são recusados pelo DynamoDB |
| `developer_id` com até 100 caracteres: letras sem acento, números, `.`, `_` e `-` (menos `.` e `..` sozinhos) | O ID vai na URL e na chave do DynamoDB. IDs longos causavam erro `500`, e IDs com barra não funcionavam pela tela |
| `timestamp` a partir do ano 0001 em UTC | Uma data que virava ano -1 era gravada e depois quebrava a listagem |
| Consultas com limite de 5 segundos | Sem ele, a API ficava presa quando o banco travava. É menor que os 10 segundos do nginx |
| `net/http`, sem framework | São quatro rotas, e a biblioteca padrão atende |
| Proxy no nginx | Tela e API ficam na mesma origem para o navegador, sem CORS |
| LocalStack fixado em `4.9.2` | A versão mais recente exige token de conta |

A API é configurada por variáveis de ambiente, definidas no `docker-compose.yml`: `PORT`, `TABLE_NAME`, `EVENT_IDS_TABLE_NAME`, `DYNAMODB_ENDPOINT` e as `AWS_*` padrão do SDK.

## Limitações e próximos passos

- **Tipo de dado errado:** um texto em `quantity`, por exemplo, retorna só esse erro, porque a leitura do JSON falha antes da validação.
- **Testes de integração:** o acesso ao DynamoDB foi verificado manualmente. Eu automatizaria com o LocalStack em um pipeline de CI.
- **Paginação:** a listagem mostra no máximo 100 eventos.
- **Desligamento:** falta o *graceful shutdown*. Eu usaria `server.Shutdown` ao receber `SIGTERM`, para concluir as requisições em andamento.
- **Documentação da API:** falta o OpenAPI. Os endpoints estão descritos só neste README.
- **Dados temporários:** o LocalStack perde os dados quando o container é recriado.
- **Autenticação:** qualquer pessoa pode consultar o consumo de outra. Em produção, seria obrigatório ter login e permissões.

## Como usei IA

Usei o **Claude Code** em todo o projeto. Propus trabalhar com um PRD, um plano de ação em pequenas histórias e Git em partes, para aprender durante o processo.

1. **Análise:** antes de criar qualquer arquivo, pedi o levantamento do case e o planejamento.
2. **PRD:** o escopo, o que fica de fora, as decisões e o critério de "pronto" de cada história estão em [docs/PRD.md](docs/PRD.md). Por causa do prazo, o plano caiu para cinco histórias.
3. **Implementação:** pedi uma história por vez. Cada uma tem sua branch, e tudo entrou na `main` por pull request. O código, os testes e esta documentação foram gerados pela IA, e os commits indicam a coautoria.
4. **Diferencial:** o `409` para evento duplicado veio depois dos essenciais.
5. **Verificação:** a IA rodou os testes e simulou falhas no ambiente. Em uma delas, a tela ficava presa em "Carregando" com a API parada, o que levou ao ajuste dos tempos limite do nginx. Eu testei a API pelo Insomnia e conferi os dados no DynamoDB pelo DataGrip.
6. **Revisão final:** pedi uma avaliação do projeto contra o case. Ela mostrou que números extremos causavam erro `500`, o que foi corrigido.

Não segui um SDD formal: o PRD e o critério de "pronto" fizeram o papel de especificação. As regras do projeto para a IA estão em [CLAUDE.md](CLAUDE.md).
