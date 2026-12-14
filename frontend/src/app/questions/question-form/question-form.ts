import { AfterViewInit, Component, ElementRef, inject, input, OnInit, output, signal, viewChild } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { AbstractControl, FormBuilder, ReactiveFormsModule, ValidationErrors, Validators } from '@angular/forms';
import { CreateQuestionRequest, Question, QuestionDifficulty, QuestionType } from '../question.models';

function requiredText(control: AbstractControl): ValidationErrors | null {
  return typeof control.value === 'string' && control.value.trim() ? null : { required: true };
}

function distinctOptions(control: AbstractControl): ValidationErrors | null {
  if (control.get('type')?.value !== 'SINGLE_CHOICE') return null;
  const options = control.get('options')?.value as Array<{ text: string }> | undefined;
  const values = (options ?? []).map(option => option.text.trim().replace(/\s+/g, ' ').toLowerCase()).filter(Boolean);
  return new Set(values).size === values.length ? null : { duplicateOptions: true };
}

@Component({
  selector: 'app-question-form',
  imports: [ReactiveFormsModule],
  templateUrl: './question-form.html',
  styleUrl: './question-form.scss'
})
export class QuestionForm implements OnInit, AfterViewInit {
  readonly question = input<Question | null>(null);
  readonly saving = input(false);
  readonly canSave = input(true);
  readonly errorMessage = input('');
  readonly saveQuestion = output<CreateQuestionRequest>();
  readonly cancelled = output<void>();
  protected readonly submitted = signal(false);
  private readonly fb = inject(FormBuilder).nonNullable;
  private readonly questionText = viewChild<ElementRef<HTMLTextAreaElement>>('questionText');
  protected readonly form = this.fb.group({
    type: this.fb.control<QuestionType>('SINGLE_CHOICE'),
    text: this.fb.control('', requiredText),
    options: this.fb.array([this.option(), this.option()]),
    correctOption: this.fb.control(-1, [Validators.min(0)]),
    difficulty: this.fb.control<QuestionDifficulty | ''>(''),
    tags: this.fb.control('')
  }, { validators: distinctOptions });

  constructor() {
    this.form.controls.type.valueChanges.pipe(takeUntilDestroyed()).subscribe(type => {
      const options = this.form.controls.options;
      options.clear();
      for (const text of type === 'TRUE_FALSE' ? ['True', 'False'] : ['', '']) options.push(this.option(text));
      this.form.controls.correctOption.reset(-1);
      this.submitted.set(false);
    });
  }

  ngOnInit(): void {
    const question = this.question();
    if (!question) return;
    this.form.controls.type.setValue(question.type);
    this.form.controls.text.setValue(question.text);
    const options = this.form.controls.options;
    options.clear();
    for (const [index, option] of question.options.entries()) {
      const text = question.type === 'TRUE_FALSE' ? (index === 0 ? 'True' : 'False') : option.text;
      options.push(this.option(text));
    }
    this.form.controls.correctOption.setValue(question.options.findIndex(option => option.isCorrect));
    this.form.controls.difficulty.setValue(question.difficulty ?? '');
    this.form.controls.tags.setValue(question.tags.join(', '));
  }

  ngAfterViewInit(): void { this.questionText()?.nativeElement.focus(); }

  protected addOption(): void {
    if (!this.saving() && this.form.controls.options.length < 6) this.form.controls.options.push(this.option());
  }

  protected removeOption(index: number): void {
    const options = this.form.controls.options;
    if (this.saving() || options.length <= 2 || this.form.controls.type.value === 'TRUE_FALSE') return;
    options.removeAt(index);
    const correct = this.form.controls.correctOption;
    if (correct.value === index) correct.setValue(-1);
    else if (correct.value > index) correct.setValue(correct.value - 1);
  }

  protected invalid(control: AbstractControl): boolean {
    return control.invalid && (control.touched || this.submitted());
  }

  protected submit(): void {
    if (this.saving() || !this.canSave()) return;
    this.submitted.set(true);
    this.form.markAllAsTouched();
    if (this.form.invalid) return;
    const value = this.form.getRawValue();
    const question: CreateQuestionRequest = {
      type: value.type,
      text: value.text.trim(),
      options: value.options.map((option, index) => ({ text: option.text.trim(), isCorrect: index === value.correctOption })),
      tags: [...new Set(value.tags.split(',').map(tag => tag.trim()).filter(Boolean))],
      ...(value.difficulty ? { difficulty: value.difficulty } : {})
    };
    this.saveQuestion.emit(question);
  }

  private option(text = '') {
    return this.fb.group({ text: this.fb.control(text, requiredText) });
  }
}
