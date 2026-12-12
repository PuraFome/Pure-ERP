import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { Code, ConnectError } from '@connectrpc/connect';
import { IDENTITY_CLIENT } from '../app';
import { CATALOG_CLIENT } from '../catalog/catalog-client';
import { INVENTORY_CLIENT } from '../inventory/inventory-client';
import { CASH_REGISTER_CLIENT } from '../cash/cash-register-client';
import { CASH_SESSION_CLIENT } from '../cash/cash-session-client';
import { SALES_CLIENT } from './sales-client';
import { SalesPage } from './sales.page';

describe('route /sales', () => {
  const product = {
    id: 'product-1', sku: 'CAF-001', name: 'Café', description: '', contentLocale: 'pt-BR',
    categoryId: '', salePrice: { currencyCode: 'BRL', units: 18n, nanos: 900000000 },
    unit: 'un', lowStockThreshold: 0n, imageUrl: '', active: true,
  };
  let identityClient: { getCurrentIdentity: ReturnType<typeof vi.fn> };
  let catalogClient: { listProducts: ReturnType<typeof vi.fn>; getProduct: ReturnType<typeof vi.fn> };
  let inventoryClient: { listStock: ReturnType<typeof vi.fn> };
  let registerClient: { listCashRegisters: ReturnType<typeof vi.fn> };
  let sessionClient: { getActiveCashSession: ReturnType<typeof vi.fn> };
  let salesClient: {
    completeSale: ReturnType<typeof vi.fn>;
    listSales: ReturnType<typeof vi.fn>;
    completeSaleReturn: ReturnType<typeof vi.fn>;
    approveSaleReturnRefund: ReturnType<typeof vi.fn>;
  };

  beforeEach(async () => {
    identityClient = { getCurrentIdentity: vi.fn().mockResolvedValue({ roleCodes: ['sales'], currencyCode: 'BRL', defaultLocale: 'pt-BR', countryCode: 'BR' }) };
    catalogClient = {
      listProducts: vi.fn().mockResolvedValue({ products: [product], totalCount: 1n }),
      getProduct: vi.fn().mockResolvedValue({ product }),
    };
    inventoryClient = { listStock: vi.fn().mockResolvedValue({ items: [{ product, physicalBalance: 3n }], totalCount: 1n }) };
    registerClient = { listCashRegisters: vi.fn().mockResolvedValue({ registers: [{ id: 'register-1', code: 'CX-01', name: 'Caixa principal', active: true }] }) };
    sessionClient = { getActiveCashSession: vi.fn().mockResolvedValue({ session: { id: 'session-1' } }) };
    salesClient = {
      listSales: vi.fn().mockResolvedValue({ sales: [], totalCount: 0n }),
      completeSale: vi.fn().mockResolvedValue({ sale: {
        id: 'sale-1', status: 'completed', fiscalStatus: 'not_required', totalMinor: 1890n,
        items: [{ productName: 'Café', quantity: 1n, lineTotalMinor: 1890n }],
        payments: [{ method: 'cash', amountMinor: 1890n }],
      } }),
      completeSaleReturn: vi.fn().mockResolvedValue({ saleReturn: { id: 'return-1', status: 'refund_pending' }, replayed: false }),
      approveSaleReturnRefund: vi.fn().mockResolvedValue({ saleReturn: { id: 'return-1', status: 'refunded' } }),
    };
    await TestBed.configureTestingModule({
      imports: [SalesPage],
      providers: [
        provideRouter([]),
        { provide: IDENTITY_CLIENT, useValue: identityClient },
        { provide: CATALOG_CLIENT, useValue: catalogClient },
        { provide: INVENTORY_CLIENT, useValue: inventoryClient },
        { provide: CASH_REGISTER_CLIENT, useValue: registerClient },
        { provide: CASH_SESSION_CLIENT, useValue: sessionClient },
        { provide: SALES_CLIENT, useValue: salesClient },
      ],
    }).compileComponents();
  });

  async function render() {
    const fixture = TestBed.createComponent(SalesPage);
    fixture.detectChanges();
    await fixture.whenStable();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    return fixture;
  }

  it('blocks invalid quantities and submits exact split-payment amounts', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as {
      addProduct(value: typeof product): void;
      setQuantity(id: string, raw: string): void;
      addPayment(): void;
      completeSale(): Promise<void>;
      totalMinor(): bigint;
      invalidQuantityIds(): Set<string>;
      paymentAmount: string;
      paymentMethod: string;
    };
    page.addProduct(product);
    page.paymentAmount = '18,90';
    page.addPayment();
    page.setQuantity(product.id, '4');
    expect(page.invalidQuantityIds().has(product.id)).toBe(true);
    await page.completeSale();
    expect(salesClient.completeSale).not.toHaveBeenCalled();

    page.setQuantity(product.id, '2');
    page.paymentAmount = '18,90';
    page.paymentMethod = 'card';
    page.addPayment();
    expect(page.totalMinor()).toBe(3780n);
    await page.completeSale();
    const request = salesClient.completeSale.mock.calls[0][0];
    expect(request.items[0].quantity).toBe(2n);
    expect(request.payments.map((payment: { amountMinor: bigint }) => payment.amountMinor)).toEqual([1890n, 1890n]);
    fixture.detectChanges();
    expect((fixture.nativeElement as HTMLElement).textContent).toContain('Comprovante não fiscal');
  });

  it('shows a localized fiscal integration notice for tenants outside Brazil', async () => {
    identityClient.getCurrentIdentity.mockResolvedValue({ roleCodes: ['sales'], currencyCode: 'EUR', defaultLocale: 'pt-PT', countryCode: 'PT' });
    const fixture = await render();
    expect((fixture.nativeElement as HTMLElement).querySelector('.fiscal-market-notice')?.textContent).toContain('A emissão fiscal integrada ainda está em desenvolvimento neste país.');
  });

  it('only offers returns for sales that do not require a fiscal document', async () => {
    const fixture = await render();
    const fiscalStatuses = ['pending', 'rejected', 'issued', 'voided', 'not_required'];
    salesClient.listSales.mockResolvedValue({ sales: fiscalStatuses.map((fiscalStatus, index) => ({
      id: `sale-${index}`, status: 'completed', fiscalStatus, totalMinor: 100n,
      items: [{ productId: `product-${index}`, productName: 'Café', quantity: 1n, quantityReturned: 0n, lineTotalMinor: 100n }],
      returns: [], totalRefundedMinor: 0n,
    })), totalCount: BigInt(fiscalStatuses.length) });
    const page = fixture.componentInstance as unknown as { loadSalesHistory(): Promise<void> };
    await page.loadSalesHistory();
    fixture.detectChanges();

    const articles = Array.from((fixture.nativeElement as HTMLElement).querySelectorAll('.history-item'));
    expect(articles).toHaveLength(fiscalStatuses.length);
    articles.forEach((article, index) => {
      const button = article.querySelector('button') as HTMLButtonElement;
      expect(button.disabled).toBe(index < fiscalStatuses.length - 1);
    });
  });

  it('does not show the unsupported-market notice for Brazilian tenants', async () => {
    const fixture = await render();
    expect((fixture.nativeElement as HTMLElement).querySelector('.fiscal-market-notice')).toBeNull();
  });

  it('refreshes changed prices and requires a new explicit confirmation', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as {
      addProduct(value: typeof product): void;
      addPayment(): void;
      removePayment(index: number): void;
      completeSale(): Promise<void>;
      confirmUpdatedPrices(value: boolean): void;
      totalMinor(): bigint;
      priceNeedsConfirmation(): boolean;
      priceConfirmed(): boolean;
      paymentAmount: string;
      idempotencyKey: string;
    };
    const updatedProduct = { ...product, salePrice: { currencyCode: 'BRL', units: 20n, nanos: 0 } };
    catalogClient.getProduct.mockResolvedValue({ product: updatedProduct });
    salesClient.completeSale.mockRejectedValueOnce(new ConnectError('preço ou estado do produto mudou; confirme novamente', Code.FailedPrecondition));
    salesClient.completeSale.mockResolvedValueOnce({ sale: {
      id: 'sale-2', status: 'completed', fiscalStatus: 'pending', totalMinor: 2000n,
      items: [{ productName: 'Café', quantity: 1n, lineTotalMinor: 2000n }],
      payments: [{ method: 'cash', amountMinor: 2000n }],
    } });
    page.addProduct(product);
    page.paymentAmount = '18,90';
    page.addPayment();
    const firstKey = page.idempotencyKey;

    await page.completeSale();
    expect(page.totalMinor()).toBe(2000n);
    expect(page.priceNeedsConfirmation()).toBe(true);
    expect(page.priceConfirmed()).toBe(false);
    expect(page.idempotencyKey).not.toBe(firstKey);
    await page.completeSale();
    expect(salesClient.completeSale).toHaveBeenCalledTimes(1);

    page.removePayment(0);
    page.paymentAmount = '20,00';
    page.addPayment();
    page.confirmUpdatedPrices(true);
    await page.completeSale();
    expect(salesClient.completeSale).toHaveBeenCalledTimes(2);
    fixture.detectChanges();
    expect((fixture.nativeElement as HTMLElement).textContent).toContain('Documento fiscal pendente de emissão.');
  });

  it('submits only quantities still eligible for a partial return', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as {
      selectedReturnSale: { set(value: unknown): void };
      submitReturn(): Promise<void>;
      returnReason: string;
      requestedRefund: string;
      returnQuantities: Record<string, string>;
      restockableQuantities: Record<string, string>;
    };
    page.selectedReturnSale.set({
      id: 'sale-1',
      items: [{ productId: product.id, quantity: 2n, quantityReturned: 1n }],
    });
    page.returnReason = 'Produto fechado devolvido';
    page.requestedRefund = '18,90';
    page.returnQuantities = { [product.id]: '1' };
    page.restockableQuantities = { [product.id]: '1' };

    await page.submitReturn();

    expect(salesClient.completeSaleReturn).toHaveBeenCalledTimes(1);
    const request = salesClient.completeSaleReturn.mock.calls[0][0];
    expect(request.items[0]).toMatchObject({ productId: product.id, quantityReturned: 1n, quantityRestockable: 1n });
    expect(request.requestedRefundMinor).toBe(1890n);
  });
});
