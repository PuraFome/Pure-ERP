import { TestBed } from '@angular/core/testing';
import { CategoriesPage } from './categories.page';
import { CATALOG_CLIENT } from './catalog-client';
import { IDENTITY_CLIENT } from '../app';
import { provideRouter } from '@angular/router';

describe('route /catalog/categories', () => {
  const category = { id: 'cat-1', name: 'Bebidas', active: true };
  let catalogClient: { listCategories: ReturnType<typeof vi.fn>; createCategory: ReturnType<typeof vi.fn>; updateCategory: ReturnType<typeof vi.fn> };
  let identityClient: { getCurrentIdentity: ReturnType<typeof vi.fn> };

  beforeEach(async () => {
    catalogClient = {
      listCategories: vi.fn().mockResolvedValue({ categories: [category] }),
      createCategory: vi.fn().mockResolvedValue({ category: { ...category, id: 'cat-2', name: 'Lanches' } }),
      updateCategory: vi.fn().mockResolvedValue({ category: { ...category, name: 'Bebidas frias', active: false } }),
    };
    identityClient = { getCurrentIdentity: vi.fn().mockResolvedValue({ roleCodes: ['stock'] }) };
    await TestBed.configureTestingModule({
      imports: [CategoriesPage],
      providers: [
        provideRouter([]),
        { provide: CATALOG_CLIENT, useValue: catalogClient },
        { provide: IDENTITY_CLIENT, useValue: identityClient },
      ],
    }).compileComponents();
  });

  async function render() {
    const fixture = TestBed.createComponent(CategoriesPage);
    fixture.detectChanges();
    await fixture.whenStable();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    return fixture;
  }

  it('lists categories and gives stock users the create and edit controls', async () => {
    const fixture = await render();
    const root = fixture.nativeElement as HTMLElement;
    expect(catalogClient.listCategories).toHaveBeenCalled();
    expect(root.textContent).toContain('Bebidas');
    expect(root.querySelector('[data-testid="new-category"]')).toBeTruthy();
    expect(root.querySelector('[data-testid="edit-cat-1"]')).toBeTruthy();
  });

  it('creates a category and refreshes the list', async () => {
    const fixture = await render();
    const page = fixture.componentInstance as unknown as { categoryName: string; saveCategory(): Promise<void> };
    page.categoryName = 'Lanches';
    await page.saveCategory();
    expect(catalogClient.createCategory).toHaveBeenCalledWith(expect.objectContaining({ name: 'Lanches' }));
    expect(catalogClient.listCategories).toHaveBeenCalledTimes(2);
  });

  it('allows administrators to edit and inactivate categories', async () => {
    identityClient.getCurrentIdentity.mockResolvedValue({ roleCodes: ['admin'] });
    const fixture = await render();
    const page = fixture.componentInstance as unknown as { editCategory(category: { id: string; name: string; active: boolean }): void; saveCategory(): Promise<void>; toggleCategory(category: { id: string; name: string; active: boolean }): Promise<void>; categoryName: string };
    await page.editCategory(category);
    page.categoryName = 'Bebidas frias';
    await page.saveCategory();
    await page.toggleCategory(category);
    expect(catalogClient.updateCategory).toHaveBeenNthCalledWith(1, expect.objectContaining({ id: category.id, name: 'Bebidas frias', active: true }));
    expect(catalogClient.updateCategory).toHaveBeenNthCalledWith(2, expect.objectContaining({ id: category.id, active: false }));
  });

  it('allows sales users to read categories without mutation controls', async () => {
    identityClient.getCurrentIdentity.mockResolvedValue({ roleCodes: ['sales'] });
    const fixture = await render();
    const root = fixture.nativeElement as HTMLElement;
    expect(root.textContent).toContain('Bebidas');
    expect(root.querySelector('[data-testid="new-category"]')).toBeNull();
    expect(root.querySelector('[data-testid="edit-cat-1"]')).toBeNull();
  });

  it('shows a recoverable error when categories cannot be loaded', async () => {
    catalogClient.listCategories.mockRejectedValue(new Error('database detail'));
    const fixture = await render();
    const root = fixture.nativeElement as HTMLElement;
    expect(root.querySelector('[role="alert"]')?.textContent).toContain('Não foi possível carregar');
    expect(root.textContent).not.toContain('database detail');
  });
});
