import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { IDENTITY_CLIENT } from '../app';
import { CASH_REGISTER_CLIENT } from './cash-register-client';
import { CASH_SESSION_CLIENT } from './cash-session-client';
import { CashSessionPage } from './cash-session.page';
import { CashMovementKind } from '../gen/stock/v1/cash_session_pb';
import { supportedInterfaceLocales } from '../locale-translations';
import { hasCashApprovalLocale } from './cash-approval-translations';

describe('route /cash', () => {
  it('provides the approval labels for every supported locale', () => {
    for (const locale of supportedInterfaceLocales) expect(hasCashApprovalLocale(locale)).toBe(true);
  });
  const register = { id: 'register-1', code: 'CX-01', name: 'Caixa principal', active: true };
  const activeSession = {
    id: 'session-1', registerId: register.id, registerCode: register.code, registerName: register.name,
    openingFloat: 10000n, expectedCash: 12500n, openedBy: 'operator-1',
  };
  let sessionClient: {
    getActiveCashSession: ReturnType<typeof vi.fn>;
    openCashSession: ReturnType<typeof vi.fn>;
    recordCashMovement: ReturnType<typeof vi.fn>;
    requestCashMovement: ReturnType<typeof vi.fn>;
    listCashMovementRequests: ReturnType<typeof vi.fn>;
    decideCashMovementRequest: ReturnType<typeof vi.fn>;
    closeCashSession: ReturnType<typeof vi.fn>;
  };
  let registerClient: { listCashRegisters: ReturnType<typeof vi.fn> };
  let identity: { getCurrentIdentity: ReturnType<typeof vi.fn> };

  beforeEach(async () => {
    sessionClient = {
      getActiveCashSession: vi.fn().mockResolvedValue({ session: activeSession }),
      openCashSession: vi.fn().mockResolvedValue({ session: activeSession, replayed: false }),
      recordCashMovement: vi.fn().mockResolvedValue({ movement: {}, expectedCash: 12500n, replayed: false }),
      requestCashMovement: vi.fn().mockResolvedValue({ request: { status: 'pending' }, replayed: false }),
      listCashMovementRequests: vi.fn().mockResolvedValue({ requests: [] }),
      decideCashMovementRequest: vi.fn().mockResolvedValue({ request: { status: 'approved' }, replayed: false }),
      closeCashSession: vi.fn().mockResolvedValue({ session: { ...activeSession, closedAt: { seconds: 1n, nanos: 0 }, countedCash: 12400n, cashDifference: -100n } }),
    };
    registerClient = { listCashRegisters: vi.fn().mockResolvedValue({ registers: [register] }) };
    identity = { getCurrentIdentity: vi.fn().mockResolvedValue({ roleCodes: ['admin'], currencyCode: 'BRL', defaultLocale: 'pt-BR' }) };
    await TestBed.configureTestingModule({
      imports: [CashSessionPage],
      providers: [
        provideRouter([]),
        { provide: CASH_REGISTER_CLIENT, useValue: registerClient },
        { provide: CASH_SESSION_CLIENT, useValue: sessionClient },
        { provide: IDENTITY_CLIENT, useValue: identity },
      ],
    }).compileComponents();
  });

  async function render() {
    const fixture = TestBed.createComponent(CashSessionPage);
    fixture.detectChanges();
    await fixture.whenStable();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    return fixture;
  }

  it('opens a session with a currency-safe amount and idempotency key', async () => {
    sessionClient.getActiveCashSession.mockResolvedValue({ session: undefined });
    const fixture = await render();
    const page = fixture.componentInstance as unknown as { openingFloat: string; openSession(): Promise<void> };
    page.openingFloat = '100,00';
    await page.openSession();
    expect(sessionClient.openCashSession).toHaveBeenCalledWith(expect.objectContaining({ registerId: register.id, openingFloat: 10000n }));
    expect(sessionClient.openCashSession.mock.calls[0][0].idempotencyKey).toMatch(/^[0-9a-f-]{36}$/i);
  });

  it('records an administrator cash supply and closes with an explicit difference', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as { amount: string; reason: string; record(kind: CashMovementKind): Promise<void>; countedCash: string; closeSession(): Promise<void>; message(key: string): string };
    page.amount = '5,00';
    page.reason = 'Reposição de troco';
    await page.record(CashMovementKind.SUPPLY);
    expect(sessionClient.recordCashMovement).toHaveBeenCalledWith(expect.objectContaining({ sessionId: activeSession.id, kind: CashMovementKind.SUPPLY, amount: 500n }));
    expect(sessionClient.recordCashMovement.mock.calls[0][0].idempotencyKey).toMatch(/^[0-9a-f-]{36}$/i);

    page.countedCash = '124,00';
    await page.closeSession();
    expect(sessionClient.closeCashSession).toHaveBeenCalledWith(expect.objectContaining({ sessionId: activeSession.id, countedCash: 12400n }));
  });

  it('allows sellers to open and close sessions but not adjust cash', async () => {
    identity.getCurrentIdentity.mockResolvedValue({ roleCodes: ['sales'], currencyCode: 'BRL', defaultLocale: 'pt-BR' });
    const fixture = await render();
    const root = fixture.nativeElement as HTMLElement;
    expect(root.querySelector('[data-testid="cash-movement"]')).toBeNull();
    expect(root.querySelector('[data-testid="cash-request"]')).toBeTruthy();
    expect(root.querySelector('[data-testid="close-session"]')).toBeTruthy();
  });

  it('sends a seller request and lets an admin decide a pending request', async () => {
    identity.getCurrentIdentity.mockResolvedValue({ roleCodes: ['sales'], currencyCode: 'BRL', defaultLocale: 'pt-BR' });
    const sellerFixture = await render();
    const seller = sellerFixture.componentInstance as unknown as { amount: string; reason: string; requestMovement(kind: CashMovementKind): Promise<void> };
    seller.amount = '5,00'; seller.reason = 'Troco adicional';
    await seller.requestMovement(CashMovementKind.SUPPLY);
    expect(sessionClient.requestCashMovement).toHaveBeenCalledWith(expect.objectContaining({ amount: 500n, kind: CashMovementKind.SUPPLY }));
    sellerFixture.destroy();

    identity.getCurrentIdentity.mockResolvedValue({ roleCodes: ['admin'], currencyCode: 'BRL', defaultLocale: 'pt-BR' });
    const request = { id: 'request-1', status: 'pending', amount: 500n, kind: CashMovementKind.SUPPLY, reason: 'Troco adicional' };
    sessionClient.listCashMovementRequests.mockResolvedValue({ requests: [request] });
    const adminFixture = await render();
    const admin = adminFixture.componentInstance as unknown as { decide(request: unknown, approve: boolean): Promise<void> };
    await admin.decide(request, true);
    expect(sessionClient.decideCashMovementRequest).toHaveBeenCalledWith(expect.objectContaining({ requestId: request.id, approve: true }));
  });

  it('blocks closing when fiscal documents remain unresolved', async () => {
    const fixture = await render();
    sessionClient.closeCashSession.mockRejectedValue(new Error('failed precondition'));
    const page = fixture.componentInstance as unknown as { countedCash: string; closeSession(): Promise<void>; errorMessage: () => string };
    page.countedCash = '125,00';
    await page.closeSession();
    expect(sessionClient.closeCashSession).toHaveBeenCalled();
    expect(page.errorMessage()).toBeTruthy();
  });

  it('does not offer to open a session on inactive terminals', async () => {
    registerClient.listCashRegisters.mockResolvedValue({ registers: [{ ...register, active: false }] });
    const fixture = await render();
    expect(fixture.nativeElement.querySelector('.opening-form')).toBeNull();
    expect(sessionClient.getActiveCashSession).not.toHaveBeenCalled();
  });
});
