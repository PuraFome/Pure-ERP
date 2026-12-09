import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { IDENTITY_CLIENT } from '../app';
import { InventoryPage } from './inventory.page';
import { INVENTORY_CLIENT } from './inventory-client';
import { MovementKind } from '../gen/stock/v1/inventory_pb';

describe('route /inventory', () => {
  let client: { listStock: ReturnType<typeof vi.fn>; listMovements: ReturnType<typeof vi.fn>; recordMovement: ReturnType<typeof vi.fn>; reconcileStock: ReturnType<typeof vi.fn> };
  let identity: { getCurrentIdentity: ReturnType<typeof vi.fn> };
  const stockItem = {
    product: { id: 'p-1', sku: 'CAF-1', name: 'Café', lowStockThreshold: 2n, active: true },
    physicalBalance: 1n,
    lowStock: true,
  };

  beforeEach(async () => {
    client = {
      listStock: vi.fn().mockResolvedValue({ items: [stockItem], totalCount: 1n }),
      listMovements: vi.fn().mockResolvedValue({ movements: [], totalCount: 0n }),
      recordMovement: vi.fn().mockResolvedValue({ movement: {}, newBalance: 4n, replayed: false }),
      reconcileStock: vi.fn().mockResolvedValue({ discrepancies: [], checkedAt: undefined }),
    };
    identity = { getCurrentIdentity: vi.fn().mockResolvedValue({ roleCodes: ['stock'] }) };
    await TestBed.configureTestingModule({
      imports: [InventoryPage],
      providers: [
        provideRouter([]),
        { provide: INVENTORY_CLIENT, useValue: client },
        { provide: IDENTITY_CLIENT, useValue: identity },
      ],
    }).compileComponents();
  });

  async function render() {
    const fixture = TestBed.createComponent(InventoryPage);
    fixture.detectChanges();
    await fixture.whenStable();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    return fixture;
  }

  it('lists balance, low-stock status and movement history', async () => {
    const fixture = await render();
    const root = fixture.nativeElement as HTMLElement;
    expect(client.listStock).toHaveBeenCalled();
    expect(client.listMovements).toHaveBeenCalled();
    expect(root.textContent).toContain('CAF-1');
    expect(root.textContent).toContain('1');
    expect(root.textContent).toContain('Alerta de estoque baixo');
  });

  it('shows inactive products and their state in the stock list', async () => {
    client.listStock.mockResolvedValue({ items: [{ ...stockItem, product: { ...stockItem.product, active: false } }], totalCount: 1n });
    const fixture = await render();
    expect((fixture.nativeElement as HTMLElement).textContent).toContain('Inativa');
    expect((fixture.nativeElement as HTMLElement).textContent).toContain('1');
  });

  it('records a manual receipt with idempotency and refreshes the projection', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as {
      form: { productId: string; kind: MovementKind; quantity: string; countedQuantity: string; reason: string; sourceReference: string };
      saveMovement(): Promise<void>;
    };
    page.form = { productId: 'p-1', kind: MovementKind.MANUAL_RECEIPT, quantity: '3', countedQuantity: '', reason: 'Reposição', sourceReference: '' };
    await page.saveMovement();
    const request = client.recordMovement.mock.calls[0][0];
    expect(request).toMatchObject({ productId: 'p-1', quantity: 3n, reason: 'Reposição' });
    expect(request.idempotencyKey).toMatch(/^[0-9a-f-]{36}$/i);
    expect(client.listStock).toHaveBeenCalledTimes(2);
  });

  it('keeps sales users read-only', async () => {
    identity.getCurrentIdentity.mockResolvedValue({ roleCodes: ['sales'] });
    const fixture = await render();
    expect((fixture.nativeElement as HTMLElement).querySelector('[data-testid="record-movement"]')).toBeNull();
  });

  it('requires administrator confirmation for a negative physical count', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as {
      form: { productId: string; kind: MovementKind; quantity: string; countedQuantity: string; reason: string; sourceReference: string };
      saveMovement(): Promise<void>;
      errorMessage: () => string;
    };
    page.form = { productId: 'p-1', kind: MovementKind.ADJUSTMENT, quantity: '', countedQuantity: '0', reason: 'Contagem física', sourceReference: '' };
    await page.saveMovement();
    expect(client.recordMovement).not.toHaveBeenCalled();
    expect(page.errorMessage()).toContain('administrador');
  });

  it('reports a clean ledger without changing either source', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as { reconcile(): Promise<void>; reconciled: () => boolean; discrepancies: () => unknown[] };
    await page.reconcile();
    expect(client.reconcileStock).toHaveBeenCalled();
    expect(page.reconciled()).toBe(true);
    expect(page.discrepancies()).toEqual([]);
  });
});
