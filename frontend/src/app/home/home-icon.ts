import { Component, input } from '@angular/core';

export type HomeIconName = 'home' | 'groups' | 'session' | 'statistics' | 'questions' | 'quizzes' | 'accounts' | 'logout' | 'lock' | 'arrow' | 'trash';

@Component({
  selector: 'app-home-icon',
  template: `
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"
      stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">
      @switch (name()) {
        @case ('home') { <path d="m3 10 9-7 9 7v10H3Z"/><path d="M9 20v-7h6v7"/> }
        @case ('groups') { <circle cx="9" cy="8" r="3"/><path d="M3 21v-3a6 6 0 0 1 12 0v3M16 5a3 3 0 0 1 0 6M18 15a5 5 0 0 1 3 5v1"/> }
        @case ('session') { <path d="m13 2-9 12h7l-1 8 10-12h-7Z"/> }
        @case ('statistics') { <path d="M4 3v17h17M8 16v-4M13 16V8M18 16V5"/> }
        @case ('questions') { <path d="M4 4h6a3 3 0 0 1 3 3v14a4 4 0 0 0-4-3H4ZM13 7a3 3 0 0 1 3-3h5v14h-5a4 4 0 0 0-3 3"/> }
        @case ('quizzes') { <rect x="5" y="4" width="15" height="17" rx="2"/><path d="M8 2v4M17 2v4M9 11h7M9 15h5"/> }
        @case ('accounts') { <circle cx="12" cy="8" r="4"/><path d="M4 21v-2a8 8 0 0 1 16 0v2"/> }
        @case ('logout') { <path d="M9 4H4v16h5M9 12h12m-5-5 5 5-5 5"/> }
        @case ('lock') { <rect x="5" y="10" width="14" height="11" rx="2"/><path d="M8 10V7a4 4 0 0 1 8 0v3M12 14v3"/> }
        @case ('trash') { <path d="M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7M14 10v7"/> }
        @case ('arrow') { <path d="M4 12h16m-6-6 6 6-6 6"/> }
      }
    </svg>
  `,
  styles: [':host { display: inline-flex; width: 20px; height: 20px; flex: 0 0 auto; } svg { width: 100%; height: 100%; }']
})
export class HomeIcon {
  readonly name = input.required<HomeIconName>();
}
