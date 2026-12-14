import { Routes } from '@angular/router';
import { authGuard } from './auth/auth.guard';

export const routes: Routes = [
  {
    path: 'login',
    loadComponent: () =>
      import('./auth/login-page/login-page').then((page) => page.LoginPage),
    title: 'Sign in | Live Quiz'
  },
  {
    path: 'forgot-password',
    loadComponent: () =>
      import('./auth/forgot-password-page/forgot-password-page').then((page) => page.ForgotPasswordPage),
    title: 'Forgot Password | Live Quiz'
  },
  {
    path: 'sign-up',
    loadComponent: () =>
      import('./auth/sign-up-page/sign-up-page').then((page) => page.SignUpPage),
    title: 'Sign Up | Live Quiz'
  },
  {
    path: 'home',
    loadComponent: () =>
      import('./home/home-page/home-page').then((page) => page.HomePage),
    canActivate: [authGuard],
    title: 'Home | Live Quiz'
  },
  {
    path: 'questions',
    loadComponent: () =>
      import('./questions/question-bank-page/question-bank-page').then((page) => page.QuestionBankPage),
    canActivate: [authGuard],
    title: 'Question bank | Live Quiz'
  },
  {
    path: 'quizzes',
    loadComponent: () => import('./quizzes/quiz-page').then(page => page.QuizPage),
    canActivate: [authGuard],
    title: 'Quizzes | Live Quiz'
  },
  { path: 'account', redirectTo: 'home', pathMatch: 'full' },
  { path: '', redirectTo: 'login', pathMatch: 'full' },
  { path: '**', redirectTo: 'login' }
];
