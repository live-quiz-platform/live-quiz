import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { authInterceptor } from '../../auth/auth.interceptor';
import { QuestionForm } from './question-form';

describe('QuestionForm', () => {
  let fixture: ComponentFixture<QuestionForm>;
  let element: HTMLElement;
  let http: HttpTestingController;

  beforeEach(async () => {
    sessionStorage.setItem('live-quiz-session', JSON.stringify({
      accessToken: 'access-1', refreshToken: 'refresh-1', userId: 'teacher-1', role: 'professor',
      expiresAt: Math.floor(Date.now() / 1000) + 900,
      refreshExpiresAt: Math.floor(Date.now() / 1000) + 604800
    }));
    await TestBed.configureTestingModule({ imports: [QuestionForm], providers: [
      provideRouter([]), provideHttpClient(withInterceptors([authInterceptor])), provideHttpClientTesting()
    ] }).compileComponents();
    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(QuestionForm);
    element = fixture.nativeElement;
    fixture.detectChanges();
  });
  afterEach(() => { http.verify(); sessionStorage.clear(); });

  function fill(selector: string, value: string): void {
    const input = element.querySelector<HTMLInputElement | HTMLTextAreaElement>(selector)!;
    input.value = value;
    input.dispatchEvent(new Event('input'));
    fixture.detectChanges();
  }
  function select(selector: string, value: string): void {
    const input = element.querySelector<HTMLSelectElement>(selector)!;
    input.value = value;
    input.dispatchEvent(new Event('change'));
    fixture.detectChanges();
  }
  function submit(): void {
    element.querySelector('form')!.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    fixture.detectChanges();
  }
  function validQuestion(): void {
    fill('#question-text', '  Which number is even?  ');
    fill('#option-0', ' 3 ');
    fill('#option-1', ' 4 ');
    element.querySelectorAll<HTMLInputElement>('.correct-radio')[1].click();
    fixture.detectChanges();
  }

  it('does not send an incomplete or whitespace-only question', () => {
    fill('#question-text', '   ');
    submit();
    expect(element.textContent).toContain('Enter the question text.');
    expect(element.textContent).toContain('Choose one correct answer.');
    http.expectNone('/api/questions');
  });

  it('trims values, includes difficulty and tags, and emits the created question', () => {
    validQuestion();
    select('#question-difficulty', 'MEDIUM');
    fill('#question-tags', ' math, seminar 1, math, ');
    const saved = vi.spyOn(fixture.componentInstance.questionSaved, 'emit');
    submit();
    const request = http.expectOne('/api/questions');
    expect(request.request.body).toEqual({ type: 'SINGLE_CHOICE', text: 'Which number is even?', difficulty: 'MEDIUM', tags: ['math', 'seminar 1'], options: [{ text: '3', isCorrect: false }, { text: '4', isCorrect: true }] });
    const created = { ...request.request.body, id: 'q1', ownerId: 'teacher-1' };
    request.flush(created, { status: 201, statusText: 'Created' });
    expect(saved).toHaveBeenCalledWith(created);
  });

  it('rejects duplicate choices after normalizing case and whitespace', () => {
    validQuestion();
    fill('#option-0', 'Some   answer');
    fill('#option-1', ' some answer ');
    submit();
    expect(element.textContent).toContain('Answer options must be different.');
    http.expectNone('/api/questions');
  });

  it('uses exactly two fixed choices for true or false', () => {
    select('#question-type', 'TRUE_FALSE');
    fill('#question-text', 'Is four an even number?');
    const inputs = element.querySelectorAll<HTMLInputElement>('.option-input input');
    expect([...inputs].map(input => input.value)).toEqual(['True', 'False']);
    expect([...inputs].every(input => input.readOnly)).toBe(true);
    expect(element.querySelector('.add-option')).toBeNull();
    element.querySelector<HTMLInputElement>('.correct-radio')!.click();
    submit();
    const request = http.expectOne('/api/questions');
    expect(request.request.body).toEqual({ type: 'TRUE_FALSE', text: 'Is four an even number?', tags: [], options: [{ text: 'True', isCorrect: true }, { text: 'False', isCorrect: false }] });
    request.flush({ ...request.request.body, id: 'q1', ownerId: 'teacher-1' });
  });

  it('keeps the correct choice associated with its answer when an earlier option is removed', () => {
    validQuestion();
    element.querySelector<HTMLButtonElement>('.add-option')!.click();
    fixture.detectChanges();
    fill('#option-2', '6');
    element.querySelectorAll<HTMLInputElement>('.correct-radio')[2].click();
    element.querySelector<HTMLButtonElement>('.remove-option')!.click();
    fixture.detectChanges();
    submit();
    const request = http.expectOne('/api/questions');
    expect(request.request.body.options).toEqual([{ text: '4', isCorrect: false }, { text: '6', isCorrect: true }]);
    request.flush({ ...request.request.body, id: 'q1', ownerId: 'teacher-1' });
  });

  it('limits single-choice questions to six options', () => {
    for (let i = 0; i < 4; i++) {
      element.querySelector<HTMLButtonElement>('.add-option')!.click();
      fixture.detectChanges();
    }
    expect(element.querySelectorAll('.option-field').length).toBe(6);
    expect(element.querySelector<HTMLButtonElement>('.add-option')!.disabled).toBe(true);
  });

  it.each([400, 403, 404])('preserves form values and allows retrying after BFF status %s', (status) => {
    validQuestion();
    submit();
    const request = http.expectOne('/api/questions');
    expect(element.querySelector<HTMLFieldSetElement>('fieldset')!.disabled).toBe(true);
    expect(element.querySelector<HTMLButtonElement>('.cancel-button')!.disabled).toBe(true);
    submit();
    http.expectNone('/api/questions');
    request.flush({ message: ['Please correct this question.'] }, { status, statusText: 'Rejected' });
    fixture.detectChanges();
    expect(element.querySelector('[role="alert"]')?.textContent).toBe('Please correct this question.');
    expect(element.querySelector<HTMLTextAreaElement>('#question-text')!.value).toBe('  Which number is even?  ');
    expect(element.querySelector<HTMLButtonElement>('.save-button')!.disabled).toBe(false);
    fill('#question-text', 'Corrected question');
    submit();
    const retry = http.expectOne('/api/questions');
    expect(retry.request.body.text).toBe('Corrected question');
    retry.flush({ ...retry.request.body, id: 'q1', ownerId: 'teacher-1' });
  });
});
