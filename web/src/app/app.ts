import { Component, inject, InjectionToken, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { create } from '@bufbuild/protobuf';
import { createClient, type Client } from '@connectrpc/connect';
import { createConnectTransport } from '@connectrpc/connect-web';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import {
  AuthenticationStep,
  CheckRequestSchema,
  CompleteTOTPRequestSchema,
  GetCurrentIdentityRequestSchema,
  HealthService,
  IdentityService,
  LoginRequestSchema,
  LogoutRequestSchema,
  SelectTenantRequestSchema,
  type GetCurrentIdentityResponse,
  type TenantChoice,
} from './gen/stock/v1/health_pb';

type ThemeMode = 'system' | 'light' | 'dark';
type ApiStatus = 'checking' | 'connected' | 'offline';
type AuthView = 'loading' | 'login' | 'tenants' | 'totp' | 'totpSetup' | 'authenticated';

const transport = createConnectTransport({ baseUrl: '/api', fetch: csrfFetch });

export const HEALTH_CLIENT = new InjectionToken<Pick<Client<typeof HealthService>, 'check'>>('HEALTH_CLIENT', {
  providedIn: 'root',
  factory: () => createClient(HealthService, transport),
});

export const IDENTITY_CLIENT = new InjectionToken<Client<typeof IdentityService>>('IDENTITY_CLIENT', {
  providedIn: 'root',
  factory: () => createClient(IdentityService, transport),
});

const localeOptions = [
  { code: 'pt-BR', name: 'Português (Brasil)', approved: true },
  { code: 'bg-BG', name: 'Български', approved: false },
  { code: 'hr-HR', name: 'Hrvatski', approved: false },
  { code: 'cs-CZ', name: 'Čeština', approved: false },
  { code: 'da-DK', name: 'Dansk', approved: false },
  { code: 'nl-NL', name: 'Nederlands', approved: false },
  { code: 'en-GB', name: 'English', approved: false },
  { code: 'et-EE', name: 'Eesti', approved: false },
  { code: 'fi-FI', name: 'Suomi', approved: false },
  { code: 'fr-FR', name: 'Français', approved: false },
  { code: 'de-DE', name: 'Deutsch', approved: false },
  { code: 'el-GR', name: 'Ελληνικά', approved: false },
  { code: 'hu-HU', name: 'Magyar', approved: false },
  { code: 'ga-IE', name: 'Gaeilge', approved: false },
  { code: 'it-IT', name: 'Italiano', approved: false },
  { code: 'lv-LV', name: 'Latviešu', approved: false },
  { code: 'lt-LT', name: 'Lietuvių', approved: false },
  { code: 'mt-MT', name: 'Malti', approved: false },
  { code: 'pl-PL', name: 'Polski', approved: false },
  { code: 'pt-PT', name: 'Português (Portugal)', approved: false },
  { code: 'ro-RO', name: 'Română', approved: false },
  { code: 'sk-SK', name: 'Slovenčina', approved: false },
  { code: 'sl-SI', name: 'Slovenščina', approved: false },
  { code: 'es-ES', name: 'Español', approved: false },
  { code: 'sv-SE', name: 'Svenska', approved: false },
];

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
  imports: [FormsModule, MatButtonModule, MatFormFieldModule, MatInputModule, MatSelectModule],
  selector: 'app-root',
  styleUrl: './app.scss',
  templateUrl: './app.html',
})
export class App {
  private readonly healthClient = inject(HEALTH_CLIENT);
  private readonly identityClient = inject(IDENTITY_CLIENT);
  protected readonly themeMode = signal<ThemeMode>(this.readThemeMode());
  protected readonly apiStatus = signal<ApiStatus>('checking');
  protected readonly authView = signal<AuthView>('loading');
  protected readonly identity = signal<GetCurrentIdentityResponse | null>(null);
  protected readonly tenantChoices = signal<TenantChoice[]>([]);
  protected readonly totpSecret = signal('');
  protected readonly errorMessage = signal('');
  protected readonly busy = signal(false);
  protected readonly locales = localeOptions;
  protected emailValue = '';
  protected passwordValue = '';
  protected totpCode = '';

  constructor() {
    this.applyTheme(this.themeMode());
    void this.checkApi();
    void this.restoreIdentity();
  }

  protected setThemeMode(value: ThemeMode): void {
    this.themeMode.set(value);
    window.localStorage.setItem('pure-erp.theme', value);
    this.applyTheme(value);
  }

  protected async login(): Promise<void> {
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      const response = await this.identityClient.login(create(LoginRequestSchema, {
        email: this.emailValue,
        password: this.passwordValue,
      }));
      this.passwordValue = '';
      this.tenantChoices.set(response.tenantChoices);
      this.authView.set('tenants');
    } catch {
      this.errorMessage.set('Não foi possível entrar. Confira e-mail e senha ou aguarde antes de tentar novamente.');
    } finally {
      this.busy.set(false);
    }
  }

  protected async selectTenant(tenantId: string): Promise<void> {
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      const response = await this.identityClient.selectTenant(create(SelectTenantRequestSchema, { tenantId }));
      if (response.nextStep === AuthenticationStep.TOTP_REQUIRED) {
        this.authView.set('totp');
      } else if (response.nextStep === AuthenticationStep.TOTP_SETUP_REQUIRED) {
        this.totpSecret.set(response.totpSecret);
        this.authView.set('totpSetup');
      } else {
        await this.restoreIdentity();
      }
    } catch {
      this.errorMessage.set('Não foi possível selecionar esta loja. Entre novamente e tente outra vez.');
      this.authView.set('login');
    } finally {
      this.busy.set(false);
    }
  }

  protected async completeTOTP(): Promise<void> {
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      await this.identityClient.completeTOTP(create(CompleteTOTPRequestSchema, { code: this.totpCode }));
      this.totpCode = '';
      this.totpSecret.set('');
      await this.restoreIdentity();
    } catch {
      this.errorMessage.set('Código inválido ou expirado. Confira o relógio do dispositivo autenticador e tente novamente.');
    } finally {
      this.busy.set(false);
    }
  }

  protected async logout(): Promise<void> {
    this.busy.set(true);
    try {
      await this.identityClient.logout(create(LogoutRequestSchema));
    } finally {
      this.identity.set(null);
      this.authView.set('login');
      this.busy.set(false);
    }
  }

  protected async backToLogin(): Promise<void> {
    this.errorMessage.set('');
    this.tenantChoices.set([]);
    this.passwordValue = '';
    this.authView.set('login');
  }

  private async restoreIdentity(): Promise<void> {
    try {
      const response = await this.identityClient.getCurrentIdentity(create(GetCurrentIdentityRequestSchema));
      this.identity.set(response);
      this.authView.set('authenticated');
    } catch {
      this.identity.set(null);
      this.authView.set('login');
    }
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
      const response = await this.healthClient.check(create(CheckRequestSchema));
      this.apiStatus.set(response.status === 'healthy' ? 'connected' : 'offline');
    } catch {
      this.apiStatus.set('offline');
    }
  }
}
