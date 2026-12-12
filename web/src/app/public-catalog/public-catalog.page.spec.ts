import { TestBed } from '@angular/core/testing';
import { ActivatedRoute } from '@angular/router';
import { PublicCatalogPage } from './public-catalog.page';
import { getPublicCatalogCopy, publicCatalogLocales } from './public-catalog-translations';

describe('public catalogue route', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('loads only public product fields and formats exact currency values', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(JSON.stringify({
      slug: 'loja-demo', currency: 'BRL', products: [{ id: 'p1', name: 'Café', description: 'Moído', price: '123456789012345.67', available: true }],
    }), { status: 200 })));
    await TestBed.configureTestingModule({
      imports: [PublicCatalogPage],
      providers: [{ provide: ActivatedRoute, useValue: { snapshot: { paramMap: { get: () => 'loja-demo' } } } }],
    }).compileComponents();
    const fixture = TestBed.createComponent(PublicCatalogPage);
    fixture.detectChanges();
    await fixture.whenStable();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    expect((fixture.nativeElement as HTMLElement).textContent).toContain('Café');
    expect((fixture.nativeElement as HTMLElement).textContent).toContain('R$ 123.456.789.012.345,67');
    expect(fetch).toHaveBeenCalledWith('/api/public/catalog/loja-demo', { credentials: 'same-origin' });
  });

  it('shows unavailable state when the public API returns an error', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('', { status: 404 })));
    await TestBed.configureTestingModule({
      imports: [PublicCatalogPage],
      providers: [{ provide: ActivatedRoute, useValue: { snapshot: { paramMap: { get: () => 'unknown' } } } }],
    }).compileComponents();
    const fixture = TestBed.createComponent(PublicCatalogPage);
    fixture.detectChanges();
    await fixture.whenStable();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    expect((fixture.nativeElement as HTMLElement).querySelector('[role="alert"]')?.textContent).toContain('Não foi possível');
  });

  it('collects a product request only when the published privacy notice is enabled', async () => {
    const mockedFetch = vi.fn()
      .mockResolvedValueOnce(new Response(JSON.stringify({
        slug: 'loja-demo', currency: 'BRL',
        privacyNotice: { controllerName: 'Loja Demo', privacyContact: 'privacy@example.test', noticeUrl: 'https://example.test/privacy', noticeVersion: 'v1', requestEnabled: true },
        products: [{ id: 'p1', name: 'Café', description: '', price: '10.00', available: false }],
      }), { status: 200 }))
      .mockResolvedValueOnce(new Response('', { status: 200 }))
      .mockResolvedValueOnce(new Response('', { status: 201 }));
    vi.stubGlobal('fetch', mockedFetch);
    vi.stubGlobal('crypto', { randomUUID: () => 'stable-request-key' });
    await TestBed.configureTestingModule({
      imports: [PublicCatalogPage],
      providers: [{ provide: ActivatedRoute, useValue: { snapshot: { paramMap: { get: () => 'loja-demo' } } } }],
    }).compileComponents();
    const fixture = TestBed.createComponent(PublicCatalogPage);
    fixture.detectChanges();
    await fixture.whenStable();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    const component = fixture.componentInstance as unknown as {
      toggleRequest(id: string): void;
      submitRequest(product: { id: string; name: string; available: boolean; description: string; price: string }): Promise<void>;
      requestName: string; requestContact: string; requestQuantity: string;
    };
    component.toggleRequest('p1');
    component.requestName = 'Joana';
    component.requestContact = 'joana@example.test';
    component.requestQuantity = '2';
    await component.submitRequest({ id: 'p1', name: 'Café', available: false, description: '', price: '10.00' });
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Recebemos sua solicitação para análise.');
    const [, options] = mockedFetch.mock.calls[2] as [string, RequestInit];
    expect(mockedFetch.mock.calls[2][0]).toBe('/api/public/catalog/loja-demo/requests');
    expect(new Headers(options.headers).get('Idempotency-Key')).toBe('stable-request-key');
    expect(JSON.parse(String(options.body))).toEqual({ productId: 'p1', quantity: 2, customerName: 'Joana', contact: 'joana@example.test', noticeVersion: 'v1' });
  });

  it('provides catalogue copy in every supported locale', () => {
    expect(publicCatalogLocales()).toHaveLength(25);
    for (const locale of publicCatalogLocales()) {
      const labels = getPublicCatalogCopy(locale);
      expect(labels.title, `${locale}.title`).toBeTruthy();
      expect(labels.loading, `${locale}.loading`).toBeTruthy();
      expect(labels.empty, `${locale}.empty`).toBeTruthy();
      expect(labels.unavailable, `${locale}.unavailable`).toBeTruthy();
      expect(labels.available, `${locale}.available`).toBeTruthy();
      expect(labels.outOfStock, `${locale}.outOfStock`).toBeTruthy();
    }
  });
});
