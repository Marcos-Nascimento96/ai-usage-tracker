import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { forkJoin } from 'rxjs';
import { EventsTable } from './usage/events-table';
import { SummaryCards } from './usage/summary-cards';
import { ToolTable } from './usage/tool-table';
import { Summary, UsageEvent } from './usage/usage.models';
import { UsageService } from './usage/usage.service';

/** A tela está sempre em exatamente um destes estados. */
type State =
  | { status: 'idle' | 'loading' | 'empty' | 'error' }
  | { status: 'loaded'; summary: Summary | null; events: UsageEvent[] };

@Component({
  selector: 'app-root',
  imports: [FormsModule, SummaryCards, ToolTable, EventsTable],
  templateUrl: './app.html',
})
export class App {
  private readonly usage = inject(UsageService);

  protected readonly developerId = signal('');
  // Mês corrente em UTC, a mesma regra usada pela API.
  protected readonly month = signal(new Date().toISOString().slice(0, 7));
  protected readonly state = signal<State>({ status: 'idle' });

  protected search(): void {
    const developerId = this.developerId().trim();
    if (!developerId || !this.month()) {
      return;
    }

    this.state.set({ status: 'loading' });
    forkJoin({
      summary: this.usage.getSummary(developerId, this.month()),
      events: this.usage.getRecentEvents(developerId),
    }).subscribe({
      next: ({ summary, events }) =>
        this.state.set(
          events.length === 0 ? { status: 'empty' } : { status: 'loaded', summary, events },
        ),
      error: () => this.state.set({ status: 'error' }),
    });
  }
}
