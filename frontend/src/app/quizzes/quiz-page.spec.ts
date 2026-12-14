import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { authInterceptor } from '../auth/auth.interceptor';
import { QuizPage } from './quiz-page';

describe('QuizPage', () => {
  it('creates a quiz from the professor question bank', async () => {
    sessionStorage.setItem('live-quiz-session', JSON.stringify({
      accessToken: 'access-1', refreshToken: 'refresh-1', userId: 'professor-1', role: 'professor',
      expiresAt: Math.floor(Date.now() / 1000) + 900,
      refreshExpiresAt: Math.floor(Date.now() / 1000) + 604800
    }));
    await TestBed.configureTestingModule({
      imports: [QuizPage],
      providers: [provideRouter([]), provideHttpClient(withInterceptors([authInterceptor])), provideHttpClientTesting()]
    }).compileComponents();
    const http = TestBed.inject(HttpTestingController);
    const fixture = TestBed.createComponent(QuizPage);
    const element = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
    http.expectOne('/api/me').flush({ userId: 'professor-1', role: 'professor' });
    http.expectOne('/api/quizzes?page=1&pageSize=10').flush({ quizzes: [], total: 0 });
    fixture.detectChanges();
    element.querySelector<HTMLButtonElement>('.heading button')!.click();
    http.expectOne('/api/questions?page=1&pageSize=20').flush({ questions: [{ id: 'q1', text: 'First question' }], total: 1 });
    fixture.detectChanges();
    const title = element.querySelector<HTMLInputElement>('#quiz-title')!;
    title.value = 'Seminar quiz';
    title.dispatchEvent(new Event('input'));
    element.querySelector<HTMLInputElement>('.bank-row input[type=checkbox]')!.click();
    fixture.detectChanges();
    element.querySelector<HTMLButtonElement>('.inline button')!.click();
    const request = http.expectOne('/api/quizzes');
    expect(request.request.method).toBe('POST');
    expect(request.request.headers.get('Authorization')).toBe('Bearer access-1');
    expect(request.request.body).toEqual({ title: 'Seminar quiz', questionIds: ['q1'] });
    request.flush({ id: 'quiz-1', title: 'Seminar quiz', questions: [{ sourceQuestionId: 'q1', position: 1, text: 'First question' }], settings: { timePerQuestionSeconds: 30, speedBonusEnabled: false } }, { status: 201, statusText: 'Created' });
    http.expectOne('/api/quizzes?page=1&pageSize=10').flush({ quizzes: [], total: 1 });
    fixture.detectChanges();
    expect(element.querySelector('[role=status]')?.textContent).toContain('Quiz created.');
    http.verify();
    fixture.destroy();
    sessionStorage.clear();
  });
});
