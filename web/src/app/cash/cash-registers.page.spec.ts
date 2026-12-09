import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { IDENTITY_CLIENT } from '../app';
import { CASH_REGISTER_CLIENT } from './cash-register-client';
import { CashRegistersPage } from './cash-registers.page';
import { cashRegisterLocales, getCashRegisterMessage, hasCashRegisterLocale } from './cash-register-translations';

describe('route /settings/cash-registers', () => {
  const register = { id: 'register-1', code: 'CX-01', name: 'Caixa principal', active: true };
  type RegisterFixture = typeof register;
  let client: { listCashRegisters: ReturnType<typeof vi.fn>; createCashRegister: ReturnType<typeof vi.fn>; updateCashRegister: ReturnType<typeof vi.fn> };
  let identity: { getCurrentIdentity: ReturnType<typeof vi.fn> };

  beforeEach(async () => {
    client = {
      listCashRegisters: vi.fn().mockResolvedValue({ registers: [register] }),
      createCashRegister: vi.fn().mockResolvedValue({ register: { ...register, id: 'register-2' } }),
      updateCashRegister: vi.fn().mockResolvedValue({ register: { ...register, active: false } }),
    };
    identity = { getCurrentIdentity: vi.fn().mockResolvedValue({ roleCodes: ['admin'] }) };
    await TestBed.configureTestingModule({
      imports: [CashRegistersPage],
      providers: [
        provideRouter([]),
        { provide: CASH_REGISTER_CLIENT, useValue: client },
        { provide: IDENTITY_CLIENT, useValue: identity },
      ],
    }).compileComponents();
  });

  async function render() {
    const fixture = TestBed.createComponent(CashRegistersPage);
    fixture.detectChanges();
    await fixture.whenStable();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    return fixture;
  }

  it('lists registers and exposes configuration to administrators', async () => {
    const fixture = await render();
    const root = fixture.nativeElement as HTMLElement;
    expect(client.listCashRegisters).toHaveBeenCalledWith(expect.objectContaining({ includeInactive: true }));
    expect(root.textContent).toContain('Caixa principal');
    expect(root.querySelector('[data-testid="new-cash-register"]')).toBeTruthy();
  });

  it('creates a terminal and refreshes the list', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as { form: { code: string; name: string }; save(): Promise<void> };
    page.form = { code: ' cx-02 ', name: ' Caixa lateral ' };
    await page.save();
    expect(client.createCashRegister).toHaveBeenCalledWith(expect.objectContaining({ code: 'cx-02', name: 'Caixa lateral' }));
    expect(client.listCashRegisters).toHaveBeenCalledTimes(2);
  });

  it('allows administrators to rename and deactivate a register', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as { rename(register: RegisterFixture): void; form: { name: string }; save(): Promise<void>; toggle(register: RegisterFixture): Promise<void> };
    page.rename(register);
    page.form.name = 'Caixa frontal';
    await page.save();
    await page.toggle(register);
    expect(client.updateCashRegister).toHaveBeenNthCalledWith(1, expect.objectContaining({ id: register.id, name: 'Caixa frontal', active: true }));
    expect(client.updateCashRegister).toHaveBeenNthCalledWith(2, expect.objectContaining({ id: register.id, active: false }));
  });

  it('lets sales operators see active registers without mutation controls', async () => {
    identity.getCurrentIdentity.mockResolvedValue({ roleCodes: ['sales'] });
    const fixture = await render();
    const root = fixture.nativeElement as HTMLElement;
    expect(client.listCashRegisters).toHaveBeenCalledWith(expect.objectContaining({ includeInactive: false }));
    expect(root.textContent).toContain('Caixa principal');
    expect(root.querySelector('[data-testid="new-cash-register"]')).toBeNull();
  });

  it('does not expose register configuration to stock users', async () => {
    identity.getCurrentIdentity.mockResolvedValue({ roleCodes: ['stock'] });
    const fixture = await render();
    expect((fixture.nativeElement as HTMLElement).querySelector('[data-testid="new-cash-register"]')).toBeNull();
    expect(client.listCashRegisters).not.toHaveBeenCalled();
  });

  it('shows a safe error when the register list cannot load', async () => {
    client.listCashRegisters.mockRejectedValue(new Error('database detail'));
    const fixture = await render();
    const root = fixture.nativeElement as HTMLElement;
    expect(root.querySelector('[role="alert"]')?.textContent).toContain('Não foi possível carregar');
    expect(root.textContent).not.toContain('database detail');
  });

  it('has complete terminal labels for all supported locales', () => {
    for (const locale of cashRegisterLocales()) {
      expect(hasCashRegisterLocale(locale), locale).toBe(true);
      expect(getCashRegisterMessage(locale, 'title'), locale).toBeTruthy();
      expect(getCashRegisterMessage(locale, 'intro'), locale).toBeTruthy();
      expect(getCashRegisterMessage(locale, 'code'), locale).toBeTruthy();
      expect(getCashRegisterMessage(locale, 'name'), locale).toBeTruthy();
      expect(getCashRegisterMessage(locale, 'create'), locale).toBeTruthy();
      expect(getCashRegisterMessage(locale, 'empty'), locale).toBeTruthy();
      expect(getCashRegisterMessage(locale, 'loading'), locale).toBeTruthy();
      expect(getCashRegisterMessage(locale, 'noAccess'), locale).toBeTruthy();
      expect(getCashRegisterMessage(locale, 'inactive'), locale).toBeTruthy();
      expect(getCashRegisterMessage(locale, 'loadError'), locale).toBeTruthy();
      expect(getCashRegisterMessage(locale, 'saveError'), locale).toBeTruthy();
    }
    expect(cashRegisterLocales()).toHaveLength(25);
  });
});
