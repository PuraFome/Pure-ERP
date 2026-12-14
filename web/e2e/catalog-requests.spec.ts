import { create, toJson } from '@bufbuild/protobuf';
import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import {
  CatalogRequestSchema,
  CatalogRequestStatus,
  ListCatalogRequestsResponseSchema,
  UpdateCatalogRequestResponseSchema,
} from '../src/app/gen/stock/v1/catalog_pb';
import { catalogRequestAdminLocales, getCatalogRequestAdminMessage } from '../src/app/catalog/catalog-request-admin-translations';
import { getCatalogRequestQueueMessage } from '../src/app/catalog/catalog-request-queue-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

async function signIn(page: import('@playwright/test').Page, roleCodes = ['admin']): Promise<void> {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, roleCodes);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();
}

test('administrator sees the 90-day default while privacy notice remains required', async ({ page }) => {
  let saved: Record<string, unknown> | undefined;
  await signIn(page);
  await page.route('**/api/stock.v1.PrivacyService/GetPrivacySettings', route => route.fulfill({
    status: 200, contentType: 'application/json',
    body: JSON.stringify({ settings: { controllerName: '', privacyContact: '', noticeUrl: '', noticeVersion: '', requestRetentionDays: 90 } }),
  }));
  await page.route('**/api/stock.v1.PrivacyService/UpdatePrivacySettings', route => {
    saved = route.request().postDataJSON() as Record<string, unknown>;
    return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(saved) });
  });
  await page.getByRole('link', { name: getCatalogRequestAdminMessage('pt-BR', 'title') }).click();
  await expect(page).toHaveURL(/\/settings\/privacy$/);
  await expect(page.getByRole('heading', { name: getCatalogRequestAdminMessage('pt-BR', 'title') })).toBeVisible();
  await expect(page.getByLabel(getCatalogRequestAdminMessage('pt-BR', 'retentionDays'))).toHaveValue('90');
  const save = page.getByRole('button', { name: getCatalogRequestAdminMessage('pt-BR', 'save') });
  await expect(save).toBeDisabled();
  await page.getByLabel(getCatalogRequestAdminMessage('pt-BR', 'controller')).fill('Loja Demo LTDA');
  await page.getByLabel(getCatalogRequestAdminMessage('pt-BR', 'contact')).fill('privacidade@example.test');
  await page.getByLabel(getCatalogRequestAdminMessage('pt-BR', 'noticeUrl')).fill('https://example.test/privacidade');
  await page.getByLabel(getCatalogRequestAdminMessage('pt-BR', 'noticeVersion')).fill('2026-12');
  await page.getByLabel(getCatalogRequestAdminMessage('pt-BR', 'effectiveAt')).fill('2026-12-01T10:00');
  await page.getByLabel(getCatalogRequestAdminMessage('pt-BR', 'retentionDays')).fill('30');
  await save.click();
  await expect(page.getByRole('status')).toContainText(getCatalogRequestAdminMessage('pt-BR', 'saved'));
  expect(saved?.settings).toMatchObject({ controllerName: 'Loja Demo LTDA', noticeVersion: '2026-12', requestRetentionDays: 30 });
});

test('sales role cannot access privacy settings or catalog request queue', async ({ page }) => {
  let privacyCalls = 0;
  const queueCalls: string[] = [];
  await signIn(page, ['sales']);
  page.on('request', request => {
    if (request.url().includes('/api/stock.v1.PrivacyService/')) privacyCalls++;
    if (request.url().includes('/api/stock.v1.CatalogService/ListCatalogRequests')) queueCalls.push(request.url());
  });
  await expect(page.getByRole('link', { name: getCatalogRequestAdminMessage('en-GB', 'queueTitle') })).toHaveCount(0);
  await page.goto('/settings/privacy');
  await expect(page.getByText(getCatalogRequestAdminMessage('pt-BR', 'noAccess'))).toBeVisible();
  await page.goto('/catalog/requests');
  await expect(page.getByText(getCatalogRequestAdminMessage('pt-BR', 'queueNoAccess'))).toBeVisible();
  expect(privacyCalls).toBe(0);
  expect(queueCalls).toEqual([]);
});

test('stock role can update an isolated request through its allowed transition', async ({ page }) => {
  let updated: Record<string, unknown> | undefined;
  const request = create(CatalogRequestSchema, {
    id: 'request-1', productId: 'product-1', productName: 'Café', quantity: 2n,
    customerName: 'Joana', contact: 'joana@example.test', status: CatalogRequestStatus.NEW,
    noticeVersion: 'v1', personalDataExpired: false,
  });
  await signIn(page, ['stock']);
  await page.route('**/api/stock.v1.CatalogService/ListCatalogRequests', route => route.fulfill({
    status: 200, contentType: 'application/json',
    body: JSON.stringify(toJson(ListCatalogRequestsResponseSchema, create(ListCatalogRequestsResponseSchema, { requests: [request] }))),
  }));
  await page.route('**/api/stock.v1.CatalogService/UpdateCatalogRequest', route => {
    updated = route.request().postDataJSON() as Record<string, unknown>;
    const inProgress = create(CatalogRequestSchema, { ...request, status: CatalogRequestStatus.IN_PROGRESS });
    return route.fulfill({
      status: 200, contentType: 'application/json',
      body: JSON.stringify(toJson(UpdateCatalogRequestResponseSchema, create(UpdateCatalogRequestResponseSchema, { request: inProgress }))),
    });
  });
  await page.goto('/catalog/requests');
  await expect(page.getByRole('heading', { name: getCatalogRequestAdminMessage('pt-BR', 'queueTitle') })).toBeVisible();
  await expect(page.getByText('joana@example.test')).toBeVisible();
  await page.getByRole('button', { name: getCatalogRequestAdminMessage('pt-BR', 'inProgress') }).click();
  await expect(page.getByRole('status')).toContainText(getCatalogRequestAdminMessage('pt-BR', 'updated'));
  expect(updated).toMatchObject({ id: 'request-1', status: 'CATALOG_REQUEST_STATUS_IN_PROGRESS' });
});

test('stock filters the queue, saves an internal note, and marks a request with no forecast', async ({ page }) => {
  const original = create(CatalogRequestSchema, {
    id: 'request-2', productId: 'product-2', productName: 'Café especial', quantity: 3n,
    customerName: 'Joana', contact: 'joana@example.test', status: CatalogRequestStatus.IN_PROGRESS,
    noticeVersion: 'v1', personalDataExpired: false, internalNote: '',
  });
  let receivedFilter: Record<string, unknown> | undefined;
  const updates: Record<string, unknown>[] = [];
  await signIn(page, ['stock']);
  await page.route('**/api/stock.v1.CatalogService/ListCatalogRequests', async route => {
    receivedFilter = route.request().postDataJSON() as Record<string, unknown>;
    return route.fulfill({
      status: 200, contentType: 'application/json',
      body: JSON.stringify(toJson(ListCatalogRequestsResponseSchema, create(ListCatalogRequestsResponseSchema, { requests: [original] }))),
    });
  });
  await page.route('**/api/stock.v1.CatalogService/UpdateCatalogRequest', async route => {
    const update = route.request().postDataJSON() as Record<string, unknown>;
    updates.push(update);
    const status = update.status === 'CATALOG_REQUEST_STATUS_NO_FORECAST'
      ? CatalogRequestStatus.NO_FORECAST
      : CatalogRequestStatus.IN_PROGRESS;
    const updated = create(CatalogRequestSchema, {
      ...original,
      status,
      internalNote: typeof update.internalNote === 'string' ? update.internalNote : original.internalNote,
    });
    return route.fulfill({
      status: 200, contentType: 'application/json',
      body: JSON.stringify(toJson(UpdateCatalogRequestResponseSchema, create(UpdateCatalogRequestResponseSchema, { request: updated }))),
    });
  });
  await page.goto('/catalog/requests');
  await expect(page.getByRole('heading', { name: getCatalogRequestAdminMessage('pt-BR', 'queueTitle') })).toBeVisible();

  await page.locator('select[name=statusFilter]').selectOption({ label: getCatalogRequestAdminMessage('pt-BR', 'inProgress') });
  await page.getByLabel(getCatalogRequestQueueMessage('pt-BR', 'productFilter')).fill('Café');
  await page.getByLabel(getCatalogRequestQueueMessage('pt-BR', 'dateStart')).fill('2026-12-10');
  await page.getByLabel(getCatalogRequestQueueMessage('pt-BR', 'dateEnd')).fill('2026-12-10');
  await page.getByRole('button', { name: getCatalogRequestQueueMessage('pt-BR', 'applyFilters') }).click();
  await expect.poll(() => receivedFilter?.productQuery).toBe('Café');
  expect(receivedFilter).toMatchObject({ status: 'CATALOG_REQUEST_STATUS_IN_PROGRESS', productQuery: 'Café' });
  expect(new Date(String(receivedFilter?.createdAtStart)).toISOString()).toBe('2026-12-10T00:00:00.000Z');
  expect(new Date(String(receivedFilter?.createdAtEnd)).toISOString()).toBe('2026-12-11T00:00:00.000Z');

  await page.getByLabel(getCatalogRequestQueueMessage('pt-BR', 'internalNote')).fill('Ligar na próxima semana');
  await page.getByRole('button', { name: getCatalogRequestQueueMessage('pt-BR', 'saveNote') }).click();
  await expect(page.getByRole('status')).toContainText(getCatalogRequestQueueMessage('pt-BR', 'noteSaved'));
  expect(updates[0]).toMatchObject({ id: 'request-2', internalNote: 'Ligar na próxima semana' });
  expect(updates[0].status).toBeUndefined();

  await page.getByRole('button', { name: getCatalogRequestQueueMessage('pt-BR', 'noForecast') }).click();
  await expect(page.locator('.status-pill')).toHaveText(getCatalogRequestQueueMessage('pt-BR', 'noForecast'));
  expect(updates[1]).toMatchObject({ id: 'request-2', status: 'CATALOG_REQUEST_STATUS_NO_FORECAST' });
});

test('privacy and request queue headings are translated in all supported locales', async ({ page }) => {
  await signIn(page);
  for (const locale of catalogRequestAdminLocales()) {
    await page.goto(`/settings/privacy?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getCatalogRequestAdminMessage(locale, 'title') })).toBeVisible();
    await page.goto(`/catalog/requests?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getCatalogRequestAdminMessage(locale, 'queueTitle') })).toBeVisible();
  }
});
