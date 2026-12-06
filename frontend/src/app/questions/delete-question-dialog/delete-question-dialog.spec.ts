import { ComponentFixture, TestBed } from '@angular/core/testing';
import { DeleteQuestionDialog } from './delete-question-dialog';

describe('DeleteQuestionDialog', () => {
  let fixture: ComponentFixture<DeleteQuestionDialog>;
  let element: HTMLElement;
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

  beforeEach(async () => {
    await TestBed.configureTestingModule({ imports: [DeleteQuestionDialog] }).compileComponents();
    fixture = TestBed.createComponent(DeleteQuestionDialog);
    fixture.componentRef.setInput('question', { id: 'q1', ownerId: 'teacher-1', type: 'SINGLE_CHOICE', text: 'Question to review', tags: [], options: [{ text: 'A', isCorrect: true }, { text: 'B', isCorrect: false }] });
    element = fixture.nativeElement;
    fixture.detectChanges();
  });

  it('opens a modal with the question and keeps deletion unavailable by default', () => {
    expect(element.querySelector<HTMLDialogElement>('dialog')!.open).toBe(true);
    expect(element.querySelector('.question-preview')?.textContent).toContain('Question to review');
    expect(element.querySelector<HTMLButtonElement>('.delete-button')!.disabled).toBe(true);
    expect(element.querySelector('[role="status"]')?.textContent).toContain('available soon');
    const confirmed = vi.spyOn(fixture.componentInstance.confirmed, 'emit');
    element.querySelector<HTMLButtonElement>('.delete-button')!.click();
    expect(confirmed).not.toHaveBeenCalled();
  });

  it('closes on Cancel without confirming deletion', () => {
    const cancelled = vi.spyOn(fixture.componentInstance.cancelled, 'emit');
    const confirmed = vi.spyOn(fixture.componentInstance.confirmed, 'emit');
    element.querySelector<HTMLButtonElement>('.cancel-button')!.click();
    expect(cancelled).toHaveBeenCalledOnce();
    expect(confirmed).not.toHaveBeenCalled();
    expect(element.querySelector<HTMLDialogElement>('dialog')!.open).toBe(false);
  });

  it('handles Escape as cancellation', () => {
    const cancelled = vi.spyOn(fixture.componentInstance.cancelled, 'emit');
    element.querySelector('dialog')!.dispatchEvent(new Event('cancel', { cancelable: true }));
    expect(cancelled).toHaveBeenCalledOnce();
  });

  it('can emit the selected id once deletion is made available', () => {
    fixture.componentRef.setInput('canDelete', true);
    fixture.detectChanges();
    const confirmed = vi.spyOn(fixture.componentInstance.confirmed, 'emit');
    element.querySelector<HTMLButtonElement>('.delete-button')!.click();
    expect(confirmed).toHaveBeenCalledExactlyOnceWith('q1');
  });

  it('keeps an error visible and prevents closing or confirming while pending', () => {
    fixture.componentRef.setInput('canDelete', true);
    fixture.componentRef.setInput('pending', true);
    fixture.componentRef.setInput('errorMessage', 'The question could not be deleted.');
    fixture.detectChanges();
    const cancelled = vi.spyOn(fixture.componentInstance.cancelled, 'emit');
    const confirmed = vi.spyOn(fixture.componentInstance.confirmed, 'emit');
    expect(element.querySelector('[role="alert"]')?.textContent).toBe('The question could not be deleted.');
    expect(element.querySelector<HTMLButtonElement>('.delete-button')!.disabled).toBe(true);
    expect(element.querySelector<HTMLButtonElement>('.cancel-button')!.disabled).toBe(true);
    element.querySelector('dialog')!.dispatchEvent(new Event('cancel', { cancelable: true }));
    expect(cancelled).not.toHaveBeenCalled();
    expect(confirmed).not.toHaveBeenCalled();
  });
});
