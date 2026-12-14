import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { authInterceptor } from '../../auth/auth.interceptor';
import { HomePage } from './home-page';

describe('HomePage', () => {
  let fixture: ComponentFixture<HomePage>;
  let element: HTMLElement;
  let http: HttpTestingController;
  beforeEach(async () => {
    sessionStorage.setItem('live-quiz-session', JSON.stringify({
      accessToken:'access-1',refreshToken:'refresh-1',userId:'user-1',role:'student',
      expiresAt:Math.floor(Date.now()/1000)+900,refreshExpiresAt:Math.floor(Date.now()/1000)+604800
    }));
    await TestBed.configureTestingModule({imports:[HomePage],providers:[
      provideRouter([]),provideHttpClient(withInterceptors([authInterceptor])),provideHttpClientTesting()
    ]}).compileComponents();
    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(HomePage);
    element = fixture.nativeElement;
    fixture.detectChanges();
  });
  afterEach(() => {http.verify();sessionStorage.clear();});

  it('shows the role and success message only after the BFF verifies the session', () => {
    expect(element.textContent).toContain('Checking your session.');
    expect(element.querySelector('.role-badge')).toBeNull();
    const request = http.expectOne('/api/me');
    expect(request.request.headers.get('Authorization')).toBe('Bearer access-1');
    request.flush({userId:'user-1',role:'student'});
    fixture.detectChanges();
    expect(element.textContent).toContain('You have successfully signed in.');
    expect(element.querySelector('.role-badge')?.textContent).toContain('Student');
    expect(element.textContent).not.toContain('user-1');
  });

  it('allows retrying a temporary account error without displaying an unverified role', () => {
    http.expectOne('/api/me').flush({}, {status:503,statusText:'Unavailable'});
    fixture.detectChanges();
    expect(element.querySelector('[role="alert"]')?.textContent).toContain('Please try again.');
    expect(element.querySelector('.role-badge')).toBeNull();
    element.querySelector<HTMLButtonElement>('.retry-button')!.click();
    fixture.detectChanges();
    http.expectOne('/api/me').flush({userId:'user-1',role:'professor'});
    fixture.detectChanges();
    expect(element.querySelector('.role-badge')?.textContent).toContain('Instructor');
    expect(element.querySelector('[role="alert"]')).toBeNull();
  });

  it.each([
    {role:'student', expected:['groups','session','statistics']},
    {role:'professor', expected:['questions','quizzes','groups','session','statistics']},
    {role:'administrator', expected:['accounts']}
  ])('shows only the $role destinations from the verified role', ({role,expected}) => {
    expect(element.querySelectorAll('.section-card').length).toBe(0);
    expect(element.querySelectorAll('.reserved-link').length).toBe(0);
    http.expectOne('/api/me').flush({userId:'user-1',role});
    fixture.detectChanges();
    const cardIds = [...element.querySelectorAll('.section-card')].map(card => card.getAttribute('data-section'));
    const navIds = [...element.querySelectorAll('.reserved-link, .section-navigation-link')].map(link => link.getAttribute('data-section'));
    expect(cardIds).toEqual(expected);
    expect(navIds).toEqual(expected);
  });

  it('keeps destinations without implemented routes disabled without making extra API calls', () => {
    http.expectOne('/api/me').flush({userId:'user-1',role:'professor'});
    fixture.detectChanges();
    const router = TestBed.inject(Router);
    vi.spyOn(router,'navigateByUrl').mockResolvedValue(true);
    const buttons = [...element.querySelectorAll<HTMLButtonElement>('button.reserved-link, button.section-button')];
    expect(buttons.length).toBe(6);
    const questionLinks = element.querySelectorAll<HTMLAnchorElement>('a[href="/questions"]');
    expect(questionLinks.length).toBe(2);
    expect(element.querySelectorAll('a[href="/quizzes"]').length).toBe(2);
    for (const button of buttons) {
      expect(button.disabled).toBe(true);
      expect(button.getAttribute('aria-label')).toContain('coming soon');
      button.click();
    }
    expect(router.navigateByUrl).not.toHaveBeenCalled();
    http.expectNone(request => request.url !== '/api/me');
  });
});
