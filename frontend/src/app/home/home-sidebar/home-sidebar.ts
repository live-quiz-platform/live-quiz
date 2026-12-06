import { Component, input } from '@angular/core';
import { RouterLink, RouterLinkActive } from '@angular/router';
import { HomeIcon } from '../home-icon';
import { HomeSection } from '../home-navigation';

@Component({
  selector: 'app-home-sidebar',
  imports: [RouterLink, RouterLinkActive, HomeIcon],
  templateUrl: './home-sidebar.html',
  styleUrl: './home-sidebar.scss'
})
export class HomeSidebar {
  readonly sections = input<readonly HomeSection[]>([]);
}
