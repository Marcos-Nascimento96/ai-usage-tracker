import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Observable, Subject, of, throwError } from 'rxjs';
import { App } from './app';
import { Summary, UsageEvent } from './usage/usage.models';
import { UsageService } from './usage/usage.service';

const summary: Summary = {
  developer_id: 'dev-123',
  month: '2026-12',
  total_cost_usd: 28.13,
  total_events: 7,
  by_tool: { devin: { quantity: 12.5, cost_usd: 28.13, events: 7 } },
  last_activity: '2026-12-15T10:30:00Z',
};

const event: UsageEvent = {
  event_id: '1',
  tool: 'copilot',
  quantity: 15,
  cost_usd: 0.6,
  timestamp: '2026-12-15T10:30:00Z',
};

describe('App', () => {
  let fixture: ComponentFixture<App>;

  async function search(
    summary$: Observable<Summary | null>,
    events$: Observable<UsageEvent[]>,
  ): Promise<string> {
    TestBed.configureTestingModule({
      providers: [
        {
          provide: UsageService,
          useValue: { getSummary: () => summary$, getRecentEvents: () => events$ },
        },
      ],
    });
    fixture = TestBed.createComponent(App);
    await fixture.whenStable();

    const page: HTMLElement = fixture.nativeElement;
    const input = page.querySelector<HTMLInputElement>('input[name=developerId]')!;
    input.value = 'dev-123';
    input.dispatchEvent(new Event('input'));
    page.querySelector('form')!.dispatchEvent(new Event('submit'));
    await fixture.whenStable();
    return page.textContent!;
  }

  it('mostra carregando e bloqueia o botão durante a consulta', async () => {
    const text = await search(new Subject<Summary>(), new Subject<UsageEvent[]>());
    expect(text).toContain('Carregando');
    expect(fixture.nativeElement.querySelector('button').disabled).toBe(true);
  });

  it('mostra resumo, ferramentas e eventos', async () => {
    const text = await search(of(summary), of([event]));
    expect(text).toContain('28.13');
    expect(text).toContain('12.5 ACUs');
    expect(text).toContain('15 requisições');
  });

  it('mostra vazio quando a pessoa não tem eventos', async () => {
    const text = await search(of(null), of([]));
    expect(text).toContain('Nenhum evento encontrado');
  });

  it('mostra os eventos recentes mesmo sem consumo no mês', async () => {
    const text = await search(of(null), of([event]));
    expect(text).toContain('Nenhum consumo no mês');
    expect(text).toContain('15 requisições');
  });

  it('mostra erro quando a API falha', async () => {
    const text = await search(
      throwError(() => new Error('falha')),
      of([event]),
    );
    expect(text).toContain('Não foi possível consultar');
  });
});
