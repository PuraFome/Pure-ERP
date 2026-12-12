import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { mockIdentityApi } from './identity-api';
import { catalogRequestFormLocales, getCatalogRequestFormMessage } from '../src/app/public-catalog/catalog-request-translations';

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
    status: 200, contentType: 'application/json', body: JSON.stringify({
      slug: 'loja-demo', currency: 'BRL',
      privacyNotice: { controllerName: 'Loja Demo', privacyContact: 'privacy@example.test', noticeUrl: 'https://example.test/privacy', noticeVersion: 'v1', requestEnabled: true },
      products: [{ id: 'p1', name: 'Café', description: '', price: '18.90', available: false }],
    }),
  }));
  for (const locale of catalogRequestFormLocales()) {
    await page.goto(`/store/loja-demo?locale=${locale}`);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
    await page.getByRole('button', { name: getCatalogRequestFormMessage(locale, 'requestButton') }).click();
    await expect(page.getByRole('heading', { name: getCatalogRequestFormMessage(locale, 'requestTitle') })).toBeVisible();
    await expect(page.getByLabel(getCatalogRequestFormMessage(locale, 'customerName'))).toBeVisible();
    await expect(page.getByLabel(getCatalogRequestFormMessage(locale, 'contact'))).toBeVisible();
    await expect(page.getByLabel(getCatalogRequestFormMessage(locale, 'quantity'))).toBeVisible();
    await expect(page.getByText(getCatalogRequestFormMessage(locale, 'disclaimer'))).toBeVisible();
  }
});

test('catalog request form stays hidden until the public privacy configuration is ready', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED);
  await page.route('**/api/stock.v1.IdentityService/GetCurrentIdentity', route => route.fulfill({
    status: 401, contentType: 'application/json', body: JSON.stringify({ code: 'unauthenticated', message: 'unauthenticated' }),
  }));
  await page.route('**/api/public/catalog/loja-demo', route => route.fulfill({
    status: 200, contentType: 'application/json', body: JSON.stringify({
      slug: 'loja-demo', currency: 'BRL', privacyNotice: { requestEnabled: false },
      products: [{ id: 'p1', name: 'Café', description: '', price: '18.90', available: false }],
    }),
  }));
  await page.goto('/store/loja-demo');
  await expect(page.getByText('Indisponível')).toBeVisible();
  await expect(page.getByRole('button', { name: 'Solicitar produto' })).toHaveCount(0);
});

test('public request uses the shown notice version and an idempotency key without promising replenishment', async ({ page }) => {
  let received: Record<string, unknown> | undefined;
  let idempotencyKey = '';
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED);
  await page.route('**/api/stock.v1.IdentityService/GetCurrentIdentity', route => route.fulfill({
    status: 401, contentType: 'application/json', body: JSON.stringify({ code: 'unauthenticated', message: 'unauthenticated' }),
  }));
  await page.route('**/api/public/catalog/loja-demo', route => route.fulfill({
    status: 200, contentType: 'application/json', body: JSON.stringify({
      slug: 'loja-demo', currency: 'BRL', privacyNotice: { controllerName: 'Loja Demo', privacyContact: 'privacy@example.test', noticeUrl: 'https://example.test/privacy', noticeVersion: 'v1', requestEnabled: true },
      products: [{ id: 'p1', name: 'Café', description: '', price: '18.90', available: false }],
    }),
  }));
  await page.route('**/api/public/catalog/loja-demo/requests', async route => {
    received = route.request().postDataJSON() as Record<string, unknown>;
    idempotencyKey = route.request().headers()['idempotency-key'] ?? '';
    await route.fulfill({ status: 201, contentType: 'application/json', body: '{}' });
  });
  await page.goto('/store/loja-demo');
  await page.getByRole('button', { name: 'Solicitar produto' }).click();
  await expect(page.getByText('O pedido não reserva estoque nem garante reposição. Consulte o aviso de privacidade antes de enviar.')).toBeVisible();
  await page.getByLabel('Seu nome').fill('Joana');
  await page.getByLabel('Como podemos entrar em contato?').fill('joana@example.test');
  await page.getByLabel('Quantidade desejada').fill('2');
  await page.getByRole('button', { name: 'Enviar solicitação' }).click();
  await expect(page.getByRole('status')).toContainText('Recebemos sua solicitação para análise.');
  expect(received).toEqual({ productId: 'p1', quantity: 2, customerName: 'Joana', contact: 'joana@example.test', noticeVersion: 'v1' });
  expect(idempotencyKey).toMatch(/^[0-9a-f-]{36}$/i);
});

