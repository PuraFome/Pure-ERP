import { Component, signal } from '@angular/core';
import { create } from '@bufbuild/protobuf';
import { createClient } from '@connectrpc/connect';
import { createConnectTransport } from '@connectrpc/connect-web';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatSelectModule } from '@angular/material/select';
import { CheckRequestSchema, HealthService } from './gen/stock/v1/health_pb';

type ThemeMode = 'system' | 'light' | 'dark';
type ApiStatus = 'checking' | 'connected' | 'offline';

const healthClient = createClient(
  HealthService,
  createConnectTransport({ baseUrl: '/api', fetch: csrfFetch }),
);

async function csrfFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const method = (init?.method ?? 'GET').toUpperCase();
  const headers = new Headers(init?.headers);
  if (method !== 'GET' && method !== 'HEAD' && method !== 'OPTIONS') {
    await fetch('/api/csrf', { credentials: 'same-origin' });
    const token = document.cookie
      .split('; ')
      .find((cookie) => cookie.startsWith('__Host-pure-erp-csrf='))
      ?.split('=').slice(1).join('=');
    if (token) headers.set('X-CSRF-Token', decodeURIComponent(token));
  }
  return fetch(input, { ...init, headers, credentials: 'same-origin' });
}

@Component({
  imports: [MatFormFieldModule, MatSelectModule],
  selector: 'app-root',
  styleUrl: './app.scss',
  templateUrl: './app.html',
})
export class App {
  protected readonly themeMode = signal<ThemeMode>(this.readThemeMode());
  protected readonly apiStatus = signal<ApiStatus>('checking');

  constructor() {
    this.applyTheme(this.themeMode());
    void this.checkApi();
  }

  protected setThemeMode(value: ThemeMode): void {
    this.themeMode.set(value);
    window.localStorage.setItem('pure-erp.theme', value);
    this.applyTheme(value);
  }

  private readThemeMode(): ThemeMode {
    const saved = window.localStorage.getItem('pure-erp.theme');
    return saved === 'light' || saved === 'dark' ? saved : 'system';
  }

  private applyTheme(mode: ThemeMode): void {
    const root = document.documentElement;
    root.classList.toggle('theme-light', mode === 'light');
    root.classList.toggle('theme-dark', mode === 'dark');
    root.style.colorScheme = mode === 'system' ? 'light dark' : mode;
  }

  private async checkApi(): Promise<void> {
    try {
      const response = await healthClient.check(create(CheckRequestSchema));
      this.apiStatus.set(response.status === 'healthy' ? 'connected' : 'offline');
    } catch {
      this.apiStatus.set('offline');
    }
  }
}
