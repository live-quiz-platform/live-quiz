import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { authInterceptor } from '../../auth/auth.interceptor';
import { QuestionBankPage } from './question-bank-page';

describe('QuestionBankPage', () => {
  let fixture: ComponentFixture<QuestionBankPage>;
  let element: HTMLElement;
  let http: HttpTestingController;
  const dialogPrototype = HTMLDialogElement.prototype;
  const originalShowModal = Object.getOwnPropertyDescriptor(dialogPrototype, 'showModal');
  const originalClose = Object.getOwnPropertyDescriptor(dialogPrototype, 'close');
  beforeEach(() => {
    Object.defineProperty(dialogPrototype, 'showModal', { configurable: true, value: function(this: HTMLDialogElement) { this.open = true; } });
    Object.defineProperty(dialogPrototype, 'close', { configurable: true, value: function(this: HTMLDialogElement) { this.open = false; } });
  });
  afterEach(() => {
    fixture?.destroy();
    if (originalShowModal) Object.defineProperty(dialogPrototype, 'showModal', originalShowModal);
    else Reflect.deleteProperty(dialogPrototype, 'showModal');
    if (originalClose) Object.defineProperty(dialogPrototype, 'close', originalClose);
    else Reflect.deleteProperty(dialogPrototype, 'close');
  });
  const question = { id: 'q1', ownerId: 'teacher-1', type: 'SINGLE_CHOICE', text: 'Which number is even?', difficulty: 'EASY', tags: ['math'], options: [{ id: 'a', text: '3', isCorrect: false }, { id: 'b', text: '4', isCorrect: true }] };

  beforeEach(async () => {
    sessionStorage.setItem('live-quiz-session', JSON.stringify({
      accessToken: 'access-1', refreshToken: 'refresh-1', userId: 'teacher-1', role: 'professor',
      expiresAt: Math.floor(Date.now() / 1000) + 900,
      refreshExpiresAt: Math.floor(Date.now() / 1000) + 604800
    }));
    await TestBed.configureTestingModule({ imports: [QuestionBankPage], providers: [
      provideRouter([]), provideHttpClient(withInterceptors([authInterceptor])), provideHttpClientTesting()
    ] }).compileComponents();
    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(QuestionBankPage);
    element = fixture.nativeElement;
    fixture.detectChanges();
  });
  afterEach(() => { http.verify(); sessionStorage.clear(); });

  function verifyInstructor(): void {
    http.expectOne('/api/me').flush({ userId: 'teacher-1', role: 'professor' });
    fixture.detectChanges();
  }

  it('waits for the verified instructor role before requesting questions', () => {
    http.expectNone(request => request.url === '/api/questions');
    expect(element.textContent).toContain('Checking your session.');
    verifyInstructor();
    const request = http.expectOne('/api/questions?page=1&pageSize=10');
    expect(request.request.headers.get('Authorization')).toBe('Bearer access-1');
    request.flush({ questions: [question], total: 1 });
    fixture.detectChanges();
    expect(element.querySelector('.question-card h3')?.textContent).toBe(question.text);
    expect(element.querySelector('.question-count')?.textContent).toContain('1 question');
    expect(element.querySelector('.tag-list')?.textContent).toContain('math');
    expect(element.querySelector('.correct-answer')?.textContent).toBe('Correct');
    expect(element.querySelector('a[href="/questions"]')?.textContent).toContain('Question bank');
  });

  it.each(['student', 'administrator'])('does not request questions for a verified %s despite a saved instructor role', (role) => {
    http.expectOne('/api/me').flush({ userId: 'teacher-1', role });
    fixture.detectChanges();
    expect(element.querySelector('[role="alert"]')?.textContent).toContain('available to instructors');
    expect(element.querySelector('.new-question-button')).toBeNull();
    http.expectNone(request => request.url === '/api/questions');
  });

  it('loads the next page using the BFF total', () => {
    verifyInstructor();
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [question], total: 11 });
    fixture.detectChanges();
    expect(element.querySelector<HTMLButtonElement>('.previous-page')!.disabled).toBe(true);
    element.querySelector<HTMLButtonElement>('.next-page')!.click();
    fixture.detectChanges();
    http.expectOne('/api/questions?page=2&pageSize=10').flush({ questions: [{ ...question, id: 'q2', text: 'Next page question' }], total: 11 });
    fixture.detectChanges();
    expect(element.querySelector('.pagination')?.textContent).toContain('Page 2 of 2');
    expect(element.querySelector<HTMLButtonElement>('.next-page')!.disabled).toBe(true);
    expect(element.querySelector('.question-number')?.textContent).toBe('11');
  });

  it('keeps submitted filters across pages and clears them from the request', () => {
    verifyInstructor();
    const list = '/api/questions?page=1&pageSize=10';
    http.expectOne(list).flush({ questions: [question], total: 1 });
    fixture.detectChanges();
    const form = element.querySelector<HTMLFormElement>('form[role=search]')!;
    for (const [name, value] of [['text', ' even '], ['tag', ' math '], ['difficulty', 'EASY']]) {
      const field = form.querySelector<HTMLInputElement | HTMLSelectElement>(`[formControlName="${name}"]`)!;
      field.value = value;
      field.dispatchEvent(new Event(field instanceof HTMLSelectElement ? 'change' : 'input'));
    }
    form.dispatchEvent(new Event('submit', { cancelable: true }));
    const query = '&text=even&tag=math&difficulty=EASY';
    http.expectOne(list + query).flush({ questions: [question], total: 12 });
    fixture.detectChanges();
    element.querySelector<HTMLButtonElement>('.next-page')!.click();
    http.expectOne('/api/questions?page=2&pageSize=10' + query).flush({ questions: [question], total: 12 });
    fixture.detectChanges();
    form.querySelector<HTMLButtonElement>('button[type=button]')!.click();
    http.expectOne(list).flush({ questions: [], total: 0 });
  });

  it('returns to the last available page if the question count shrinks', () => {
    verifyInstructor();
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [question], total: 11 });
    fixture.detectChanges();
    element.querySelector<HTMLButtonElement>('.next-page')!.click();
    http.expectOne('/api/questions?page=2&pageSize=10').flush({ questions: [], total: 1 });
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [question], total: 1 });
    fixture.detectChanges();
    expect(element.querySelector('.pagination')?.textContent).toContain('Page 1 of 1');
  });

  it('preserves a BFF error and retries the failed request', () => {
    verifyInstructor();
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ message: 'Access denied by BFF.' }, { status: 403, statusText: 'Forbidden' });
    fixture.detectChanges();
    expect(element.querySelector('[role="alert"]')?.textContent).toBe('Access denied by BFF.');
    element.querySelector<HTMLButtonElement>('.list-retry')!.click();
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [], total: 0 });
    fixture.detectChanges();
    expect(element.textContent).toContain('No questions yet.');
    expect(element.querySelector('[role="alert"]')).toBeNull();
  });

  it('updates an existing question through the BFF', () => {
    verifyInstructor();
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [question], total: 1 });
    fixture.detectChanges();
    element.querySelector<HTMLButtonElement>('.edit-question')!.click();
    fixture.detectChanges();
    expect(element.querySelector('#editor-title')?.textContent).toBe('Edit question');
    const text = element.querySelector<HTMLTextAreaElement>('#question-text')!;
    expect(text.value).toBe(question.text);
    text.value = 'An updated question';
    text.dispatchEvent(new Event('input'));
    element.querySelector('form')!.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    const update = http.expectOne('/api/questions/q1');
    expect(update.request.method).toBe('PUT');
    expect(update.request.body.text).toBe('An updated question');
    update.flush({ ...question, text: 'An updated question' });
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [{ ...question, text: 'An updated question' }], total: 1 });
    fixture.detectChanges();
    expect(element.querySelector('.question-card h3')?.textContent).toBe('An updated question');
    expect(element.querySelector('.success-message')?.textContent).toBe('Question updated successfully.');
    expect(element.querySelector('[role="alert"]')).toBeNull();
  });

  it('allows retrying account verification without requesting questions too early', () => {
    http.expectOne('/api/me').flush({}, { status: 503, statusText: 'Unavailable' });
    fixture.detectChanges();
    expect(element.querySelector('[role="alert"]')?.textContent).toContain('verify your account');
    element.querySelector<HTMLButtonElement>('.state-panel button')!.click();
    verifyInstructor();
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [], total: 0 });
  });

  it('returns to sign in when the session is rejected and cannot be refreshed', () => {
    const router = TestBed.inject(Router);
    vi.spyOn(router, 'navigate').mockResolvedValue(true);
    http.expectOne('/api/me').flush({}, { status: 401, statusText: 'Unauthorized' });
    http.expectOne('/api/auth/refresh').flush({}, { status: 401, statusText: 'Unauthorized' });
    expect(router.navigate).toHaveBeenCalledWith(['/login'], { queryParams: { sessionExpired: 'true' } });
    expect(sessionStorage.getItem('live-quiz-session')).toBeNull();
    http.expectNone(request => request.url === '/api/questions');
  });

  it('creates a question, shows confirmation and reloads the list', () => {
    verifyInstructor();
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [], total: 0 });
    fixture.detectChanges();
    element.querySelector<HTMLButtonElement>('.new-question-button')!.click();
    fixture.detectChanges();
    const fill = (selector: string, value: string) => {
      const input = element.querySelector<HTMLInputElement>(selector)!;
      input.value = value;
      input.dispatchEvent(new Event('input'));
    };
    fill('#question-text', 'Which number is even?');
    fill('#option-0', '3');
    fill('#option-1', '4');
    element.querySelectorAll<HTMLInputElement>('.correct-radio')[1].click();
    element.querySelector('form')!.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    http.expectOne('/api/questions').flush(question, { status: 201, statusText: 'Created' });
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [question], total: 1 });
    fixture.detectChanges();
    expect(element.querySelector('app-question-form')).toBeNull();
    expect(element.querySelector('.success-message')?.textContent).toBe('Question created successfully.');
    expect(element.querySelector('.question-card h3')?.textContent).toBe(question.text);
  });

  it('cancels a new question without sending a request', () => {
    verifyInstructor();
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [], total: 0 });
    fixture.detectChanges();
    element.querySelector<HTMLButtonElement>('.new-question-button')!.click();
    fixture.detectChanges();
    element.querySelector<HTMLButtonElement>('.cancel-button')!.click();
    fixture.detectChanges();
    expect(element.querySelector('app-question-form')).toBeNull();
    expect(element.textContent).toContain('No questions yet.');
    http.expectNone('/api/questions');
  });

  it.each([400, 403, 404])('preserves the form and allows retrying creation after BFF status %s', (status) => {
    verifyInstructor();
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [], total: 0 });
    fixture.detectChanges();
    element.querySelector<HTMLButtonElement>('.new-question-button')!.click();
    fixture.detectChanges();
    for (const [selector, value] of [['#question-text', 'Original draft'], ['#option-0', 'A'], ['#option-1', 'B']]) {
      const input = element.querySelector<HTMLInputElement>(selector)!;
      input.value = value;
      input.dispatchEvent(new Event('input'));
    }
    element.querySelector<HTMLInputElement>('.correct-radio')!.click();
    const form = element.querySelector('form')!;
    form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    const request = http.expectOne('/api/questions');
    form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    http.expectNone('/api/questions');
    fixture.detectChanges();
    expect(element.querySelector<HTMLButtonElement>('.cancel-button')!.disabled).toBe(true);
    request.flush({ message: 'Please correct this question.' }, { status, statusText: 'Rejected' });
    fixture.detectChanges();
    expect(element.querySelector('[role="alert"]')?.textContent).toBe('Please correct this question.');
    expect(element.querySelector<HTMLTextAreaElement>('#question-text')!.value).toBe('Original draft');
    expect(element.querySelector<HTMLInputElement>('.correct-radio')!.checked).toBe(true);
    expect(element.querySelector<HTMLButtonElement>('.save-button')!.disabled).toBe(false);
    form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    http.expectOne('/api/questions').flush(question, { status: 201, statusText: 'Created' });
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [question], total: 1 });
    fixture.detectChanges();
    expect(element.querySelector('.success-message')?.textContent).toBe('Question created successfully.');
  });

  it('opens deletion confirmation and cancels without changing the list or calling a mutation endpoint', () => {
    verifyInstructor();
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [question], total: 1 });
    fixture.detectChanges();
    element.querySelector<HTMLButtonElement>('.delete-question')!.click();
    fixture.detectChanges();
    expect(element.querySelector('.question-preview')?.textContent).toContain(question.text);
    expect(element.querySelector<HTMLButtonElement>('.delete-button')!.disabled).toBe(false);
    element.querySelector<HTMLButtonElement>('app-delete-question-dialog .cancel-button')!.click();
    fixture.detectChanges();
    expect(element.querySelector('app-delete-question-dialog')).toBeNull();
    expect(element.querySelector('.question-card h3')?.textContent).toBe(question.text);
    expect(element.querySelector('.question-count')?.textContent).toContain('1 question');
    http.expectNone(request => request.url.startsWith('/api/questions'));
  });

  it('deletes a confirmed question and reloads the list', () => {
    verifyInstructor();
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [question], total: 1 });
    fixture.detectChanges();
    element.querySelector<HTMLButtonElement>('.delete-question')!.click();
    fixture.detectChanges();
    element.querySelector<HTMLButtonElement>('.delete-button')!.click();
    const deletion = http.expectOne('/api/questions/q1');
    expect(deletion.request.method).toBe('DELETE');
    expect(deletion.request.headers.get('Authorization')).toBe('Bearer access-1');
    deletion.flush(null, { status: 204, statusText: 'No Content' });
    http.expectOne('/api/questions?page=1&pageSize=10').flush({ questions: [], total: 0 });
    fixture.detectChanges();
    expect(element.querySelector('app-delete-question-dialog')).toBeNull();
    expect(element.querySelector('.success-message')?.textContent).toBe('Question deleted successfully.');
  });
});
