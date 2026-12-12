import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { getFiscalProfileMessage } from '../src/app/settings/fiscal-profile-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

test('administrator configures the fiscal profile without implying invoice issuance', async ({ page }) => {
  let getCalled = false;
  let submitted: { taxId?: string; nfceEnvironment?: number } | undefined;
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin']);
  page.on('request', request => {
    if (request.url().includes('GetFiscalProfile')) getCalled = true;
    if (request.url().includes('UpdateFiscalProfile')) {
      submitted = (request.postDataJSON() as { profile: { taxId?: string; nfceEnvironment?: number } }).profile;
    }
  });
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();

  await page.getByRole('link', { name: getFiscalProfileMessage('pt-BR', 'title') }).click();
  await expect(page).toHaveURL(/\/settings\/fiscal-profile$/);
  await expect(page.getByRole('heading', { name: getFiscalProfileMessage('pt-BR', 'title') })).toBeVisible();
  await expect.poll(() => getCalled).toBe(true);
  await expect(page.getByLabel(getFiscalProfileMessage('pt-BR', 'companyName'))).toHaveValue('Loja Demo');
  await expect(page.getByText(getFiscalProfileMessage('pt-BR', 'notice'))).toBeVisible();
  await page.getByLabel(getFiscalProfileMessage('pt-BR', 'taxId')).fill('ab123456789012');
  await page.getByLabel(getFiscalProfileMessage('pt-BR', 'environment')).selectOption({ label: getFiscalProfileMessage('pt-BR', 'environmentHomologation') });
  await page.getByRole('button', { name: getFiscalProfileMessage('pt-BR', 'save') }).click();
  await expect(page.locator('.form-success')).toHaveText(getFiscalProfileMessage('pt-BR', 'saved'));
  expect(submitted?.taxId).toBe('ab123456789012');
  expect(submitted?.nfceEnvironment).toBe(2);
});
