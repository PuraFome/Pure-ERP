import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { IDENTITY_CLIENT } from '../app';
import { FISCAL_PROFILE_CLIENT } from './fiscal-profile-client';
import { FiscalProfilePage } from './fiscal-profile.page';
import { fiscalProfileLocales, getFiscalProfileMessage, hasFiscalProfileLocale } from './fiscal-profile-translations';

describe('route /settings/fiscal-profile', () => {
  const profile = {
    companyName: 'Loja Exemplo', taxId: '', stateRegistration: '', taxRegime: '', addressStreet: '', addressNumber: '',
    addressComplement: '', addressDistrict: '', addressCity: '', municipalityCode: '', postalCode: '', state: '',
    nfceSeries: '', nfceEnvironment: undefined as number | undefined,
  };
  let client: { getFiscalProfile: ReturnType<typeof vi.fn>; updateFiscalProfile: ReturnType<typeof vi.fn> };
  let identity: { getCurrentIdentity: ReturnType<typeof vi.fn> };

  beforeEach(async () => {
    client = {
      getFiscalProfile: vi.fn().mockResolvedValue({ profile }),
      updateFiscalProfile: vi.fn().mockImplementation(async request => ({ profile: request.profile })),
    };
    identity = { getCurrentIdentity: vi.fn().mockResolvedValue({ roleCodes: ['admin'] }) };
    await TestBed.configureTestingModule({
      imports: [FiscalProfilePage],
      providers: [
        provideRouter([]),
        { provide: FISCAL_PROFILE_CLIENT, useValue: client },
        { provide: IDENTITY_CLIENT, useValue: identity },
      ],
    }).compileComponents();
  });

  async function render() {
    const fixture = TestBed.createComponent(FiscalProfilePage);
    fixture.detectChanges();
    await fixture.whenStable();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    return fixture;
  }

  it('loads the tenant profile for administrators and shows that it does not enable issuance', async () => {
    const fixture = await render();
    expect(client.getFiscalProfile).toHaveBeenCalled();
    const root = fixture.nativeElement as HTMLElement;
    expect(root.querySelector<HTMLInputElement>('input[name="companyName"]')?.value).toBe('Loja Exemplo');
    expect(root.textContent).toContain('Salvar este perfil não habilita a emissão.');
  });

  it('saves the chosen fiscal environment without a default', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as { profile: { taxId: string; nfceEnvironment: number | '' }; save(): Promise<void> };
    page.profile.taxId = '12abc34501de35';
    page.profile.nfceEnvironment = 2;
    await page.save();
    expect(client.updateFiscalProfile).toHaveBeenCalledWith(expect.objectContaining({ profile: expect.objectContaining({ taxId: '12ABC34501DE35', nfceEnvironment: 2 }) }));
  });

  it('shows the localized CNPJ error accessibly and blocks submitting it', async () => {
    const fixture = await render();
    const root = fixture.nativeElement as HTMLElement;
    const input = root.querySelector<HTMLInputElement>('input[name="taxId"]')!;
    input.value = '12ABC34501DE34';
    input.dispatchEvent(new Event('input', { bubbles: true }));
    input.dispatchEvent(new Event('blur'));
    fixture.detectChanges();

    expect(input.getAttribute('aria-invalid')).toBe('true');
    expect(input.getAttribute('aria-describedby')).toBe('tax-id-error');
    expect(root.querySelector('#tax-id-error')?.textContent).toContain(getFiscalProfileMessage('pt-BR', 'invalidTaxId'));

    const page = fixture.componentInstance as unknown as { save(): Promise<void> };
    await page.save();
    expect(client.updateFiscalProfile).not.toHaveBeenCalled();
  });

  it('does not request or expose the profile to non-admin roles', async () => {
    identity.getCurrentIdentity.mockResolvedValue({ roleCodes: ['stock'] });
    const fixture = await render();
    expect(client.getFiscalProfile).not.toHaveBeenCalled();
    expect((fixture.nativeElement as HTMLElement).textContent).toContain('Somente administradores podem acessar o perfil fiscal.');
  });

  it('provides complete localized labels for all supported locales', () => {
    expect(fiscalProfileLocales()).toHaveLength(25);
    for (const locale of fiscalProfileLocales()) {
      expect(hasFiscalProfileLocale(locale)).toBe(true);
      expect(getFiscalProfileMessage(locale, 'title').length).toBeGreaterThan(0);
    }
  });
});
