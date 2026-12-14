import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import { App } from './app';
import { routes } from './app.routes';
import { authInterceptor } from './auth/auth.interceptor';

describe('App', () => {
  beforeEach(async () => {
    sessionStorage.clear();
    await TestBed.configureTestingModule({
      imports: [App],
      providers: [provideRouter(routes), provideHttpClient(withInterceptors([authInterceptor])), provideHttpClientTesting()]
    }).compileComponents();
  });

  it('should create the app', () => {
    const fixture = TestBed.createComponent(App);
    expect(fixture.componentInstance).toBeTruthy();
  });

  it('should open the login page from the default route', async () => {
    const harness = await RouterTestingHarness.create('/');
    expect(TestBed.inject(Router).url).toBe('/login');
    expect(harness.routeNativeElement?.querySelector('h1')?.textContent)
      .toContain('Welcome back!');
  });

  it('should open password recovery without submitting login and return to sign in', async () => {
    const harness = await RouterTestingHarness.create('/login');
    const router = TestBed.inject(Router);

    harness.routeNativeElement!.querySelector<HTMLAnchorElement>('.forgot-password-button')!.click();
    await harness.fixture.whenStable();
    harness.detectChanges();

    expect(router.url).toBe('/forgot-password');
    expect(harness.routeNativeElement?.querySelector('h1')?.textContent)
      .toBe('Forgot your password?');
    expect(harness.routeNativeElement?.querySelector('[role="alert"]')).toBeNull();
    expect(harness.routeNativeElement?.querySelector('input[type="password"]')).toBeNull();

    harness.routeNativeElement!.querySelector<HTMLAnchorElement>('.back-to-login')!.click();
    await harness.fixture.whenStable();
    harness.detectChanges();

    expect(router.url).toBe('/login');
    expect(harness.routeNativeElement?.querySelector('h1')?.textContent)
      .toBe('Welcome back!');
    expect(harness.routeNativeElement?.querySelector('[role="alert"]')).toBeNull();
  });

  it('should navigate to sign up, protect both password fields and return to login', async () => {
    const harness = await RouterTestingHarness.create('/login');
    const router = TestBed.inject(Router);
    harness.routeNativeElement!.querySelector<HTMLAnchorElement>('.sign-up-button')!.click();
    await harness.fixture.whenStable();
    harness.detectChanges();

    expect(router.url).toBe('/sign-up');
    expect(harness.routeNativeElement?.querySelector('h1')?.textContent)
      .toBe('Create your account');
    expect(harness.routeNativeElement?.querySelectorAll('input').length).toBe(4);
    expect(harness.routeNativeElement?.querySelector('[role="alert"]')).toBeNull();

    const page = harness.routeNativeElement!;
    const characters = page.querySelector('app-login-characters')!;
    page.querySelector<HTMLInputElement>('#sign-up-password')!.focus();
    harness.detectChanges();
    expect(characters.classList.contains('password-active')).toBe(true);
    page.querySelector<HTMLInputElement>('#sign-up-confirm-password')!.focus();
    harness.detectChanges();
    expect(characters.classList.contains('password-active')).toBe(true);
    page.querySelector<HTMLInputElement>('#sign-up-username')!.focus();
    harness.detectChanges();
    expect(characters.classList.contains('password-active')).toBe(false);

    page.querySelector<HTMLAnchorElement>('.sign-in-link')!.click();
    await harness.fixture.whenStable();
    harness.detectChanges();
    expect(router.url).toBe('/login');
    expect(harness.routeNativeElement?.querySelector('[role="alert"]')).toBeNull();
  });

  it.each(['/home', '/account', '/questions'])('redirects an anonymous visit to %s to sign in', async (url) => {
    const harness = await RouterTestingHarness.create(url);
    expect(TestBed.inject(Router).url).toBe('/login');
    expect(harness.routeNativeElement?.querySelector('h1')?.textContent).toBe('Welcome back!');
  });

  function saveSession(accessExpired = false, refreshExpired = false): void {
    sessionStorage.setItem('live-quiz-session', JSON.stringify({
      accessToken:'access-1',refreshToken:'refresh-1',userId:'user-1',role:'student',
      expiresAt:accessExpired ? 1 : Math.floor(Date.now()/1000)+900,
      refreshExpiresAt:refreshExpired ? 1 : Math.floor(Date.now()/1000)+604800
    }));
  }

  it('restores a valid home visit and verifies the user through the BFF', async () => {
    saveSession();
    const harness = await RouterTestingHarness.create('/account');
    const http = TestBed.inject(HttpTestingController);
    expect(TestBed.inject(Router).url).toBe('/home');
    expect(harness.routeNativeElement?.querySelector('.role-badge')).toBeNull();
    http.expectOne('/api/me').flush({userId:'user-1',role:'student'});
    harness.detectChanges();
    expect(harness.routeNativeElement?.querySelector('.role-badge')?.textContent).toContain('Student');
    http.verify();
  });

  it('opens the instructor question bank and marks its navigation as current', async () => {
    saveSession();
    const harness = await RouterTestingHarness.create('/questions');
    const http = TestBed.inject(HttpTestingController);
    http.expectOne('/api/me').flush({userId:'user-1',role:'professor'});
    http.expectOne('/api/questions?page=1&pageSize=10').flush({questions:[],total:0});
    harness.detectChanges();
    await harness.fixture.whenStable();
    harness.detectChanges();
    expect(harness.routeNativeElement?.querySelector('[aria-current="page"]')?.textContent).toContain('Question bank');
    expect(harness.routeNativeElement?.querySelector('.home-link')?.getAttribute('aria-current')).toBeNull();
    http.verify();
  });

  it('rejects an expired saved session before opening home', async () => {
    saveSession(true, true);
    await RouterTestingHarness.create('/home');
    expect(TestBed.inject(Router).url).toBe('/login');
    TestBed.inject(HttpTestingController).expectNone('/api/me');
    TestBed.inject(HttpTestingController).expectNone('/api/auth/refresh');
  });

  it('renews an expired access token before loading home', async () => {
    saveSession(true);
    const harness = await RouterTestingHarness.create('/home');
    const http = TestBed.inject(HttpTestingController);
    http.expectOne('/api/auth/refresh').flush({
      accessToken:'access-2',refreshToken:'refresh-2',userId:'user-1',role:'student',
      expiresAt:Math.floor(Date.now()/1000)+900,refreshExpiresAt:Math.floor(Date.now()/1000)+604800
    });
    const me = http.expectOne('/api/me');
    expect(me.request.headers.get('Authorization')).toBe('Bearer access-2');
    me.flush({userId:'user-1',role:'student'});
    harness.detectChanges();
    expect(TestBed.inject(Router).url).toBe('/home');
    expect(harness.routeNativeElement?.querySelector('.role-badge')?.textContent).toContain('Student');
    http.verify();
  });

  it('returns to login if the saved session is rejected and cannot be refreshed', async () => {
    saveSession();
    const harness = await RouterTestingHarness.create('/home');
    const http = TestBed.inject(HttpTestingController);
    http.expectOne('/api/me').flush({}, {status:401,statusText:'Unauthorized'});
    http.expectOne('/api/auth/refresh').flush({}, {status:401,statusText:'Unauthorized'});
    await harness.fixture.whenStable();
    harness.detectChanges();
    expect(TestBed.inject(Router).url).toBe('/login?sessionExpired=true');
    expect(sessionStorage.getItem('live-quiz-session')).toBeNull();
    expect(harness.routeNativeElement?.textContent).toContain('Your session has expired.');
    http.verify();
  });
});
