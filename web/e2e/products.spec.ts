import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { interfaceLocaleOptions } from '../src/app/locale-translations';
import { getProductMessage } from '../src/app/catalog/product-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

async function openProducts(page: import('@playwright/test').Page, role: 'stock' | 'admin' = 'stock') {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, [role]);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await page.getByRole('link', { name: 'Produtos' }).click();
  await expect(page).toHaveURL(/\/catalog\/products$/);
  await expect(page.getByRole('heading', { name: 'Produtos', exact: true })).toBeVisible();
}

test('route /catalog/products creates, searches, edits and deactivates a product with image upload', async ({ page }) => {
  await openProducts(page);
  await expect(page.getByText('CAF-001', { exact: false })).toBeVisible();
  await expect(page.getByText('R$ 18,90')).toBeVisible();

  await page.locator('input[name="sku"]').fill('CHA-002');
  await page.locator('input[name="name"]').fill('Chá verde');
  await page.locator('textarea[name="description"]').fill('Chá de folhas');
  await page.locator('input[name="salePrice"]').fill('12,50');
  await page.locator('input[name="lowStockThreshold"]').fill('4');
  await page.locator('input[type="file"]').setInputFiles({
    name: 'large.png',
    mimeType: 'image/png',
    buffer: Buffer.concat([Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]), Buffer.alloc(5 * 1024 * 1024)]),
  });
  await expect(page.locator('[role="alert"]')).toContainText('até 5 MB');
  await page.locator('input[type="file"]').setInputFiles({
    name: 'cha.png',
    mimeType: 'image/png',
    buffer: Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
  });
  await page.getByTestId('new-product').click();
  await expect(page.getByText('Chá verde', { exact: true })).toBeVisible();
  await expect(page.locator('[data-product-id="product-2"] img')).toHaveAttribute('src', /uploads\/product-images/);

  await page.locator('input[name="searchQuery"]').fill('CHA-002');
  await page.getByRole('button', { name: 'Buscar produtos' }).click();
  await expect(page.getByText('Chá verde', { exact: true })).toBeVisible();
  await expect(page.locator('[data-product-id="product-1"]')).toHaveCount(0);

  await page.getByTestId('edit-product-2').click();
  await expect(page.locator('input[name="name"]')).toHaveValue('Chá verde');
  await page.locator('input[name="name"]').fill('Chá verde orgânico');
  await page.getByTestId('new-product').click();
  await expect(page.getByText('Chá verde orgânico', { exact: true })).toBeVisible();
  await page.getByTestId('deactivate-product-2').click();
  await expect(page.locator('[data-product-id="product-2"] .status-pill')).toHaveText('Inativa');
  await page.getByTestId('activate-product-2').click();
  await expect(page.locator('[data-product-id="product-2"] .status-pill')).toHaveCount(0);
});

test('administrators can change sale prices and the product route adapts to a mobile viewport', async ({ page }) => {
  await openProducts(page, 'admin');
  for (const [theme, className] of [['system', ''], ['light', 'theme-light'], ['dark', 'theme-dark']]) {
    await page.evaluate(mode => localStorage.setItem('pure-erp.theme', mode), theme);
    await page.reload();
    if (theme === 'system') await expect(page.locator('html')).not.toHaveClass(/theme-dark|theme-light/);
    else await expect(page.locator('html')).toHaveClass(new RegExp(className));
    const contrast = await page.locator('.products-page').evaluate(element => {
      const style = getComputedStyle(element);
      return style.color !== style.backgroundColor;
    });
    expect(contrast).toBe(true);
  }
  await page.setViewportSize({ width: 390, height: 844 });
  await page.getByTestId('price-product-1').click();
  await page.locator('input[name="priceValue"]').fill('21,75');
  await page.getByRole('button', { name: 'Salvar alterações' }).click();
  await expect(page.locator('[data-product-id="product-1"]')).toContainText('R$ 21,75');
  const width = await page.locator('body').evaluate(element => element.scrollWidth);
  expect(width).toBeLessThanOrEqual(390);
});

test('administrators can preview and confirm an all-valid initial catalogue CSV', async ({ page }) => {
  await openProducts(page, 'admin');
  let committedContent = '';
  await page.route('**/api/stock.v1.CatalogService/PreviewCatalogCsvImport', route => route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify({ rowCount: 1, validRowCount: 1, issues: [] }),
  }));
  await page.route('**/api/stock.v1.CatalogService/CommitCatalogCsvImport', async route => {
    committedContent = (route.request().postDataJSON() as { csvContent: string }).csvContent;
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ importId: 'import-1', productCount: 1, openingMovementCount: 1, replayed: false }),
    });
  });

  const csv = 'sku,name,description,category,price,initial_quantity,low_stock_threshold,barcode,content_locale\nCHA-002,Chá verde,,Bebidas,12.50,4,,,pt-BR\n';
  await page.getByTestId('csv-import-file').setInputFiles({
    name: 'catalogo.csv',
    mimeType: 'text/csv',
    buffer: Buffer.from(csv, 'utf8'),
  });
  await page.getByTestId('csv-import-preview').click();
  await expect(page.locator('.csv-import-preview')).toContainText('Linhas válidas: 1 de 1.');
  await page.getByTestId('csv-import-confirm').click();
  await expect(page.getByRole('status')).toContainText(getProductMessage('pt-BR', 'csvSuccess').replace('{count}', '1'));
  expect(committedContent).toBe(csv);
});

test('product route renders translated labels in every supported locale', async ({ page }) => {
  await openProducts(page, 'admin');
  for (const locale of interfaceLocaleOptions()) {
    await page.goto(`/catalog/products?locale=${locale.code}`);
    await expect(page.getByRole('heading', { name: getProductMessage(locale.code, 'title'), exact: true })).toBeVisible();
    await expect(page.getByLabel(getProductMessage(locale.code, 'search'))).toBeVisible();
    await expect(page.getByLabel(getProductMessage(locale.code, 'salePrice'))).toBeVisible();
  }
});
