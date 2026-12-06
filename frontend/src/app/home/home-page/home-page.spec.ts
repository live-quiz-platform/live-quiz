import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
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
});
