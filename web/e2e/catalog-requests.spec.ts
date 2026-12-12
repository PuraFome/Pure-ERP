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

test('privacy and request queue headings are translated in all supported locales', async ({ page }) => {
  await signIn(page);
  for (const locale of catalogRequestAdminLocales()) {
    await page.goto(`/settings/privacy?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getCatalogRequestAdminMessage(locale, 'title') })).toBeVisible();
    await page.goto(`/catalog/requests?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getCatalogRequestAdminMessage(locale, 'queueTitle') })).toBeVisible();
  }
});
