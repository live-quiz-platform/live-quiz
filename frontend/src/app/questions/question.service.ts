import { HttpClient, HttpErrorResponse, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';
import type { QuestionFilters } from './question-filters';
import { CreateQuestionRequest, Question, QuestionList } from './question.models';

@Injectable({ providedIn: 'root' })
export class QuestionService {
  private readonly http = inject(HttpClient);

  list(page = 1, pageSize = 10, filters?: QuestionFilters): Observable<QuestionList> {
    let params = new HttpParams().set('page', page).set('pageSize', pageSize);
    if (filters?.text) params = params.set('text', filters.text);
    if (filters?.tag) params = params.set('tag', filters.tag);
    if (filters?.difficulty) params = params.set('difficulty', filters.difficulty);
    return this.http.get<QuestionList>('/api/questions', { params, timeout: 15000 });
  }

  create(question: CreateQuestionRequest): Observable<Question> {
    return this.http.post<Question>('/api/questions', question, { timeout: 15000 });
  }

  update(id: string, question: CreateQuestionRequest): Observable<Question> {
    return this.http.put<Question>(`/api/questions/${encodeURIComponent(id)}`, question, { timeout: 15000 });
  }

  delete(id: string): Observable<void> {
    return this.http.delete<void>(`/api/questions/${encodeURIComponent(id)}`, { timeout: 15000 });
  }

  export() {
    return this.http.get<{ json: string }>('/api/questions/export', { timeout: 15000 });
  }

  import(json: string) {
    return this.http.post<{ imported: number; errors: Array<{ position: number; errors: string[] }> }>(
      '/api/questions/import', { json }, { timeout: 15000 }
    );
  }
}

export function questionErrorMessage(error: unknown): string {
  if (!(error instanceof HttpErrorResponse)) {
    return 'Something went wrong. Please try again.';
  }
  if ([400, 403, 404, 409, 412].includes(error.status)) {
    const message: unknown = error.error?.message;
    if (typeof message === 'string' && message.trim()) return message;
    if (Array.isArray(message)) {
      const messages = message.filter((item): item is string => typeof item === 'string' && !!item.trim());
      if (messages.length) return messages.join(' ');
    }
    if (error.status === 403) return 'You do not have permission to access these questions.';
    if (error.status === 404) return 'The requested question could not be found.';
    return 'Check the question details and try again.';
  }
  if (error.status === 401) return 'Your session has expired. Please sign in again.';
  if ([0, 502, 503, 504].includes(error.status)) {
    return 'The question bank is unavailable. Please try again.';
  }
  return 'Could not complete the request. Please try again.';
}
