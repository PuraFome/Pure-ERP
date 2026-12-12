import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { mockIdentityApi } from './identity-api';

test('public catalogue is available without an account and hides exact inventory', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED);
  await page.route('**/api/public/catalog/loja-demo', route => route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify({ slug: 'loja-demo', currency: 'BRL', products: [
      { id: 'published-1', name: 'Café', description: 'Torra média', category: 'Bebidas', price: '18.90', available: true },
      { id: 'published-2', name: 'Chá', description: '', price: '8.00', available: false },
    ] }),
  }));
  await page.goto('/store/loja-demo');
  await expect(page.getByRole('heading', { name: 'Catálogo' })).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Café' })).toBeVisible();
  await expect(page.getByText('R$ 18,90')).toBeVisible();
  await expect(page.getByText('Em estoque')).toBeVisible();
  await expect(page.getByText('Indisponível')).toBeVisible();
  await expect(page.locator('body')).not.toContainText('2 unidades');
});

test('published product images load for visitors without an account', async ({ page }) => {
  await page.route('**/api/stock.v1.IdentityService/GetCurrentIdentity', route => route.fulfill({
    status: 401, contentType: 'application/json', body: JSON.stringify({ code: 'unauthenticated', message: 'unauthenticated' }),
  }));
  await page.route('**/api/public/catalog/loja-demo', route => route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify({ slug: 'loja-demo', currency: 'BRL', products: [
      { id: 'published-image', name: 'Café', description: '', imageUrl: '/api/public/catalog/loja-demo/images/0123456789abcdef0123456789abcdef.png', price: '18.90', available: true },
    ] }),
  }));
  await page.route('**/api/public/catalog/loja-demo/images/*', route => route.fulfill({
    status: 200,
    contentType: 'image/png',
    body: Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/fYQAAAAASUVORK5CYII=', 'base64'),
  }));
  await page.goto('/store/loja-demo');
  const image = page.getByRole('img', { name: 'Café' });
  await expect(image).toBeVisible();
  await expect(image).toHaveJSProperty('naturalWidth', 1);
});

test('public catalogue messages are available in all 25 locales', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED);
  await page.route('**/api/stock.v1.IdentityService/GetCurrentIdentity', route => route.fulfill({
    status: 401, contentType: 'application/json', body: JSON.stringify({ code: 'unauthenticated', message: 'unauthenticated' }),
  }));
  await page.route('**/api/public/catalog/loja-demo', route => route.fulfill({
    status: 200, contentType: 'application/json', body: JSON.stringify({ slug: 'loja-demo', currency: 'BRL', products: [] }),
  }));
  for (const locale of ['pt-BR','bg-BG','hr-HR','cs-CZ','da-DK','nl-NL','en-GB','et-EE','fi-FI','fr-FR','de-DE','el-GR','hu-HU','ga-IE','it-IT','lv-LV','lt-LT','mt-MT','pl-PL','pt-PT','ro-RO','sk-SK','sl-SI','es-ES','sv-SE']) {
    await page.goto(`/store/loja-demo?locale=${locale}`);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
    await expect(page.locator('.catalog-state')).toBeVisible();
  }
});

