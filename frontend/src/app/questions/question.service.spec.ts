import { HttpErrorResponse, provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { authInterceptor } from '../auth/auth.interceptor';
import { CreateQuestionRequest } from './question.models';
import { QuestionService, questionErrorMessage } from './question.service';

describe('QuestionService', () => {
  let service: QuestionService;
  let http: HttpTestingController;

  beforeEach(() => {
    sessionStorage.setItem('live-quiz-session', JSON.stringify({
      accessToken: 'access-1', refreshToken: 'refresh-1', userId: 'teacher-1', role: 'professor',
      expiresAt: Math.floor(Date.now() / 1000) + 900,
      refreshExpiresAt: Math.floor(Date.now() / 1000) + 604800
    }));
    TestBed.configureTestingModule({ providers: [
      provideHttpClient(withInterceptors([authInterceptor])), provideHttpClientTesting()
    ] });
    service = TestBed.inject(QuestionService);
    http = TestBed.inject(HttpTestingController);
  });
  afterEach(() => { http.verify(); sessionStorage.clear(); });

  it('requests a paginated list through the authenticated BFF', () => {
    const result = { questions: [], total: 24 };
    const received = vi.fn();
    service.list(3, 10).subscribe(received);
    const request = http.expectOne('/api/questions?page=3&pageSize=10');
    expect(request.request.method).toBe('GET');
    expect(request.request.headers.get('Authorization')).toBe('Bearer access-1');
    request.flush(result);
    expect(received).toHaveBeenCalledWith(result);
  });

  it('posts the question contract without supplying an owner or role', () => {
    const body: CreateQuestionRequest = {
      type: 'SINGLE_CHOICE', text: 'Which number is even?', difficulty: 'EASY', tags: ['math'],
      options: [{ text: '3', isCorrect: false }, { text: '4', isCorrect: true }]
    };
    const received = vi.fn();
    service.create(body).subscribe(received);
    const request = http.expectOne('/api/questions');
    expect(request.request.method).toBe('POST');
    expect(request.request.body).toEqual(body);
    expect(request.request.headers.get('Authorization')).toBe('Bearer access-1');
    const created = { ...body, id: 'q1', ownerId: 'teacher-1' };
    request.flush(created, { status: 201, statusText: 'Created' });
    expect(received).toHaveBeenCalledWith(created);
  });

  it('uses the BFF import and export contracts', () => {
    service.export().subscribe();
    const exportRequest = http.expectOne('/api/questions/export');
    expect(exportRequest.request.headers.get('Authorization')).toBe('Bearer access-1');
    exportRequest.flush({ json: '[]' });
    service.import('[]').subscribe();
    const importRequest = http.expectOne('/api/questions/import');
    expect(importRequest.request.method).toBe('POST');
    expect(importRequest.request.body).toEqual({ json: '[]' });
    importRequest.flush({ imported: 0, errors: [] });
  });

  it.each([400, 403, 404, 409, 412])('preserves the BFF message for status %s', (status) => {
    const error = new HttpErrorResponse({ status, error: { message: 'A useful BFF message.' } });
    expect(questionErrorMessage(error)).toBe('A useful BFF message.');
  });

  it('shows all validation messages without accepting non-text entries', () => {
    const error = new HttpErrorResponse({ status: 400, error: { message: ['Missing text.', null, 'Choose an answer.'] } });
    expect(questionErrorMessage(error)).toBe('Missing text. Choose an answer.');
  });

  it('uses a useful fallback instead of exposing an internal service error', () => {
    const error = new HttpErrorResponse({ status: 503, error: { message: 'grpc transport details' } });
    expect(questionErrorMessage(error)).toBe('The question bank is unavailable. Please try again.');
  });
});
