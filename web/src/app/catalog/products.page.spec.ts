import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { IDENTITY_CLIENT } from '../app';
import { CATALOG_CLIENT } from './catalog-client';
import { ProductsPage } from './products.page';

describe('route /catalog/products', () => {
  const product = {
    id: 'product-1', sku: 'CAF-001', barcode: '7891234567890', name: 'Café', description: '', contentLocale: 'pt-BR',
    categoryId: 'cat-1', salePrice: { currencyCode: 'BRL', units: 18n, nanos: 900000000 }, unit: 'un',
    lowStockThreshold: 2n, imageUrl: '', active: true, publicVisible: false,
  };
  let catalogClient: {
    listProducts: ReturnType<typeof vi.fn>;
    listCategories: ReturnType<typeof vi.fn>;
    createProduct: ReturnType<typeof vi.fn>;
    updateProduct: ReturnType<typeof vi.fn>;
    setProductPrice: ReturnType<typeof vi.fn>;
    deactivateProduct: ReturnType<typeof vi.fn>;
  };
  let identityClient: { getCurrentIdentity: ReturnType<typeof vi.fn> };

  beforeEach(async () => {
    catalogClient = {
      listProducts: vi.fn().mockResolvedValue({ products: [product], totalCount: 1n }),
      listCategories: vi.fn().mockResolvedValue({ categories: [{ id: 'cat-1', name: 'Bebidas', active: true }] }),
      createProduct: vi.fn().mockResolvedValue({ product: { ...product, id: 'product-2' } }),
      updateProduct: vi.fn().mockResolvedValue({ product }),
      setProductPrice: vi.fn().mockResolvedValue({ product }),
      deactivateProduct: vi.fn().mockResolvedValue({ product: { ...product, active: false } }),
    };
    identityClient = { getCurrentIdentity: vi.fn().mockResolvedValue({ roleCodes: ['stock'], currencyCode: 'BRL', defaultLocale: 'pt-BR' }) };
    await TestBed.configureTestingModule({
      imports: [ProductsPage],
      providers: [
        provideRouter([]),
        { provide: CATALOG_CLIENT, useValue: catalogClient },
        { provide: IDENTITY_CLIENT, useValue: identityClient },
      ],
    }).compileComponents();
  });

  async function render() {
    const fixture = TestBed.createComponent(ProductsPage);
    fixture.detectChanges();
    await fixture.whenStable();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    return fixture;
  }

  it('lists and searches products and loads active categories', async () => {
    const fixture = await render();
    const root = fixture.nativeElement as HTMLElement;
    expect(catalogClient.listProducts).toHaveBeenCalled();
    expect(catalogClient.listCategories).toHaveBeenCalled();
    expect(root.textContent).toContain('CAF-001');
    expect(root.textContent).toContain('7891234567890');
    expect(root.textContent).toContain('Café');
    expect(root.querySelector('[data-testid="new-product"]')).toBeTruthy();
  });

  it('keeps public publication disabled unless the catalog manager opts in', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as {
      productForm: { publicVisible: boolean; sku: string; name: string; salePrice: string };
      saveProduct(): Promise<void>;
    };
    expect(page.productForm.publicVisible).toBe(false);
    page.productForm = { ...page.productForm, publicVisible: true, sku: 'PUB-1', name: 'Público', salePrice: '1,00' };
    await page.saveProduct();
    expect(catalogClient.createProduct).toHaveBeenCalledWith(expect.objectContaining({ publicVisible: true }));
  });

  it('requires the sale price and sends the tenant currency for every new product', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as {
      productForm: { sku: string; barcode: string; name: string; salePrice: string; lowStockThreshold: string; categoryId: string };
      saveProduct(): Promise<void>;
    };
    page.productForm = { sku: 'CHA-002', barcode: '  789222  ', name: 'Chá', salePrice: '12,50', lowStockThreshold: '0', categoryId: '' };
    await page.saveProduct();
    expect(catalogClient.createProduct).toHaveBeenCalledWith(expect.objectContaining({
      sku: 'CHA-002',
      barcode: '  789222  ',
      salePrice: expect.objectContaining({ currencyCode: 'BRL', units: 12n, nanos: 500000000 }),
    }));
  });

  it('allows disabling the low-stock alert while preserving an explicit zero threshold', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as {
      productForm: { sku: string; barcode: string; name: string; salePrice: string; lowStockThreshold: string; categoryId: string };
      saveProduct(): Promise<void>;
    };
    page.productForm = { sku: 'SEM-ALERTA', barcode: '', name: 'Sem alerta', salePrice: '0', lowStockThreshold: '', categoryId: '' };
    await page.saveProduct();
    expect(catalogClient.createProduct.mock.calls.at(-1)?.[0].lowStockThreshold).toBeUndefined();

    page.productForm = { sku: 'ALERTA-ZERO', barcode: '', name: 'Alerta zero', salePrice: '0', lowStockThreshold: '0', categoryId: '' };
    await page.saveProduct();
    expect(catalogClient.createProduct).toHaveBeenLastCalledWith(expect.objectContaining({ lowStockThreshold: 0n }));
  });

  it('lets stock users manage products but not alter existing prices', async () => {
    const fixture = await render();
    const root = fixture.nativeElement as HTMLElement;
    expect(root.querySelector('[data-testid="edit-product-1"]')).toBeTruthy();
    expect(root.querySelector('[data-testid="price-product-1"]')).toBeNull();
    expect(root.querySelector('[data-testid="deactivate-product-1"]')).toBeTruthy();
  });

  it('lets administrators change a product price', async () => {
    identityClient.getCurrentIdentity.mockResolvedValue({ roleCodes: ['admin'], currencyCode: 'BRL', defaultLocale: 'pt-BR' });
    const fixture = await render();
    const root = fixture.nativeElement as HTMLElement;
    expect(root.querySelector('[data-testid="price-product-1"]')).toBeTruthy();
  });

  it('lets catalog managers reactivate inactive products', async () => {
    catalogClient.listProducts.mockResolvedValue({ products: [{ ...product, active: false }], totalCount: 1n });
    const fixture = await render();
    const root = fixture.nativeElement as HTMLElement;
    expect(root.querySelector('[data-testid="activate-product-1"]')).toBeTruthy();
  });

  it('rejects unsupported image formats and files over five megabytes', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as { onImageSelected(event: Event): void; imageError: string };
    const file = new File([new Uint8Array(5 * 1024 * 1024 + 1)], 'large.png', { type: 'image/png' });
    const input = { files: [file], value: 'large.png' } as unknown as HTMLInputElement;
    page.onImageSelected({ target: input } as unknown as Event);
    expect(page.imageError).toBe('JPG, PNG ou WebP, até 5 MB');
    expect(input.value).toBe('');
  });

  it('shows recoverable errors without exposing API details', async () => {
    catalogClient.listProducts.mockRejectedValue(new Error('database detail'));
    const fixture = await render();
    const root = fixture.nativeElement as HTMLElement;
    expect(root.querySelector('[role="alert"]')?.textContent).toContain('Não foi possível carregar os produtos');
    expect(root.textContent).not.toContain('database detail');
  });
});
