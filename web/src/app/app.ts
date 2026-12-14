import { Component, inject, InjectionToken, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { create } from '@bufbuild/protobuf';
import { createClient, type Client } from '@connectrpc/connect';
import { createConnectTransport } from '@connectrpc/connect-web';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { NavigationEnd, Router, RouterLink, RouterOutlet } from '@angular/router';
import { interfaceLocaleOptions, supportedInterfaceLocales } from './locale-translations';
import { getProductMessage } from './catalog/product-translations';
import { getInventoryMessage } from './inventory/inventory-translations';
import { getCashRegisterMessage } from './cash/cash-register-translations';
import { getFiscalProfileMessage } from './settings/fiscal-profile-translations';
import { getCashSessionMessage } from './cash/cash-session-translations';
import { getSalesMessage } from './sales/sales-translations';
import { getReportsMessage } from './reports/reports-translations';
import { getAccountShellMessage } from './auth/account-shell-translations';
import { getCatalogRequestAdminMessage } from './catalog/catalog-request-admin-translations';
import { getFiscalDemoMessage } from './fiscal-demo/fiscal-demo-translations';
import { getTermsAcceptanceMessage } from './auth/terms-acceptance-translations';
import { getUnsavedChangesMessage } from './unsaved-changes-translations';
import {
  AuthenticationStep,
  CheckRequestSchema,
  CompleteTOTPRequestSchema,
  GetCurrentIdentityRequestSchema,
  GetCurrentTermsDocumentRequestSchema,
  AcceptTermsDocumentRequestSchema,
  HealthService,
  IdentityService,
  LoginRequestSchema,
  LogoutRequestSchema,
  SelectTenantRequestSchema,
  type GetCurrentIdentityResponse,
  type GetCurrentTermsDocumentResponse,
  type TenantChoice,
} from './gen/stock/v1/health_pb';

type ThemeMode = 'system' | 'light' | 'dark';
type ApiStatus = 'checking' | 'connected' | 'offline';
type AuthView =
  'loading' | 'login' | 'tenants' | 'totp' | 'totpSetup' | 'terms' | 'authenticated' | 'public';

export const API_TRANSPORT = createConnectTransport({ baseUrl: '/api', fetch: csrfFetch });

export const HEALTH_CLIENT = new InjectionToken<Pick<Client<typeof HealthService>, 'check'>>(
  'HEALTH_CLIENT',
  {
    providedIn: 'root',
    factory: () => createClient(HealthService, API_TRANSPORT),
  },
);

export const IDENTITY_CLIENT = new InjectionToken<Client<typeof IdentityService>>(
  'IDENTITY_CLIENT',
  {
    providedIn: 'root',
    factory: () => createClient(IdentityService, API_TRANSPORT),
  },
);

const localeOptions = interfaceLocaleOptions();

async function csrfFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const method = (init?.method ?? 'GET').toUpperCase();
  const headers = new Headers(init?.headers);
  if (method !== 'GET' && method !== 'HEAD' && method !== 'OPTIONS') {
    await fetch('/api/csrf', { credentials: 'same-origin' });
    const token = document.cookie
      .split('; ')
      .find((cookie) => cookie.startsWith('__Host-pure-erp-csrf='))
      ?.split('=')
      .slice(1)
      .join('=');
    if (token) headers.set('X-CSRF-Token', decodeURIComponent(token));
  }
  return fetch(input, { ...init, headers, credentials: 'same-origin' });
}

@Component({
  imports: [
    FormsModule,
    MatButtonModule,
    MatFormFieldModule,
    MatInputModule,
    MatSelectModule,
    RouterLink,
    RouterOutlet,
  ],
  selector: 'app-root',
  styleUrl: './app.scss',
  templateUrl: './app.html',
})
export class App {
  private readonly healthClient = inject(HEALTH_CLIENT);
  private readonly identityClient = inject(IDENTITY_CLIENT);
  protected readonly router = inject(Router);
  private readonly shellRoute = signal(this.isShellPath(this.router.url));
  protected readonly themeMode = signal<ThemeMode>(this.readThemeMode());
  protected readonly apiStatus = signal<ApiStatus>('checking');
  protected readonly authView = signal<AuthView>('loading');
  protected readonly identity = signal<GetCurrentIdentityResponse | null>(null);
  protected readonly termsDocument = signal<GetCurrentTermsDocumentResponse | null>(null);
  protected readonly termsConfirmed = signal(false);
  protected readonly termsLoadError = signal(false);
  protected readonly termsLoading = signal(false);
  protected readonly tenantChoices = signal<TenantChoice[]>([]);
  protected readonly totpSecret = signal('');
  protected readonly errorMessage = signal('');
  protected readonly busy = signal(false);
  protected readonly locales = localeOptions;
  protected readonly selectedLocale = signal(this.readLocale());
  protected emailValue = '';
  protected passwordValue = '';
  protected totpCode = '';

  constructor() {
    this.router.events.subscribe((event) => {
      if (event instanceof NavigationEnd)
        this.shellRoute.set(this.isShellPath(event.urlAfterRedirects));
    });
    this.applyTheme(this.themeMode());
    void this.checkApi();
    void this.restoreIdentity();
  }

  protected setThemeMode(value: ThemeMode): void {
    this.themeMode.set(value);
    window.localStorage.setItem('pure-erp.theme', value);
    this.applyTheme(value);
  }

  protected setLocale(value: string): void {
    if (!(supportedInterfaceLocales as readonly string[]).includes(value)) return;
    if (value === this.selectedLocale()) return;
    const hasUnsavedForm = document.querySelector('form.ng-dirty') !== null;
    if (hasUnsavedForm && !window.confirm(getUnsavedChangesMessage(this.selectedLocale()))) return;
    window.localStorage.setItem('pure-erp.locale', value);
    const url = new URL(window.location.href);
    if (value === 'pt-BR') url.searchParams.delete('locale');
    else url.searchParams.set('locale', value);
    window.location.assign(url.toString());
  }

  protected productNavLabel(): string {
    return getProductMessage(this.selectedLocale(), 'title');
  }

  protected inventoryNavLabel(): string {
    return getInventoryMessage(this.selectedLocale(), 'title');
  }

  protected cashRegisterNavLabel(): string {
    return getCashRegisterMessage(this.selectedLocale(), 'title');
  }

  protected fiscalProfileNavLabel(): string {
    return getFiscalProfileMessage(this.selectedLocale(), 'title');
  }

  protected cashSessionNavLabel(): string {
    return getCashSessionMessage(this.selectedLocale(), 'title');
  }

  protected salesNavLabel(): string {
    return getSalesMessage(this.selectedLocale(), 'title');
  }

  protected fiscalDemoNavLabel(): string {
    return getFiscalDemoMessage(this.selectedLocale(), 'title');
  }

  protected reportsNavLabel(): string {
    return getReportsMessage(this.selectedLocale(), 'title');
  }

  protected accessNavLabel(): string {
    return getAccountShellMessage(this.selectedLocale(), 'access');
  }

  protected privacyNavLabel(): string {
    return getCatalogRequestAdminMessage(this.selectedLocale(), 'title');
  }

  protected termsMessage(key: Parameters<typeof getTermsAcceptanceMessage>[1]): string {
    return getTermsAcceptanceMessage(this.selectedLocale(), key);
  }

  protected catalogRequestsNavLabel(): string {
    return getCatalogRequestAdminMessage(this.selectedLocale(), 'queueTitle');
  }

  protected accountMessage(key: 'forgotPassword' | 'skipToContent'): string {
    return getAccountShellMessage(this.selectedLocale(), key);
  }

  protected isShellRoute(): boolean {
    return this.shellRoute();
  }

  private isShellPath(url: string): boolean {
    const path = url.split('?')[0];
    return (
      [
        '/catalog/categories',
        '/catalog/products',
        '/catalog/requests',
        '/inventory',
        '/settings/cash-registers',
        '/settings/fiscal-profile',
        '/settings/privacy',
        '/settings/privacy/rights',
        '/settings/access',
        '/cash',
        '/sales',
        '/fiscal-demo',
        '/reports',
        '/reset-password',
      ].includes(path) || path.startsWith('/invite/')
    );
  }

  protected async login(): Promise<void> {
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      const response = await this.identityClient.login(
        create(LoginRequestSchema, {
          email: this.emailValue,
          password: this.passwordValue,
        }),
      );
      this.passwordValue = '';
      this.tenantChoices.set(response.tenantChoices);
      this.authView.set('tenants');
    } catch {
      this.errorMessage.set(
        'Não foi possível entrar. Confira e-mail e senha ou aguarde antes de tentar novamente.',
      );
    } finally {
      this.busy.set(false);
    }
  }

  protected async selectTenant(tenantId: string): Promise<void> {
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      const response = await this.identityClient.selectTenant(
        create(SelectTenantRequestSchema, { tenantId }),
      );
      if (response.nextStep === AuthenticationStep.TOTP_REQUIRED) {
        this.authView.set('totp');
      } else if (response.nextStep === AuthenticationStep.TOTP_SETUP_REQUIRED) {
        this.totpSecret.set(response.totpSecret);
        this.authView.set('totpSetup');
      } else {
        await this.restoreIdentity();
      }
    } catch {
      this.errorMessage.set(
        'Não foi possível selecionar esta loja. Entre novamente e tente outra vez.',
      );
      this.authView.set('login');
    } finally {
      this.busy.set(false);
    }
  }

  protected async completeTOTP(): Promise<void> {
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      await this.identityClient.completeTOTP(
        create(CompleteTOTPRequestSchema, { code: this.totpCode }),
      );
      this.totpCode = '';
      this.totpSecret.set('');
      await this.restoreIdentity();
    } catch {
      this.errorMessage.set(
        'Código inválido ou expirado. Confira o relógio do dispositivo autenticador e tente novamente.',
      );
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

  protected async acceptTerms(): Promise<void> {
    const document = this.termsDocument();
    if (!document || !this.termsConfirmed() || this.busy()) return;
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      const response = await this.identityClient.acceptTermsDocument(
        create(AcceptTermsDocumentRequestSchema, {
          version: document.version,
          locale: document.locale,
          sha256: document.sha256,
        }),
      );
      if (!response.accepted) throw new Error('terms acceptance not recorded');
      this.termsDocument.set(null);
      this.termsConfirmed.set(false);
      await this.restoreIdentity();
    } catch {
      this.errorMessage.set('Não foi possível registrar o aceite. Tente novamente.');
    } finally {
      this.busy.set(false);
    }
  }

  protected async retryTermsLoad(): Promise<void> {
    const locale = this.identity()?.defaultLocale || 'pt-BR';
    this.termsLoadError.set(false);
    this.termsLoading.set(true);
    try {
      const document = await this.identityClient.getCurrentTermsDocument(
        create(GetCurrentTermsDocumentRequestSchema, { locale }),
      );
      this.termsDocument.set(document);
    } catch {
      this.termsLoadError.set(true);
    } finally {
      this.termsLoading.set(false);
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
      const response = await this.identityClient.getCurrentIdentity(
        create(GetCurrentIdentityRequestSchema),
      );
      this.identity.set(response);
      this.termsDocument.set(null);
      this.termsConfirmed.set(false);
      this.termsLoadError.set(false);
      this.termsLoading.set(false);
      if (
        response.activeTermsVersion &&
        response.acceptedTermsVersion !== response.activeTermsVersion
      ) {
        this.authView.set('terms');
        await this.retryTermsLoad();
        return;
      }
      this.authView.set('authenticated');
    } catch {
      if (this.identity()?.activeTermsVersion) {
        this.authView.set('terms');
        this.termsLoadError.set(true);
      } else {
        this.identity.set(null);
        this.authView.set(
          /^\/store\/[a-z0-9-]+$/.test(window.location.pathname) ||
            /^\/invite\/[0-9a-f-]+$/i.test(window.location.pathname) ||
            window.location.pathname === '/reset-password'
            ? 'public'
            : 'login',
        );
      }
    }
  }

  private readThemeMode(): ThemeMode {
    const saved = window.localStorage.getItem('pure-erp.theme');
    return saved === 'light' || saved === 'dark' ? saved : 'system';
  }

  private readLocale(): string {
    const requested =
      new URLSearchParams(window.location.search).get('locale') ??
      window.localStorage.getItem('pure-erp.locale') ??
      'pt-BR';
    return (supportedInterfaceLocales as readonly string[]).includes(requested)
      ? requested
      : 'pt-BR';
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
