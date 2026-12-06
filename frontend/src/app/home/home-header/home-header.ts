import { Component, DestroyRef, inject, input, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Router } from '@angular/router';
import { finalize } from 'rxjs';
import { AuthService, AuthUser, UserRole } from '../../auth/auth.service';
import { HomeIcon } from '../home-icon';

@Component({
  selector: 'app-home-header',
  imports: [HomeIcon],
  templateUrl: './home-header.html',
  styleUrl: './home-header.scss'
})
export class HomeHeader {
  readonly user = input<AuthUser | null>(null);
  readonly loading = input(false);
  readonly label = input('Overview');
  protected readonly signingOut = signal(false);
  protected readonly roleNames: Record<UserRole, string> = {
    student: 'Student', professor: 'Instructor', administrator: 'Administrator'
  };
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  private readonly destroyRef = inject(DestroyRef);

  protected signOut(): void {
    if (this.signingOut()) return;
    this.signingOut.set(true);
    this.auth.logout().pipe(
      takeUntilDestroyed(this.destroyRef),
      finalize(() => this.signingOut.set(false))
    ).subscribe({
      next: () => { void this.router.navigate(['/login']); },
      error: () => {
        void this.router.navigate(['/login'], { queryParams: { signOut: 'local' } });
      }
    });
  }
}
