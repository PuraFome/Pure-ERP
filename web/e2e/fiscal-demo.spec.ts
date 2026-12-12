import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { fiscalDemoLocales, getFiscalDemoMessage } from '../src/app/fiscal-demo/fiscal-demo-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

async function signIn(page: import('@playwright/test').Page): Promise<void> {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['sales']);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();
}

test('fiscal demo is clearly fictional and never calls a fiscal API', async ({ page }) => {
  const apiRequests: string[] = [];
  await signIn(page);
  page.on('request', request => {
    if (request.url().includes('/api/stock.v1.')) apiRequests.push(request.url());
  });
  const requestsBeforeNavigation = apiRequests.length;

  await page.getByRole('link', { name: getFiscalDemoMessage('pt-BR', 'title') }).click();
  await expect(page).toHaveURL(/\/fiscal-demo$/);
  await expect(page.getByRole('heading', { name: getFiscalDemoMessage('pt-BR', 'title') })).toBeVisible();
  await expect(page.getByRole('note')).toContainText(getFiscalDemoMessage('pt-BR', 'warningTitle'));
  await expect(page.getByRole('note')).toContainText(getFiscalDemoMessage('pt-BR', 'warningText'));
  await expect(page.getByText('DEMO-NFCE-2026-0001')).toBeVisible();
  await expect(page.getByText('DEMO-KEY-NOT-VALID')).toBeVisible();
  await expect(page.getByText(getFiscalDemoMessage('pt-BR', 'sampleStatus'))).toBeVisible();
  await expect(page.locator('main button')).toHaveCount(0);
  expect(apiRequests).toHaveLength(requestsBeforeNavigation);
});

test('fiscal demo warning and title are translated in all supported locales', async ({ page }) => {
  await signIn(page);
  for (const locale of fiscalDemoLocales()) {
    await page.goto(`/fiscal-demo?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getFiscalDemoMessage(locale, 'title') })).toBeVisible();
    await expect(page.getByRole('note')).toContainText(getFiscalDemoMessage(locale, 'warningTitle'));
    await expect(page.getByRole('note')).toContainText(getFiscalDemoMessage(locale, 'warningText'));
  }
});
