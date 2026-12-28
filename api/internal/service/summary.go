package service

import (
	"math"
	"time"
)

// MonthLayout é o formato de mês usado na API, ex.: 2026-12.
const MonthLayout = "2006-01"

// Summary é o consumo de uma pessoa em um mês.
type Summary struct {
	DeveloperID  string               `json:"developer_id"`
	Month        string               `json:"month"`
	TotalCostUSD float64              `json:"total_cost_usd"`
	TotalEvents  int                  `json:"total_events"`
	ByTool       map[string]ToolUsage `json:"by_tool"`
	LastActivity time.Time            `json:"last_activity"`
}

// ToolUsage é o consumo de uma ferramenta dentro do resumo.
type ToolUsage struct {
	Quantity float64 `json:"quantity"`
	CostUSD  float64 `json:"cost_usd"`
	Events   int     `json:"events"`
}

// summarize soma os eventos de um mês, no total e por ferramenta.
func summarize(developerID string, month time.Time, events []Event) Summary {
	summary := Summary{
		DeveloperID: developerID,
		Month:       month.Format(MonthLayout),
		TotalEvents: len(events),
		ByTool:      make(map[string]ToolUsage),
	}
	for _, event := range events {
		summary.TotalCostUSD += event.CostUSD

		usage := summary.ByTool[event.Tool]
		usage.Quantity += event.Quantity
		usage.CostUSD += event.CostUSD
		usage.Events++
		summary.ByTool[event.Tool] = usage

		if event.Timestamp.After(summary.LastActivity) {
			summary.LastActivity = event.Timestamp
		}
	}

	// Arredonda só no final, para não acumular erro a cada soma.
	summary.TotalCostUSD = round(summary.TotalCostUSD, 2)
	for tool, usage := range summary.ByTool {
		usage.CostUSD = round(usage.CostUSD, 2)
		usage.Quantity = round(usage.Quantity, 6)
		summary.ByTool[tool] = usage
	}
	return summary
}

// round elimina os resíduos de float64, como 0.1 + 0.2 = 0.30000000000000004.
func round(value float64, places int) float64 {
	factor := math.Pow10(places)
	return math.Round(value*factor) / factor
}
