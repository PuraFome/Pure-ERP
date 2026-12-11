import { expect, test } from '@playwright/test';
import { create, toJson } from '@bufbuild/protobuf';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { GetDailySummaryResponseSchema } from '../src/app/gen/stock/v1/reports_pb';
import { getReportsMessage, reportsLocales } from '../src/app/reports/reports-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

async function signIn(page: import('@playwright/test').Page, roles: string[]): Promise<void> {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, roles);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();
}

async function mockDailySummary(page: import('@playwright/test').Page): Promise<void> {
  await page.route('**/api/stock.v1.ReportsService/GetDailySummary', route => route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify(toJson(GetDailySummaryResponseSchema, create(GetDailySummaryResponseSchema, {
      currencyCode: 'BRL', currencyScale: 2, grossMinor: 12345n, refundedMinor: 2345n, netMinor: 10000n,
      completedSaleCount: 3n, payments: [{ method: 'pix', amountMinor: 10000n }],
      openCashSessionCount: 1n, lowStockCount: 1n,
      lowStockProducts: [{ productId: 'p-1', sku: 'CAF-1', name: 'Café', balance: 1n, threshold: 2n }],
    }))),
  }));
}

test('admin sees daily figures and downloads filtered sales CSV', async ({ page }) => {
  let exportedSalesUrl = '';
  await signIn(page, ['admin']);
  await mockDailySummary(page);
  await page.route('**/api/reports/csv/sales*', async route => {
    exportedSalesUrl = route.request().url();
    await route.fulfill({ status: 200, contentType: 'text/csv; charset=utf-8', body: '\uFEFFsale_id,gross_minor\nsale-1,12345\n' });
  });
  await page.goto('/reports');
  await expect(page.getByRole('heading', { name: 'Relatórios', exact: true })).toBeVisible();
  await expect(page.getByText('R$ 123,45')).toBeVisible();
  await expect(page.getByText('Café')).toBeVisible();
  await page.getByLabel('Data inicial (UTC)').fill('2026-12-01');
  await page.getByLabel('Data final (UTC)').fill('2026-12-02');
  await page.getByLabel('Todas as vendas').click();
  await page.getByRole('option', { name: 'Somente concluídas' }).click();
  await page.getByLabel('Todos os meios').click();
  await page.getByRole('option', { name: 'Pix' }).click();
  const downloadPromise = page.waitForEvent('download');
  await page.getByRole('button', { name: 'Vendas (CSV)' }).click();
  const download = await downloadPromise;
  expect(download.suggestedFilename()).toMatch(/^pure-erp-sales-.*\.csv$/);
  const exported = new URL(exportedSalesUrl);
  expect(exported.searchParams.get('start')).toBe('2026-12-01T00:00:00.000Z');
  expect(exported.searchParams.get('end')).toBe('2026-12-03T00:00:00.000Z');
  expect(exported.searchParams.get('status')).toBe('completed');
  expect(exported.searchParams.get('method')).toBe('pix');
  await expect.poll(() => new URL(page.url()).pathname).toBe('/reports');
});

test('sales role can export sales data but does not receive the admin summary', async ({ page }) => {
  await signIn(page, ['sales']);
  await page.route('**/api/reports/csv/sales*', route => route.fulfill({ status: 200, contentType: 'text/csv', body: 'sale_id\nsale-1\n' }));
  await page.goto('/reports');
  await expect(page.getByRole('heading', { name: 'Relatórios', exact: true })).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Resumo de hoje' })).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Produtos (CSV)' })).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Saldos (CSV)' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Vendas (CSV)' })).toBeVisible();
  const downloadPromise = page.waitForEvent('download');
  await page.getByRole('button', { name: 'Vendas (CSV)' }).click();
  expect((await downloadPromise).suggestedFilename()).toMatch(/^pure-erp-sales-.*\.csv$/);
});

test('report heading renders in every supported locale', async ({ page }) => {
  await signIn(page, ['admin']);
  await mockDailySummary(page);
  for (const locale of reportsLocales()) {
    await page.goto(`/reports?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getReportsMessage(locale, 'title'), exact: true })).toBeVisible();
  }
});
