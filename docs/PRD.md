# PRD: AI Usage Tracker

## Problema
Ferramentas de IA têm custo por uso. Sem um controle, cada pessoa desenvolvedora não sabe quanto consome.

## Objetivo
Registrar eventos de consumo e mostrar, por pessoa e por mês, quanto foi gasto e em qual ferramenta.

## Escopo
| # | História | Pronto quando |
|---|---|---|
| 1 | Ambiente e API com `/health` | `docker compose up` cria a tabela e `/health` responde 200 |
| 2 | Registrar evento | Válido responde 201; inválido responde 400 com todos os erros |
| 3 | Listar eventos e ver o resumo do mês | Ordem e totais corretos, com testes |
| 4 | Tela Angular e seed | Os dados do seed aparecem na tela |
| 5 | README e ensaio | O projeto roda a partir de um clone limpo |

Diferencial, feito depois dos essenciais: responder `409` para `event_id` repetido.

## Fora do escopo
Login, edição ou exclusão de eventos, paginação, OpenAPI e deploy em nuvem.

## Decisões
| Tema | Decisão | Motivo |
|---|---|---|
| Chave de partição | `developer_id` | Todas as consultas são por pessoa |
| Chave de ordenação | `event_key` = `timestamp#event_id` | Ordena por data, filtra por mês e diferencia eventos no mesmo instante |
| Evento duplicado | Tabela só de `event_id`, gravada na mesma transação | A chave dos eventos inclui data e pessoa, então não garante ID único |
| Datas | UTC em formato de tamanho fixo | A ordenação do DynamoDB é por texto |
| Mês sem dados | `404` | O case pede 404 para pessoa sem dados; a tela mostra "vazio" |
| `limit` inválido ou acima de 100 | `400` | Melhor avisar do que ajustar em silêncio |
| HTTP | `net/http` | Resolve sem dependência extra |
| Frontend e API | Proxy no nginx | Mesma origem no navegador, sem CORS |
| LocalStack | Versão fixa `4.9.2` | Versões novas exigem token de conta |

## Riscos
- **Prazo curto:** os essenciais vêm antes de qualquer diferencial.
- **Dados do LocalStack são temporários:** ao recriar o container, é preciso rodar o seed de novo.
