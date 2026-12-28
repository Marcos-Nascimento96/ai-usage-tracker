import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, catchError, map, of, throwError } from 'rxjs';
import { Summary, UsageEvent } from './usage.models';

@Injectable({ providedIn: 'root' })
export class UsageService {
  private readonly http = inject(HttpClient);

  /** Resumo do mês, ou `null` se não houver consumo. */
  getSummary(developerId: string, month: string): Observable<Summary | null> {
    return this.http
      .get<Summary>(`${this.url(developerId)}/summary`, { params: { month } })
      .pipe(catchError(nullWhenNotFound));
  }

  /** Eventos mais recentes, de qualquer mês. Lista vazia se não houver. */
  getRecentEvents(developerId: string): Observable<UsageEvent[]> {
    return this.http.get<{ items: UsageEvent[] }>(`${this.url(developerId)}/events`).pipe(
      map((response) => response.items),
      catchError(nullWhenNotFound),
      map((events) => events ?? []),
    );
  }

  private url(developerId: string): string {
    return `/api/developers/${encodeURIComponent(developerId)}`;
  }
}

/** Para a API, 404 é "sem dados", e não uma falha. */
function nullWhenNotFound(error: HttpErrorResponse): Observable<null> {
  return error.status === 404 ? of(null) : throwError(() => error);
}
