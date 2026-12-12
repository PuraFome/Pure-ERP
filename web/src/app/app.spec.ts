import { TestBed } from '@angular/core/testing';
import { AuthenticationStep, IdentityService, type GetCurrentIdentityResponse, type GetCurrentTermsDocumentResponse } from './gen/stock/v1/health_pb';
import type { Client } from '@connectrpc/connect';
import { provideRouter } from '@angular/router';
import { routes } from './app.routes';
import { App, HEALTH_CLIENT, IDENTITY_CLIENT } from './app';
import { getUnsavedChangesMessage } from './unsaved-changes-translations';

describe('App route / authentication screens', () => {
  let identityClient: {
    login: ReturnType<typeof vi.fn>;
    selectTenant: ReturnType<typeof vi.fn>;
    completeTOTP: ReturnType<typeof vi.fn>;
    logout: ReturnType<typeof vi.fn>;
    getCurrentIdentity: ReturnType<typeof vi.fn>;
    getCurrentTermsDocument: ReturnType<typeof vi.fn>;
    acceptTermsDocument: ReturnType<typeof vi.fn>;
  };
  let healthClient: { check: ReturnType<typeof vi.fn> };
  const identity: GetCurrentIdentityResponse = {
    $typeName: 'stock.v1.GetCurrentIdentityResponse',
    userId: '11111111-1111-4111-8111-111111111111',
    tenantId: '22222222-2222-4222-8222-222222222222',
    roleCodes: ['admin'],
    currencyCode: 'BRL',
    defaultLocale: 'pt-BR',
    countryCode: 'BR',
    activeTermsVersion: '',
    acceptedTermsVersion: '',
  };

  beforeEach(async () => {
    identityClient = {
      login: vi.fn().mockResolvedValue({ tenantChoices: [{ tenantId: identity.tenantId, slug: 'loja-demo' }] }),
      selectTenant: vi.fn().mockResolvedValue({ nextStep: AuthenticationStep.TOTP_SETUP_REQUIRED, totpSecret: 'ABCD1234' }),
      completeTOTP: vi.fn().mockResolvedValue({}),
      logout: vi.fn().mockResolvedValue({}),
      getCurrentIdentity: vi.fn().mockRejectedValue(new Error('unauthenticated')),
      getCurrentTermsDocument: vi.fn(),
      acceptTermsDocument: vi.fn(),
    };
    healthClient = { check: vi.fn().mockResolvedValue({ status: 'healthy' }) };

    await TestBed.configureTestingModule({
      imports: [App],
      providers: [
        provideRouter(routes),
        { provide: IDENTITY_CLIENT, useValue: identityClient as unknown as Client<typeof IdentityService> },
        { provide: HEALTH_CLIENT, useValue: healthClient },
      ],
    }).compileComponents();
  });

  async function createPage() {
    const fixture = TestBed.createComponent(App);
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    return fixture;
  }

  it('shows the login screen when the user has no session', async () => {
    const fixture = await createPage();
    const root = fixture.nativeElement as HTMLElement;
    expect(root.querySelector('h2')?.textContent).toContain('Entrar');
    expect(root.querySelector('input[name="email"]')).toBeTruthy();
    expect(root.querySelector('input[name="password"]')).toBeTruthy();
  });

  it('shows the store selector after successful password verification', async () => {
    const fixture = await createPage();
    const root = fixture.nativeElement as HTMLElement;
    (root.querySelector('input[name="email"]') as HTMLInputElement).value = 'admin@example.com';
    root.querySelector('input[name="email"]')?.dispatchEvent(new Event('input', { bubbles: true }));
    (root.querySelector('input[name="password"]') as HTMLInputElement).value = 'a-secure-password';
    root.querySelector('input[name="password"]')?.dispatchEvent(new Event('input', { bubbles: true }));
    root.querySelector('form')?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    await fixture.whenStable();
    fixture.detectChanges();
    expect(root.querySelector('h1')?.textContent).toContain('Escolha uma loja');
    expect(root.querySelector('.choice-list')?.textContent).toContain('loja-demo');
  });

  it('shows TOTP enrollment after selecting a store for a first-time administrator', async () => {
    const fixture = await createPage();
    const root = fixture.nativeElement as HTMLElement;
    await (fixture.componentInstance as unknown as { login(): Promise<void> }).login();
    fixture.detectChanges();
    await (fixture.componentInstance as unknown as { selectTenant(id: string): Promise<void> }).selectTenant(identity.tenantId);
    fixture.detectChanges();
    expect(root.querySelector('h1')?.textContent).toContain('Verificação em duas etapas');
    expect(root.querySelector('.totp-secret')?.textContent).toContain('ABCD1234');
  });

  it('shows the TOTP challenge when an administrator already enrolled', async () => {
    identityClient.selectTenant.mockResolvedValue({ nextStep: AuthenticationStep.TOTP_REQUIRED, totpSecret: '' });
    const fixture = await createPage();
    await (fixture.componentInstance as unknown as { login(): Promise<void> }).login();
    await (fixture.componentInstance as unknown as { selectTenant(id: string): Promise<void> }).selectTenant(identity.tenantId);
    fixture.detectChanges();
    expect((fixture.nativeElement as HTMLElement).querySelector('input[name="totp"]')).toBeTruthy();
  });

  it('shows a generic sign-in error when password authentication fails', async () => {
    identityClient.login.mockRejectedValue(new Error('sensitive backend detail'));
    const fixture = await createPage();
    const app = fixture.componentInstance as unknown as { emailValue: string; passwordValue: string; login(): Promise<void> };
    app.emailValue = 'admin@example.com';
    app.passwordValue = 'incorrect-password';
    await app.login();
    fixture.detectChanges();
    const root = fixture.nativeElement as HTMLElement;
    expect(root.querySelector('.form-error')?.textContent).toContain('Não foi possível entrar');
    expect(root.querySelector('.form-error')?.textContent).not.toContain('sensitive backend detail');
  });

  it('opens the dashboard after a valid TOTP response', async () => {
    identityClient.getCurrentIdentity.mockRejectedValueOnce(new Error('unauthenticated')).mockResolvedValueOnce(identity);
    const fixture = await createPage();
    await (fixture.componentInstance as unknown as { login(): Promise<void> }).login();
    await (fixture.componentInstance as unknown as { selectTenant(id: string): Promise<void> }).selectTenant(identity.tenantId);
    await (fixture.componentInstance as unknown as { completeTOTP(): Promise<void> }).completeTOTP();
    fixture.detectChanges();
    expect((fixture.nativeElement as HTMLElement).querySelector('h1')?.textContent).toContain('Bem-vindo ao Pure ERP');
  });

  it('restores an authenticated session and returns to login on logout', async () => {
    identityClient.getCurrentIdentity.mockReset().mockResolvedValue(identity);
    const fixture = await createPage();
    expect((fixture.nativeElement as HTMLElement).querySelector('h1')?.textContent).toContain('Bem-vindo ao Pure ERP');
    await (fixture.componentInstance as unknown as { logout(): Promise<void> }).logout();
    fixture.detectChanges();
    expect((fixture.nativeElement as HTMLElement).querySelector('h2')?.textContent).toContain('Entrar');
  });

  it('requires an active terms document to be accepted before showing the workspace', async () => {
    window.localStorage.setItem('pure-erp.locale', 'en-GB');
    const requiredIdentity = { ...identity, activeTermsVersion: 'v1', acceptedTermsVersion: '' };
    identityClient.getCurrentIdentity.mockReset()
      .mockResolvedValueOnce(requiredIdentity)
      .mockResolvedValueOnce({ ...requiredIdentity, acceptedTermsVersion: 'v1' });
    identityClient.getCurrentTermsDocument.mockResolvedValue({
      $typeName: 'stock.v1.GetCurrentTermsDocumentResponse', version: 'v1', locale: 'pt-BR',
      content: 'Termos aprovados de teste.', sha256: 'abc123', accepted: false,
    } satisfies GetCurrentTermsDocumentResponse);
    identityClient.acceptTermsDocument.mockResolvedValue({ accepted: true });
    const fixture = await createPage();
    const root = fixture.nativeElement as HTMLElement;
    await vi.waitFor(() => expect(root.querySelector('.terms-document')).not.toBeNull());
    expect(identityClient.getCurrentTermsDocument).toHaveBeenCalledWith(expect.objectContaining({ locale: 'pt-BR' }));
    expect(root.querySelector('.terms-document')?.textContent).toContain('Termos aprovados de teste.');
    expect(root.querySelector('#dashboard-title')).toBeNull();

    (root.querySelector('.terms-confirmation input') as HTMLInputElement).click();
    fixture.detectChanges();
    await (fixture.componentInstance as unknown as { acceptTerms(): Promise<void> }).acceptTerms();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(identityClient.acceptTermsDocument).toHaveBeenCalled();
    expect(root.querySelector('#dashboard-title')?.textContent).toContain('Bem-vindo ao Pure ERP');
    window.localStorage.removeItem('pure-erp.locale');
  });

  it('applies and persists the chosen light/dark theme', async () => {
    window.localStorage.removeItem('pure-erp.theme');
    const fixture = await createPage();
    (fixture.componentInstance as unknown as { setThemeMode(mode: 'system' | 'light' | 'dark'): void }).setThemeMode('dark');
    expect(document.documentElement.classList.contains('theme-dark')).toBe(true);
    expect(window.localStorage.getItem('pure-erp.theme')).toBe('dark');
  });

  it('keeps the current locale and form values when an unsaved change is not confirmed', async () => {
    window.localStorage.removeItem('pure-erp.locale');
    const fixture = await createPage();
    const root = fixture.nativeElement as HTMLElement;
    const email = root.querySelector('input[name="email"]') as HTMLInputElement;
    email.value = 'draft@example.com';
    email.dispatchEvent(new Event('input', { bubbles: true }));
    root.querySelector('form')?.classList.add('ng-dirty');
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(false);

    (fixture.componentInstance as unknown as { setLocale(locale: string): void }).setLocale('fr-FR');

    expect(confirm).toHaveBeenCalledWith(getUnsavedChangesMessage('pt-BR'));
    expect(window.localStorage.getItem('pure-erp.locale')).toBeNull();
    expect(email.value).toBe('draft@example.com');
    confirm.mockRestore();
  });
});
