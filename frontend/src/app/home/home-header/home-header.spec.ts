import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { UserRole } from '../../auth/auth.service';
import { HomeHeader } from './home-header';

describe('HomeHeader', () => {
  let fixture: ComponentFixture<HomeHeader>;
  let element: HTMLElement;
  let http: HttpTestingController;

  beforeEach(async () => {
    sessionStorage.setItem('live-quiz-session', JSON.stringify({
      accessToken: 'access-1', refreshToken: 'refresh-1', userId: 'user-1', role: 'student',
      expiresAt: Math.floor(Date.now() / 1000) + 900,
      refreshExpiresAt: Math.floor(Date.now() / 1000) + 604800
    }));
    await TestBed.configureTestingModule({ imports: [HomeHeader], providers: [
      provideRouter([]), provideHttpClient(), provideHttpClientTesting()
    ] }).compileComponents();
    vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(HomeHeader);
    element = fixture.nativeElement;
    fixture.detectChanges();
  });
  afterEach(() => { http.verify(); sessionStorage.clear(); });

  it.each<[UserRole, string]>([
    ['student', 'Student'], ['professor', 'Instructor'], ['administrator', 'Administrator']
  ])('shows the verified %s role', (role, label) => {
    fixture.componentRef.setInput('user', {userId:'user-1',role});
    fixture.detectChanges();
    expect(element.querySelector('.role-badge')?.textContent).toContain(label);
    expect(element.textContent).not.toContain('user-1');
  });

  it('sends one logout request and clears the local session', () => {
    const button = element.querySelector<HTMLButtonElement>('.sign-out-button')!;
    button.click();
    button.click();
    fixture.detectChanges();
    expect(button.disabled).toBe(true);
    expect(button.textContent).toContain('Signing out...');
    const request = http.expectOne('/api/auth/logout');
    expect(request.request.body).toEqual({refreshToken:'refresh-1'});
    expect(sessionStorage.getItem('live-quiz-session')).toBeNull();
    request.flush({success:true});
    expect(TestBed.inject(Router).navigate).toHaveBeenCalledWith(['/login']);
  });

  it('returns to login with a clear local sign-out state when the BFF is unavailable', () => {
    element.querySelector<HTMLButtonElement>('.sign-out-button')!.click();
    http.expectOne('/api/auth/logout').flush({}, {status:503,statusText:'Unavailable'});
    expect(TestBed.inject(Router).navigate).toHaveBeenCalledWith(['/login'], {queryParams:{signOut:'local'}});
    expect(sessionStorage.getItem('live-quiz-session')).toBeNull();
  });
});
