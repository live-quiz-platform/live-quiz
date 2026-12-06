import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';
import { HomeIcon } from '../home-icon';

@Component({
  selector: 'app-home-sidebar',
  imports: [RouterLink, HomeIcon],
  templateUrl: './home-sidebar.html',
  styleUrl: './home-sidebar.scss'
})
export class HomeSidebar {}
