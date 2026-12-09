import { expect, test } from '@playwright/test';

const email = process.env.PURE_ERP_TEST_EMAIL;
const password = process.env.PURE_ERP_TEST_PASSWORD;

test.skip(!email || !password, 'Set the local test account credentials to run against the real API.');

test('stock user creates, searches, edits, uploads and deactivates a product through the real API', async ({ page }) => {
  const sku = `PW-${Date.now()}`;
  const name = `Playwright ${sku}`;
  await page.goto('/?locale=pt-BR');
  await page.getByLabel('E-mail').fill(email!);
  await page.getByLabel('Senha').fill(password!);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'purafome-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();
  await page.getByRole('link', { name: 'Produtos' }).click();
  await expect(page.getByRole('heading', { name: 'Produtos' })).toBeVisible();

  await page.locator('input[name="sku"]').fill(sku);
  await page.locator('input[name="name"]').fill(name);
  await page.locator('input[name="salePrice"]').fill('15,25');
  const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR4nGNgYAAAAAMAASsJTYQAAAAASUVORK5CYII=', 'base64');
  await page.locator('input[type="file"]').setInputFiles({ name: 'real-product.png', mimeType: 'image/png', buffer: png });
  await page.getByTestId('new-product').click();
  await expect(page.getByText(name, { exact: true })).toBeVisible();
  await expect(page.locator('[data-product-id]').filter({ hasText: sku })).toContainText('R$ 15,25');

  await page.locator('input[name="searchQuery"]').fill(sku);
  await page.getByRole('button', { name: 'Buscar produtos' }).click();
  const productRow = page.locator('[data-product-id]').filter({ hasText: sku });
  await expect(productRow).toBeVisible();
  await productRow.getByRole('button', { name: `Editar ${name}` }).click();
  await expect(page.locator('input[name="name"]')).toHaveValue(name);
  const editedName = `${name} atualizado`;
  await page.locator('input[name="name"]').fill(editedName);
  await page.getByTestId('new-product').click();
  await expect(page.getByText(editedName, { exact: true })).toBeVisible();
  await page.locator('[data-product-id]').filter({ hasText: sku }).getByRole('button', { name: `Inativar ${editedName}` }).click();
  await expect(page.locator('[data-product-id]').filter({ hasText: sku }).locator('.status-pill')).toHaveText('Inativa');
  await page.locator('[data-product-id]').filter({ hasText: sku }).getByRole('button', { name: `Ativar ${editedName}` }).click();
  await expect(page.locator('[data-product-id]').filter({ hasText: sku }).locator('.status-pill')).toHaveCount(0);
  await page.locator('[data-product-id]').filter({ hasText: sku }).getByRole('button', { name: `Inativar ${editedName}` }).click();
  await expect(page.locator('[data-product-id]').filter({ hasText: sku }).locator('.status-pill')).toHaveText('Inativa');
});
