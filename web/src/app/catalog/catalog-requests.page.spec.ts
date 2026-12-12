import { TestBed } from '@angular/core/testing';
import { create } from '@bufbuild/protobuf';
import type { Client } from '@connectrpc/connect';
import { provideRouter } from '@angular/router';
import { IDENTITY_CLIENT } from '../app';
import { IdentityService } from '../gen/stock/v1/health_pb';
import {
  CatalogRequestSchema,
  CatalogRequestStatus,
  CatalogService,
  ListCatalogRequestsRequestSchema,
} from '../gen/stock/v1/catalog_pb';
import { CATALOG_REQUESTS_CLIENT } from './catalog-requests-client';
import { CatalogRequestsPage } from './catalog-requests.page';

describe('CatalogRequestsPage', () => {
  let catalogClient: { listCatalogRequests: ReturnType<typeof vi.fn>; updateCatalogRequest: ReturnType<typeof vi.fn> };
  let identityClient: { getCurrentIdentity: ReturnType<typeof vi.fn> };
  const request = create(CatalogRequestSchema, {
    id: 'request-1', productId: 'product-1', productName: 'Café', quantity: 2n,
    customerName: 'Joana', contact: 'joana@example.test', status: CatalogRequestStatus.NEW,
    noticeVersion: '2026-12', personalDataExpired: false,
  });

  async function createPage(roleCodes: string[], requests = [request]) {
    identityClient.getCurrentIdentity.mockResolvedValue({ roleCodes });
    catalogClient.listCatalogRequests.mockResolvedValue({ requests });
    await TestBed.configureTestingModule({
      imports: [CatalogRequestsPage],
      providers: [
        provideRouter([]),
        { provide: CATALOG_REQUESTS_CLIENT, useValue: catalogClient as unknown as Client<typeof CatalogService> },
        { provide: IDENTITY_CLIENT, useValue: identityClient as unknown as Client<typeof IdentityService> },
      ],
    }).compileComponents();
    const fixture = TestBed.createComponent(CatalogRequestsPage);
    fixture.detectChanges();
    await fixture.whenStable();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    return fixture;
  }

  beforeEach(() => {
    catalogClient = { listCatalogRequests: vi.fn(), updateCatalogRequest: vi.fn().mockResolvedValue({ request }) };
    identityClient = { getCurrentIdentity: vi.fn() };
  });

  it('lists the tenant requests for stock role and transitions a new request to in progress', async () => {
    const fixture = await createPage(['stock']);
    const root = fixture.nativeElement as HTMLElement;
    expect(root.textContent).toContain('Joana');
    expect(root.textContent).toContain('joana@example.test');
    expect(catalogClient.listCatalogRequests).toHaveBeenCalledWith(expect.objectContaining({
      $typeName: ListCatalogRequestsRequestSchema.typeName, limit: 200, offset: 0,
    }));
    await (fixture.componentInstance as unknown as { updateStatus(r: typeof request, status: CatalogRequestStatus): Promise<void> })
      .updateStatus(request, CatalogRequestStatus.IN_PROGRESS);
    fixture.detectChanges();
    expect(catalogClient.updateCatalogRequest).toHaveBeenCalledWith(expect.objectContaining({ id: 'request-1', status: CatalogRequestStatus.IN_PROGRESS }));
    expect(root.querySelector('[role="status"]')?.textContent).toContain('Status atualizado.');
  });

  it('does not call the queue API for a sales-only identity', async () => {
    const fixture = await createPage(['sales']);
    expect(fixture.nativeElement.textContent).toContain('Somente administradores e estoque');
    expect(catalogClient.listCatalogRequests).not.toHaveBeenCalled();
    expect(catalogClient.updateCatalogRequest).not.toHaveBeenCalled();
  });

  it('does not expose personal details after the retention period expires', async () => {
    const expired = create(CatalogRequestSchema, { ...request, personalDataExpired: true, customerName: '', contact: '' });
    const fixture = await createPage(['admin'], [expired]);
    const root = fixture.nativeElement as HTMLElement;
    expect(root.textContent).toContain('Dados pessoais expirados e removidos');
    expect(root.textContent).not.toContain('joana@example.test');
  });
});
