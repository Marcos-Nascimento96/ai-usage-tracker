import { CurrencyPipe, DatePipe, DecimalPipe } from '@angular/common';
import { Component, input } from '@angular/core';
import { TOOL_UNITS, UsageEvent } from './usage.models';

@Component({
  selector: 'app-events-table',
  imports: [CurrencyPipe, DatePipe, DecimalPipe],
  template: `
    <h2>Eventos mais recentes (todos os meses)</h2>
    <table>
      <thead>
        <tr>
          <th>Data (UTC)</th>
          <th>Ferramenta</th>
          <th>Quantidade</th>
          <th>Custo</th>
        </tr>
      </thead>
      <tbody>
        @for (event of events(); track event.event_id) {
          <tr>
            <td>{{ event.timestamp | date: 'dd/MM/yyyy HH:mm' : 'UTC' }}</td>
            <td>{{ event.tool }}</td>
            <td>{{ event.quantity | number }} {{ units[event.tool] }}</td>
            <td>{{ event.cost_usd | currency: 'USD' : 'symbol' : '1.2-4' }}</td>
          </tr>
        }
      </tbody>
    </table>
  `,
})
export class EventsTable {
  readonly events = input.required<UsageEvent[]>();
  protected readonly units = TOOL_UNITS;
}
