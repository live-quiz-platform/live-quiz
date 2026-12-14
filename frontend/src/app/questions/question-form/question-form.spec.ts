import { ComponentFixture, TestBed } from '@angular/core/testing';
import { CreateQuestionRequest, Question } from '../question.models';
import { QuestionForm } from './question-form';

describe('QuestionForm', () => {
  let fixture: ComponentFixture<QuestionForm>;
  let element: HTMLElement;
  let saved = vi.fn<(question: CreateQuestionRequest) => void>();

  beforeEach(async () => {
    await TestBed.configureTestingModule({ imports: [QuestionForm] }).compileComponents();
    saved = vi.fn<(question: CreateQuestionRequest) => void>();
    render();
  });

  function render(question: Question | null = null, canSave = true): void {
    fixture?.destroy();
    fixture = TestBed.createComponent(QuestionForm);
    fixture.componentRef.setInput('question', question);
    fixture.componentRef.setInput('canSave', canSave);
    fixture.componentInstance.saveQuestion.subscribe(saved);
    element = fixture.nativeElement;
    fixture.detectChanges();
  }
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

  it('does not emit an incomplete or whitespace-only question', () => {
    fill('#question-text', '   ');
    submit();
    expect(element.textContent).toContain('Enter the question text.');
    expect(element.textContent).toContain('Choose one correct answer.');
    expect(saved).not.toHaveBeenCalled();
  });

  it('emits a trimmed question draft with difficulty and distinct tags', () => {
    validQuestion();
    select('#question-difficulty', 'MEDIUM');
    fill('#question-tags', ' math, seminar 1, math, ');
    submit();
    expect(saved).toHaveBeenCalledExactlyOnceWith({ type: 'SINGLE_CHOICE', text: 'Which number is even?', difficulty: 'MEDIUM', tags: ['math', 'seminar 1'], options: [{ text: '3', isCorrect: false }, { text: '4', isCorrect: true }] });
  });

  it('rejects duplicate choices after normalizing case and whitespace', () => {
    validQuestion();
    fill('#option-0', 'Some   answer');
    fill('#option-1', ' some answer ');
    submit();
    expect(element.textContent).toContain('Answer options must be different.');
    expect(saved).not.toHaveBeenCalled();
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
    expect(saved).toHaveBeenCalledWith({ type: 'TRUE_FALSE', text: 'Is four an even number?', tags: [], options: [{ text: 'True', isCorrect: true }, { text: 'False', isCorrect: false }] });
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
    expect(saved.mock.calls[0][0].options).toEqual([{ text: '4', isCorrect: false }, { text: '6', isCorrect: true }]);
  });

  it('limits single-choice questions to six options', () => {
    for (let i = 0; i < 4; i++) {
      element.querySelector<HTMLButtonElement>('.add-option')!.click();
      fixture.detectChanges();
    }
    expect(element.querySelectorAll('.option-field').length).toBe(6);
    expect(element.querySelector<HTMLButtonElement>('.add-option')!.disabled).toBe(true);
  });

  it('prefills an existing question while keeping save unavailable', () => {
    const question: Question = { id: 'q1', ownerId: 'teacher-1', type: 'SINGLE_CHOICE', text: 'Existing question', difficulty: 'HARD', tags: ['math', 'algebra'], options: [{ id: 'a', text: 'First answer', isCorrect: false }, { id: 'b', text: 'Second answer', isCorrect: true }] };
    render(question, false);
    expect(element.querySelector('h2')?.textContent).toBe('Edit question');
    expect(element.querySelector<HTMLTextAreaElement>('#question-text')!.value).toBe('Existing question');
    expect(element.querySelector<HTMLSelectElement>('#question-difficulty')!.value).toBe('HARD');
    expect(element.querySelector<HTMLInputElement>('#question-tags')!.value).toBe('math, algebra');
    expect(element.querySelectorAll<HTMLInputElement>('.correct-radio')[1].checked).toBe(true);
    expect(element.querySelector<HTMLButtonElement>('.save-button')!.disabled).toBe(true);
    fill('#question-text', 'An unsaved change');
    submit();
    expect(saved).not.toHaveBeenCalled();
    expect(question.text).toBe('Existing question');
    expect(element.textContent).toContain('Saving changes will be available soon.');
  });

  it('shows existing true-or-false answers in English without changing the saved question', () => {
    const question: Question = { id: 'q2', ownerId: 'teacher-1', type: 'TRUE_FALSE', text: 'Existing statement', tags: [], options: [{ text: 'Adevarat', isCorrect: false }, { text: 'Fals', isCorrect: true }] };
    render(question, false);
    expect([...element.querySelectorAll<HTMLInputElement>('.option-input input')].map(input => input.value)).toEqual(['True', 'False']);
    expect(element.querySelectorAll<HTMLInputElement>('.correct-radio')[1].checked).toBe(true);
    expect(question.options[0].text).toBe('Adevarat');
  });

  it('disables submission and cancellation while the parent is saving', () => {
    validQuestion();
    fixture.componentRef.setInput('saving', true);
    fixture.detectChanges();
    expect(element.querySelector<HTMLFieldSetElement>('fieldset')!.disabled).toBe(true);
    expect(element.querySelector<HTMLButtonElement>('.cancel-button')!.disabled).toBe(true);
    submit();
    expect(saved).not.toHaveBeenCalled();
  });
});
