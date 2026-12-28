import { CurrencyPipe, DecimalPipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';
import { Summary, TOOL_UNITS, Tool } from './usage.models';

@Component({
  selector: 'app-tool-table',
  imports: [CurrencyPipe, DecimalPipe],
  template: `
    <h2>Por ferramenta</h2>
    <table>
      <thead>
        <tr>
          <th>Ferramenta</th>
          <th>Quantidade</th>
          <th>Custo</th>
          <th>Eventos</th>
        </tr>
      </thead>
      <tbody>
        @for (row of rows(); track row.tool) {
          <tr>
            <td>{{ row.tool }}</td>
            <td>{{ row.quantity | number }} {{ units[row.tool] }}</td>
            <td>{{ row.cost_usd | currency: 'USD' }}</td>
            <td>{{ row.events }}</td>
          </tr>
        }
      </tbody>
    </table>
  `,
})
export class ToolTable {
  readonly byTool = input.required<Summary['by_tool']>();
  protected readonly units = TOOL_UNITS;

  /** Só as ferramentas usadas no mês. */
  protected readonly rows = computed(() =>
    (Object.keys(TOOL_UNITS) as Tool[]).flatMap((tool) => {
      const usage = this.byTool()[tool];
      return usage ? [{ tool, ...usage }] : [];
    }),
  );
}
