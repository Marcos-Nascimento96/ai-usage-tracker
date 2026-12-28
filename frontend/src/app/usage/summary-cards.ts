import { CurrencyPipe, DatePipe } from '@angular/common';
import { Component, input } from '@angular/core';
import { Summary } from './usage.models';

@Component({
  selector: 'app-summary-cards',
  imports: [CurrencyPipe, DatePipe],
  template: `
    <dl class="cards">
      <div>
        <dt>Custo total</dt>
        <dd>{{ summary().total_cost_usd | currency: 'USD' }}</dd>
      </div>
      <div>
        <dt>Total de eventos</dt>
        <dd>{{ summary().total_events }}</dd>
      </div>
      <div>
        <dt>Última atividade (UTC)</dt>
        <dd>{{ summary().last_activity | date: 'dd/MM/yyyy HH:mm' : 'UTC' }}</dd>
      </div>
    </dl>
  `,
})
export class SummaryCards {
  readonly summary = input.required<Summary>();
}
