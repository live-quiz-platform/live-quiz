import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';

export interface QuizQuestion {
  sourceQuestionId: string;
  position: number;
  text: string;
}

export interface Quiz {
  id: string;
  title: string;
  questions: QuizQuestion[];
  settings: { timePerQuestionSeconds: number; speedBonusEnabled: boolean };
}

export interface BankQuestion {
  id: string;
  text: string;
}

@Injectable({ providedIn: 'root' })
export class QuizService {
  private readonly http = inject(HttpClient);
  private readonly options = { timeout: 15000 };

  list(page: number) {
    return this.http.get<{ quizzes: Quiz[]; total: number }>('/api/quizzes', {
      params: new HttpParams().set('page', page).set('pageSize', 10), ...this.options
    });
  }

  questions(page: number) {
    return this.http.get<{ questions: BankQuestion[]; total: number }>('/api/questions', {
      params: new HttpParams().set('page', page).set('pageSize', 20), ...this.options
    });
  }

  create(title: string, questionIds: string[]) {
    return this.http.post<Quiz>('/api/quizzes', { title, questionIds }, this.options);
  }

  title(id: string, title: string) {
    return this.http.patch<Quiz>(`/api/quizzes/${encodeURIComponent(id)}`, { title }, this.options);
  }

  add(id: string, questionId: string) {
    return this.http.post<Quiz>(`/api/quizzes/${encodeURIComponent(id)}/questions`, { questionId }, this.options);
  }

  remove(id: string, questionId: string) {
    return this.http.delete<void>(`/api/quizzes/${encodeURIComponent(id)}/questions/${encodeURIComponent(questionId)}`, this.options);
  }

  reorder(id: string, questionIds: string[]) {
    return this.http.put<Quiz>(`/api/quizzes/${encodeURIComponent(id)}/questions/order`, { questionIds }, this.options);
  }

  settings(id: string, timePerQuestionSeconds: number, speedBonusEnabled: boolean) {
    return this.http.patch<Quiz>(`/api/quizzes/${encodeURIComponent(id)}/settings`, { timePerQuestionSeconds, speedBonusEnabled }, this.options);
  }

  delete(id: string) {
    return this.http.delete<void>(`/api/quizzes/${encodeURIComponent(id)}`, this.options);
  }
}
