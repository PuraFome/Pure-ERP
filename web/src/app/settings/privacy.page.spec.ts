import { TestBed } from '@angular/core/testing';
import type { Client } from '@connectrpc/connect';
import { provideRouter } from '@angular/router';
import { GetPrivacySettingsRequestSchema, PrivacyService } from '../gen/stock/v1/privacy_pb';
import { IDENTITY_CLIENT } from '../app';
import { GetCurrentIdentityRequestSchema, IdentityService } from '../gen/stock/v1/health_pb';
import { PRIVACY_CLIENT } from './privacy-client';
import { PrivacyPage } from './privacy.page';

describe('PrivacyPage', () => {
  let privacyClient: { getPrivacySettings: ReturnType<typeof vi.fn>; updatePrivacySettings: ReturnType<typeof vi.fn> };
  let identityClient: { getCurrentIdentity: ReturnType<typeof vi.fn> };

  async function createPage(roleCodes = ['admin'], settings?: Record<string, unknown>) {
    identityClient.getCurrentIdentity.mockResolvedValue({ roleCodes });
    privacyClient.getPrivacySettings.mockResolvedValue({ settings });
    await TestBed.configureTestingModule({
      imports: [PrivacyPage],
      providers: [
        provideRouter([]),
        { provide: PRIVACY_CLIENT, useValue: privacyClient as unknown as Client<typeof PrivacyService> },
        { provide: IDENTITY_CLIENT, useValue: identityClient as unknown as Client<typeof IdentityService> },
      ],
    }).compileComponents();
    const fixture = TestBed.createComponent(PrivacyPage);
    fixture.detectChanges();
    await fixture.whenStable();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    return fixture;
  }

  beforeEach(() => {
    privacyClient = { getPrivacySettings: vi.fn(), updatePrivacySettings: vi.fn().mockResolvedValue({}) };
    identityClient = { getCurrentIdentity: vi.fn() };
  });

  it('uses the 90-day retention default and keeps a missing privacy notice unsaved', async () => {
    const fixture = await createPage('admin'.split(','), { requestRetentionDays: 90 });
    const input = fixture.nativeElement.querySelector('input[name="requestRetentionDays"]') as HTMLInputElement;
    expect(input.value).toBe('90');
    expect((fixture.nativeElement.querySelector('button[type="submit"]') as HTMLButtonElement).disabled).toBe(true);
    expect(privacyClient.getPrivacySettings).toHaveBeenCalledWith(expect.objectContaining({ $typeName: GetPrivacySettingsRequestSchema.typeName }));
  });

  it('rejects a partial configuration', async () => {
    const fixture = await createPage();
    const controller = fixture.nativeElement.querySelector('input[name="controllerName"]') as HTMLInputElement;
    controller.value = 'Loja Demo';
    controller.dispatchEvent(new Event('input', { bubbles: true }));
    fixture.detectChanges();
    expect((fixture.nativeElement.querySelector('button[type="submit"]') as HTMLButtonElement).disabled).toBe(true);
  });

  it('does not load or render settings for non-administrators', async () => {
    const fixture = await createPage(['stock']);
    expect(fixture.nativeElement.textContent).toContain('Somente administradores');
    expect(privacyClient.getPrivacySettings).not.toHaveBeenCalled();
  });

  it('sends the configured privacy and retention values', async () => {
    const fixture = await createPage();
    const root = fixture.nativeElement as HTMLElement;
    const fill = (name: string, value: string) => {
      const input = root.querySelector(`[name="${name}"]`) as HTMLInputElement;
      input.value = value;
      input.dispatchEvent(new Event('input', { bubbles: true }));
    };
    fill('controllerName', 'Loja Demo LTDA');
    fill('privacyContact', 'privacidade@example.test');
    fill('noticeUrl', 'https://example.test/privacidade');
    fill('noticeVersion', '2026-12');
    fill('effectiveAt', '2026-12-01T10:00');
    fill('requestRetentionDays', '30');
    fixture.detectChanges();
    root.querySelector('form')?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    await fixture.whenStable();
    fixture.detectChanges();
    expect(privacyClient.updatePrivacySettings).toHaveBeenCalledWith(expect.objectContaining({
      settings: expect.objectContaining({
        controllerName: 'Loja Demo LTDA', privacyContact: 'privacidade@example.test',
        noticeUrl: 'https://example.test/privacidade', noticeVersion: '2026-12', requestRetentionDays: 30,
      }),
    }));
    expect(root.querySelector('[role="status"]')?.textContent).toContain('Configurações salvas.');
  });

  it('explicitly disables requests by saving a completely empty settings object', async () => {
    const fixture = await createPage(['admin'], {
      controllerName: 'Loja Demo', privacyContact: 'privacy@example.test', noticeUrl: 'https://example.test/privacy',
      noticeVersion: 'v1', effectiveAt: { seconds: 1796126400n, nanos: 0 }, requestRetentionDays: 30,
    });
    await (fixture.componentInstance as unknown as { disableRequests(): Promise<void> }).disableRequests();
    await fixture.whenStable();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    expect(privacyClient.updatePrivacySettings).toHaveBeenCalledTimes(1);
    const savedSettings = privacyClient.updatePrivacySettings.mock.calls[0][0].settings;
    expect(savedSettings).toMatchObject({ controllerName: '', privacyContact: '', noticeUrl: '', noticeVersion: '' });
    expect(savedSettings).not.toHaveProperty('requestRetentionDays');
    expect(savedSettings).not.toHaveProperty('effectiveAt');
    expect(fixture.nativeElement.textContent).toContain('Configurações salvas.');
  });
});
