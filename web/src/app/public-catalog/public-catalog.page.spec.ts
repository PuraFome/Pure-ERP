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
