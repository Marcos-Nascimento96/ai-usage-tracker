export type Tool = 'devin' | 'copilot' | 'bedrock';

export interface ToolUsage {
  quantity: number;
  cost_usd: number;
  events: number;
}

export interface Summary {
  developer_id: string;
  month: string;
  total_cost_usd: number;
  total_events: number;
  by_tool: Partial<Record<Tool, ToolUsage>>;
  last_activity: string;
}

export interface UsageEvent {
  event_id: string;
  tool: Tool;
  quantity: number;
  cost_usd: number;
  timestamp: string;
}

/** O que cada ferramenta mede em `quantity`. */
export const TOOL_UNITS: Record<Tool, string> = {
  devin: 'ACUs',
  copilot: 'requisições',
  bedrock: 'tokens',
};
