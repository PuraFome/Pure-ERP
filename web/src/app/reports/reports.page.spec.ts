import { TestBed } from '@angular/core/testing';
import { create } from '@bufbuild/protobuf';
import { Client } from '@connectrpc/connect';
import { GetCurrentIdentityResponseSchema, IdentityService } from '../gen/stock/v1/health_pb';
import { GetDailySummaryResponseSchema, ReportsService } from '../gen/stock/v1/reports_pb';
import { IDENTITY_CLIENT } from '../app';
import { REPORTS_CLIENT } from './reports-client';
import { ReportsPage } from './reports.page';

describe('ReportsPage', () => {
  let identityClient: { getCurrentIdentity: ReturnType<typeof vi.fn> };
  let reportsClient: { getDailySummary: ReturnType<typeof vi.fn> };

  beforeEach(async () => {
    identityClient = {
      getCurrentIdentity: vi.fn().mockResolvedValue(create(GetCurrentIdentityResponseSchema, {
        userId: '11111111-1111-4111-8111-111111111111',
        tenantId: '22222222-2222-4222-8222-222222222222',
        roleCodes: ['admin'],
        currencyCode: 'BRL',
        defaultLocale: 'pt-BR',
      })),
    };
    reportsClient = {
      getDailySummary: vi.fn().mockResolvedValue(create(GetDailySummaryResponseSchema, {
        currencyCode: 'BRL', currencyScale: 2, grossMinor: 12345n, refundedMinor: 2345n, netMinor: 10000n,
        completedSaleCount: 3n, payments: [{ method: 'pix', amountMinor: 10000n }],
        openCashSessionCount: 1n, lowStockCount: 1n, newCatalogRequestCount: 2n,
        lowStockProducts: [{ productId: 'p-1', sku: 'CAF-1', name: 'Café', balance: 1n, threshold: 2n }],
      })),
    };
    await TestBed.configureTestingModule({
      imports: [ReportsPage],
      providers: [
        { provide: IDENTITY_CLIENT, useValue: identityClient as unknown as Client<typeof IdentityService> },
        { provide: REPORTS_CLIENT, useValue: reportsClient as unknown as Client<typeof ReportsService> },
      ],
    }).compileComponents();
  });

  async function createPage(): Promise<{ fixture: ReturnType<typeof TestBed.createComponent<ReportsPage>>; root: HTMLElement }> {
    const fixture = TestBed.createComponent(ReportsPage);
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    return { fixture, root: fixture.nativeElement as HTMLElement };
  }

  it('shows the administrator daily summary and all exports', async () => {
    const { fixture, root } = await createPage();
    expect(reportsClient.getDailySummary).toHaveBeenCalledOnce();
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(root.querySelector('#summary-title')).not.toBeNull();
    });
    expect(root.querySelector('#summary-title')?.textContent).toContain('Resumo de hoje');
    expect(root.textContent).toContain('R$');
    expect(root.textContent).toContain('123,45');
    expect(root.textContent).toContain('Café');
    expect(root.textContent).toContain('Novas solicitações do catálogo');
    expect(root.textContent).toContain('2');
    expect(root.textContent).toContain('Produtos (CSV)');
    expect(root.textContent).toContain('Vendas (CSV)');
  });

  it('shows only permitted exports to sales and does not request the admin summary', async () => {
    identityClient.getCurrentIdentity.mockResolvedValue(create(GetCurrentIdentityResponseSchema, {
      userId: '11111111-1111-4111-8111-111111111111',
      tenantId: '22222222-2222-4222-8222-222222222222',
      roleCodes: ['sales'], currencyCode: 'BRL', defaultLocale: 'pt-BR',
    }));
    const { root } = await createPage();
    expect(reportsClient.getDailySummary).not.toHaveBeenCalled();
    expect(root.textContent).not.toContain('Produtos (CSV)');
    expect(root.textContent).toContain('Saldos (CSV)');
    expect(root.textContent).toContain('Movimentos (CSV)');
    expect(root.textContent).toContain('Vendas (CSV)');
    expect(root.querySelectorAll('.metric-card')).toHaveLength(0);
  });

  it('shows product and stock exports without sales data to the stock role', async () => {
    identityClient.getCurrentIdentity.mockResolvedValue(create(GetCurrentIdentityResponseSchema, {
      userId: '11111111-1111-4111-8111-111111111111',
      tenantId: '22222222-2222-4222-8222-222222222222',
      roleCodes: ['stock'], currencyCode: 'BRL', defaultLocale: 'pt-BR',
    }));
    const { root } = await createPage();
    expect(reportsClient.getDailySummary).not.toHaveBeenCalled();
    expect(root.textContent).toContain('Produtos (CSV)');
    expect(root.textContent).toContain('Saldos (CSV)');
    expect(root.textContent).toContain('Movimentos (CSV)');
    expect(root.textContent).not.toContain('Vendas (CSV)');
    expect(root.querySelectorAll('.export-tools')).toHaveLength(0);
  });

  it('denies profiles without report or export permissions', async () => {
    identityClient.getCurrentIdentity.mockResolvedValue(create(GetCurrentIdentityResponseSchema, {
      userId: '11111111-1111-4111-8111-111111111111',
      tenantId: '22222222-2222-4222-8222-222222222222',
      roleCodes: ['readonly'], currencyCode: 'BRL', defaultLocale: 'pt-BR',
    }));
    const { root } = await createPage();
    expect(root.textContent).toContain('Seu perfil não pode acessar relatórios.');
    expect(root.querySelectorAll('button')).toHaveLength(0);
  });
});
