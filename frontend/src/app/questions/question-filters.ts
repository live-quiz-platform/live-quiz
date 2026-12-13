import { Component, inject, input, output } from '@angular/core';
import { FormBuilder, ReactiveFormsModule } from '@angular/forms';
import { QuestionDifficulty } from './question.models';

export interface QuestionFilters {
  text: string;
  tag: string;
  difficulty: QuestionDifficulty | '';
}

@Component({
  selector: 'app-question-filters',
  imports: [ReactiveFormsModule],
  template: `
    <form role="search" aria-label="Filter questions" [formGroup]="form" (ngSubmit)="apply()">
      <label>Question text<input type="search" formControlName="text"></label>
      <label>Tag<input formControlName="tag"></label>
      <label>Difficulty<select formControlName="difficulty">
        <option value="">All difficulties</option><option value="EASY">Easy</option>
        <option value="MEDIUM">Medium</option><option value="HARD">Hard</option>
      </select></label>
      <button type="submit" [disabled]="loading()">Search</button>
      <button type="button" [disabled]="loading()" (click)="clear()">Clear filters</button>
    </form>`,
  styles: `
    form { display:flex; flex-wrap:wrap; align-items:end; gap:12px; margin:20px 0; }
    label { display:grid; gap:5px; font-size:13px; font-weight:600; }
    input, select, button { padding:9px 14px; border:1px solid #a9bfda; border-radius:12px; font:inherit; }
    button { background:#fff; color:#164884; cursor:pointer; }
    button[type=submit] { background:#235caa; color:white; }
  `
})
export class QuestionFilterForm {
  readonly current = input.required<QuestionFilters>();
  readonly loading = input(false);
  readonly applied = output<QuestionFilters>();
  private readonly fb = inject(FormBuilder).nonNullable;
  readonly form = this.fb.group({ text: '', tag: '', difficulty: this.fb.control<QuestionDifficulty | ''>('') });

  ngOnInit(): void { this.form.setValue(this.current()); }

  apply(): void {
    if (this.loading()) return;
    const { text, tag, difficulty } = this.form.getRawValue();
    this.applied.emit({ text: text.trim(), tag: tag.trim(), difficulty });
  }

  clear(): void {
    this.form.reset();
    this.apply();
  }
}
