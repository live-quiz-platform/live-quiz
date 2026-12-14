import { HttpErrorResponse } from '@angular/common/http';
import { Component, computed, DestroyRef, inject, OnInit, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Router, RouterLink } from '@angular/router';
import { finalize, map, of, switchMap } from 'rxjs';
import { AuthService, AuthUser } from '../../auth/auth.service';
import { HomeHeader } from '../../home/home-header/home-header';
import { HomeSidebar } from '../../home/home-sidebar/home-sidebar';
import { HomeIcon } from '../../home/home-icon';
import { getHomeSections } from '../../home/home-navigation';
import { CreateQuestionRequest, Question, QuestionDifficulty, QuestionType } from '../question.models';
import { QuestionService, questionErrorMessage } from '../question.service';
import { QuestionForm } from '../question-form/question-form';
import { QuestionFilterForm, QuestionFilters } from '../question-filters';
import { DeleteQuestionDialog } from '../delete-question-dialog/delete-question-dialog';

@Component({
  selector: 'app-question-bank-page',
  imports: [HomeHeader, HomeSidebar, HomeIcon, RouterLink, QuestionForm, DeleteQuestionDialog, QuestionFilterForm],
  templateUrl: './question-bank-page.html',
  styleUrl: './question-bank-page.scss'
})
export class QuestionBankPage implements OnInit {
  protected readonly user = signal<AuthUser | null>(null);
  protected readonly accountLoading = signal(false);
  protected readonly accountError = signal('');
  protected readonly loading = signal(false);
  protected readonly listError = signal('');
  protected readonly showForm = signal(false);
  protected readonly editingQuestion = signal<Question | null>(null);
  protected readonly questionToDelete = signal<Question | null>(null);
  protected readonly savingQuestion = signal(false);
  protected readonly deletingQuestion = signal(false);
  protected readonly deleteError = signal('');
  protected readonly transferring = signal(false);
  protected readonly importIssues = signal<string[]>([]);
  protected readonly formError = signal('');
  protected readonly successMessage = signal('');
  protected readonly questions = signal<Question[]>([]);
  protected readonly total = signal(0);
  protected readonly page = signal(1);
  protected readonly requestedPage = signal(1);
  protected readonly pageSize = 10;
  protected readonly filters = signal<QuestionFilters>({ text: '', tag: '', difficulty: '' });

  protected applyFilters(filters: QuestionFilters): void {
    this.filters.set(filters);
    this.loadQuestions(1);
  }
  protected readonly pageCount = computed(() => Math.max(1, Math.ceil(this.total() / this.pageSize)));
  protected readonly sections = computed(() => {
    const user = this.user();
    return user ? getHomeSections(user.role) : [];
  });
  protected readonly typeNames: Record<QuestionType, string> = {
    SINGLE_CHOICE: 'Single choice', TRUE_FALSE: 'True or false'
  };
  protected readonly difficultyNames: Record<QuestionDifficulty, string> = {
    EASY: 'Easy', MEDIUM: 'Medium', HARD: 'Hard'
  };
  private readonly auth = inject(AuthService);
  private readonly questionService = inject(QuestionService);
  private readonly router = inject(Router);
  private readonly destroyRef = inject(DestroyRef);

  ngOnInit(): void { this.loadAccount(); }

  protected loadAccount(): void {
    if (this.accountLoading()) return;
    this.accountLoading.set(true);
    this.accountError.set('');
    this.user.set(null);
    this.auth.me().pipe(
      takeUntilDestroyed(this.destroyRef),
      finalize(() => this.accountLoading.set(false))
    ).subscribe({
      next: (user) => {
        this.user.set(user);
        if (user.role === 'professor') this.loadQuestions(1);
      },
      error: (error: HttpErrorResponse) => {
        if (!this.handleSessionError(error)) {
          this.accountError.set('Could not verify your account. Please try again.');
        }
      }
    });
  }

  protected loadQuestions(target = this.requestedPage()): void {
    if (this.loading() || this.user()?.role !== 'professor') return;
    this.requestedPage.set(target);
    this.loading.set(true);
    this.listError.set('');
    const filters = this.filters();
    this.questionService.list(target, this.pageSize, filters).pipe(
      switchMap((data) => {
        const lastPage = Math.max(1, Math.ceil(data.total / this.pageSize));
        return target > lastPage
          ? this.questionService.list(lastPage, this.pageSize, filters).pipe(map((result) => ({ data: result, page: lastPage })))
          : of({ data, page: target });
      }),
      takeUntilDestroyed(this.destroyRef),
      finalize(() => this.loading.set(false))
    ).subscribe({
      next: ({ data, page }) => {
        this.questions.set(data.questions);
        this.total.set(data.total);
        this.page.set(page);
        this.requestedPage.set(page);
      },
      error: (error: HttpErrorResponse) => {
        if (!this.handleSessionError(error)) this.listError.set(questionErrorMessage(error));
      }
    });
  }

  protected openForm(question: Question | null = null): void {
    if (this.savingQuestion() || this.loading() || this.user()?.role !== 'professor') return;
    this.successMessage.set('');
    this.formError.set('');
    this.editingQuestion.set(question);
    this.showForm.set(true);
  }

  protected cancelForm(): void {
    if (this.savingQuestion()) return;
    this.showForm.set(false);
    this.editingQuestion.set(null);
    this.formError.set('');
  }

  protected createQuestion(question: CreateQuestionRequest): void {
    if (this.savingQuestion() || !this.showForm() || this.user()?.role !== 'professor') return;
    const editing = this.editingQuestion();
    this.savingQuestion.set(true);
    this.formError.set('');
    const request = editing ? this.questionService.update(editing.id, question) : this.questionService.create(question);
    request.pipe(
      takeUntilDestroyed(this.destroyRef),
      finalize(() => this.savingQuestion.set(false))
    ).subscribe({
      next: () => {
        this.showForm.set(false);
        this.editingQuestion.set(null);
        this.successMessage.set(editing ? 'Question updated successfully.' : 'Question created successfully.');
        this.loadQuestions(editing ? this.page() : 1);
      },
      error: (error: HttpErrorResponse) => {
        if (!this.handleSessionError(error)) this.formError.set(questionErrorMessage(error));
      }
    });
  }

  protected openDelete(question: Question): void {
    if (this.deletingQuestion() || this.user()?.role !== 'professor') return;
    this.deleteError.set('');
    this.questionToDelete.set(question);
  }

  protected deleteQuestion(id: string): void {
    if (this.deletingQuestion() || this.questionToDelete()?.id !== id || this.user()?.role !== 'professor') return;
    this.deletingQuestion.set(true);
    this.deleteError.set('');
    this.questionService.delete(id).pipe(
      takeUntilDestroyed(this.destroyRef),
      finalize(() => this.deletingQuestion.set(false))
    ).subscribe({
      next: () => {
        this.questionToDelete.set(null);
        this.successMessage.set('Question deleted successfully.');
        this.loadQuestions(this.page());
      },
      error: (error: HttpErrorResponse) => {
        if (!this.handleSessionError(error)) this.deleteError.set(questionErrorMessage(error));
      }
    });
  }

  protected exportQuestions(): void {
    if (this.transferring() || this.user()?.role !== 'professor') return;
    this.transferring.set(true);
    this.listError.set('');
    this.questionService.export().pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: result => {
        const url = URL.createObjectURL(new Blob([result.json], { type: 'application/json' }));
        const link = document.createElement('a');
        link.href = url;
        link.download = 'questions.json';
        link.click();
        setTimeout(() => URL.revokeObjectURL(url), 0);
        this.transferring.set(false);
      },
      error: error => { this.listError.set(questionErrorMessage(error)); this.transferring.set(false); }
    });
  }

  protected async importQuestions(event: Event): Promise<void> {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (!file || this.transferring() || this.user()?.role !== 'professor') return;
    this.transferring.set(true);
    this.importIssues.set([]);
    this.listError.set('');
    let json: string;
    try { json = await file.text(); }
    catch { this.listError.set('Could not read the selected file.'); this.transferring.set(false); return; }
    this.questionService.import(json).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: result => {
        this.transferring.set(false);
        this.successMessage.set(`${result.imported} ${result.imported === 1 ? 'question' : 'questions'} imported.`);
        this.importIssues.set(result.errors.map(item => `Question ${item.position}: ${item.errors.join(', ')}`));
        this.loadQuestions(1);
      },
      error: error => { this.listError.set(questionErrorMessage(error)); this.transferring.set(false); }
    });
  }

  protected optionText(question: Question, index: number): string {
    return question.type === 'TRUE_FALSE' ? (index === 0 ? 'True' : 'False') : question.options[index].text;
  }

  private handleSessionError(error: HttpErrorResponse): boolean {
    if (error.status !== 401) return false;
    this.auth.clearSession();
    void this.router.navigate(['/login'], { queryParams: { sessionExpired: 'true' } });
    return true;
  }
}
