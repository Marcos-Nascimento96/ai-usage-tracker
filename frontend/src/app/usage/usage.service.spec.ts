import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { firstValueFrom } from 'rxjs';
import { UsageService } from './usage.service';

describe('UsageService', () => {
  let service: UsageService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    service = TestBed.inject(UsageService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('codifica o ID na URL e envia o mês', async () => {
    const result = firstValueFrom(service.getSummary('dev/1', '2026-12'));
    http.expectOne('/api/developers/dev%2F1/summary?month=2026-12').flush({ total_events: 3 });
    expect((await result)?.total_events).toBe(3);
  });

  it('trata 404 como ausência de dados', async () => {
    const notFound = { status: 404, statusText: 'Not Found' };

    const summary = firstValueFrom(service.getSummary('dev-1', '2026-12'));
    http.expectOne('/api/developers/dev-1/summary?month=2026-12').flush(null, notFound);
    expect(await summary).toBeNull();

    const events = firstValueFrom(service.getRecentEvents('dev-1'));
    http.expectOne('/api/developers/dev-1/events').flush(null, notFound);
    expect(await events).toEqual([]);
  });

  it('repassa os outros erros', async () => {
    const result = firstValueFrom(service.getRecentEvents('dev-1'));
    http
      .expectOne('/api/developers/dev-1/events')
      .flush(null, { status: 500, statusText: 'Internal Server Error' });
    await expect(result).rejects.toMatchObject({ status: 500 });
  });
});
