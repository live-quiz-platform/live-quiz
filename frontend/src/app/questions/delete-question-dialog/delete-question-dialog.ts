import { AfterViewInit, Component, ElementRef, input, OnDestroy, output, viewChild } from '@angular/core';
import { HomeIcon } from '../../home/home-icon';
import { Question } from '../question.models';

@Component({
  selector: 'app-delete-question-dialog',
  imports: [HomeIcon],
  templateUrl: './delete-question-dialog.html',
  styleUrl: './delete-question-dialog.scss'
})
export class DeleteQuestionDialog implements AfterViewInit, OnDestroy {
  readonly question = input.required<Question>();
  readonly canDelete = input(false);
  readonly pending = input(false);
  readonly errorMessage = input('');
  readonly cancelled = output<void>();
  readonly confirmed = output<string>();
  private readonly dialog = viewChild<ElementRef<HTMLDialogElement>>('dialog');

  ngAfterViewInit(): void { this.dialog()?.nativeElement.showModal(); }

  ngOnDestroy(): void {
    const dialog = this.dialog()?.nativeElement;
    if (dialog?.open) dialog.close();
  }

  protected cancel(event?: Event): void {
    event?.preventDefault();
    if (this.pending()) return;
    this.dialog()?.nativeElement.close();
    this.cancelled.emit();
  }

  protected confirm(): void {
    if (!this.canDelete() || this.pending()) return;
    this.confirmed.emit(this.question().id);
  }
}
