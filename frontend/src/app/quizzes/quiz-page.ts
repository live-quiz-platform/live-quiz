import { HttpErrorResponse } from '@angular/common/http';
import { Component, computed, DestroyRef, inject, OnInit, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import { Observable } from 'rxjs';
import { AuthService, AuthUser } from '../auth/auth.service';
import { HomeHeader } from '../home/home-header/home-header';
import { HomeSidebar } from '../home/home-sidebar/home-sidebar';
import { getHomeSections } from '../home/home-navigation';
import { BankQuestion, Quiz, QuizService } from './quiz.service';

@Component({
  selector: 'app-quiz-page',
  imports: [HomeHeader, HomeSidebar, RouterLink],
  templateUrl: './quiz-page.html',
  styleUrl: './quiz-page.scss'
})
export class QuizPage implements OnInit {
  protected readonly user = signal<AuthUser | null>(null);
  protected readonly sections = computed(() => this.user() ? getHomeSections(this.user()!.role) : []);
  protected readonly loading = signal(true);
  protected readonly busy = signal(false);
  protected readonly error = signal('');
  protected readonly notice = signal('');
  protected readonly quizzes = signal<Quiz[]>([]);
  protected readonly total = signal(0);
  protected readonly page = signal(1);
  protected readonly selected = signal<Quiz | null>(null);
  protected readonly composing = signal(false);
  protected readonly bank = signal<BankQuestion[]>([]);
  protected readonly bankPage = signal(1);
  protected readonly bankTotal = signal(0);
  protected readonly selectedQuestions = signal<string[]>([]);
  protected readonly pendingDelete = signal<Quiz | null>(null);
  protected title = '';
  protected seconds = 30;
  protected speedBonus = false;
  protected readonly pageCount = computed(() => Math.max(1, Math.ceil(this.total() / 10)));
  protected readonly bankPageCount = computed(() => Math.max(1, Math.ceil(this.bankTotal() / 20)));
  private readonly auth = inject(AuthService);
  private readonly service = inject(QuizService);
  private readonly destroyRef = inject(DestroyRef);

  ngOnInit(): void {
    this.auth.me().pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: user => {
        this.user.set(user);
        if (user.role === 'professor') this.load();
        else this.loading.set(false);
      },
      error: () => { this.error.set('Could not verify your account.'); this.loading.set(false); }
    });
  }

  protected load(page = this.page()): void {
    this.loading.set(true);
    this.error.set('');
    this.service.list(page).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: result => {
        const lastPage = Math.max(1, Math.ceil(result.total / 10));
        if (page > lastPage) { this.load(lastPage); return; }
        this.quizzes.set(result.quizzes);
        this.total.set(result.total);
        this.page.set(page);
        this.loading.set(false);
      },
      error: error => { this.error.set(this.message(error)); this.loading.set(false); }
    });
  }

  protected loadBank(page = 1): void {
    this.service.questions(page).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: result => { this.bank.set(result.questions); this.bankTotal.set(result.total); this.bankPage.set(page); },
      error: error => this.error.set(this.message(error))
    });
  }

  protected newQuiz(): void {
    this.composing.set(true);
    this.selected.set(null);
    this.title = '';
    this.selectedQuestions.set([]);
    this.loadBank();
  }

  protected open(quiz: Quiz): void {
    this.composing.set(false);
    this.selected.set(quiz);
    this.title = quiz.title;
    this.seconds = quiz.settings.timePerQuestionSeconds;
    this.speedBonus = quiz.settings.speedBonusEnabled;
    this.selectedQuestions.set([]);
    this.loadBank();
  }

  protected toggleQuestion(id: string): void {
    this.selectedQuestions.update(ids => ids.includes(id) ? ids.filter(item => item !== id) : [...ids, id]);
  }

  protected saveTitle(): void {
    const title = this.title.trim();
    const quiz = this.selected();
    if (!title || (!quiz && !this.selectedQuestions().length)) {
      this.error.set('Enter a title and select at least one question.');
      return;
    }
    this.run(quiz ? this.service.title(quiz.id, title) : this.service.create(title, this.selectedQuestions()),
      quiz ? 'Quiz title saved.' : 'Quiz created.', false, !quiz);
  }

  protected addQuestion(id: string): void {
    const quiz = this.selected();
    if (quiz && !quiz.questions.some(question => question.sourceQuestionId === id)) this.run(this.service.add(quiz.id, id), 'Question added.');
  }

  protected hasQuestion(quiz: Quiz, id: string): boolean {
    return quiz.questions.some(question => question.sourceQuestionId === id);
  }

  protected removeQuestion(id: string): void {
    const quiz = this.selected();
    if (quiz && quiz.questions.length > 1) this.run(this.service.remove(quiz.id, id), 'Question removed.', true);
  }

  protected move(index: number, offset: number): void {
    const quiz = this.selected();
    if (!quiz || index + offset < 0 || index + offset >= quiz.questions.length) return;
    const ids = quiz.questions.map(question => question.sourceQuestionId);
    [ids[index], ids[index + offset]] = [ids[index + offset], ids[index]];
    this.run(this.service.reorder(quiz.id, ids), 'Question order saved.');
  }

  protected saveSettings(): void {
    const quiz = this.selected();
    if (!quiz || !Number.isInteger(this.seconds) || this.seconds < 5 || this.seconds > 300) {
      this.error.set('Time per question must be between 5 and 300 seconds.');
      return;
    }
    this.run(this.service.settings(quiz.id, this.seconds, this.speedBonus), 'Quiz settings saved.');
  }

  protected deleteQuiz(): void {
    const quiz = this.pendingDelete();
    if (!quiz || this.busy()) return;
    this.busy.set(true);
    this.error.set('');
    this.service.delete(quiz.id).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: () => {
        this.pendingDelete.set(null);
        this.selected.set(null);
        this.busy.set(false);
        this.notice.set('Quiz deleted.');
        this.load(this.page());
      },
      error: error => { this.error.set(this.message(error)); this.busy.set(false); }
    });
  }

  private run(request: Observable<Quiz | void>, notice: string, reload = false, firstPage = false): void {
    if (this.busy()) return;
    this.busy.set(true);
    this.error.set('');
    request.pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: quiz => {
        this.busy.set(false);
        this.notice.set(notice);
        if (reload) this.reloadSelected();
        else if (quiz) { this.composing.set(false); this.selected.set(quiz); this.title = quiz.title; this.load(firstPage ? 1 : this.page()); }
      },
      error: error => { this.error.set(this.message(error)); this.busy.set(false); }
    });
  }

  private reloadSelected(): void {
    const id = this.selected()?.id;
    if (!id) return;
    this.service.list(this.page()).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: result => {
        this.quizzes.set(result.quizzes);
        this.total.set(result.total);
        this.selected.set(result.quizzes.find(quiz => quiz.id === id) ?? null);
      }, error: error => this.error.set(this.message(error))
    });
  }

  private message(error: HttpErrorResponse): string {
    const message = error.error?.message;
    if ([400, 403, 404, 409, 412].includes(error.status) && typeof message === 'string') return message;
    if (error.status === 401) return 'Your session has expired. Please sign in again.';
    return 'Could not complete the request. Please try again.';
  }
}
