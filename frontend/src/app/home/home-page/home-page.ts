import { HttpErrorResponse } from '@angular/common/http';
import { Component, DestroyRef, inject, OnInit, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Router } from '@angular/router';
import { finalize } from 'rxjs';
import { AuthService, AuthUser } from '../../auth/auth.service';
import { HomeHeader } from '../home-header/home-header';
import { HomeSidebar } from '../home-sidebar/home-sidebar';

@Component({
  selector: 'app-home-page',
  imports: [HomeHeader, HomeSidebar],
  templateUrl: './home-page.html',
  styleUrl: './home-page.scss'
})
export class HomePage implements OnInit {
  protected readonly user = signal<AuthUser | null>(null);
  protected readonly loading = signal(false);
  protected readonly errorMessage = signal('');
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  private readonly destroyRef = inject(DestroyRef);

  ngOnInit(): void { this.loadUser(); }

  protected loadUser(): void {
    if (this.loading()) return;
    this.loading.set(true);
    this.user.set(null);
    this.errorMessage.set('');
    this.auth.me().pipe(
      takeUntilDestroyed(this.destroyRef),
      finalize(() => this.loading.set(false))
    ).subscribe({
      next: (user) => this.user.set(user),
      error: (error: HttpErrorResponse) => {
        if (error.status === 401) {
          this.auth.clearSession();
          void this.router.navigate(['/login'], {queryParams:{sessionExpired:'true'}});
          return;
        }
        this.errorMessage.set('Could not load your account. Please try again.');
      }
    });
  }
}
