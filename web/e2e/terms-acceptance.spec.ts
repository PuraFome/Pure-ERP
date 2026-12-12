import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { getTermsAcceptanceMessage, termsAcceptanceLocales } from '../src/app/auth/terms-acceptance-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

test('requires the published terms and records acceptance before opening the workspace', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin'], false, false, 'BR', 'pilot-v1');
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();

  await expect(page.getByRole('heading', { name: 'Leia o documento publicado para esta loja e este idioma antes de continuar.' })).toBeVisible();
  await expect(page.locator('.terms-document pre')).toContainText('# Termos de demonstração');
  const acceptButton = page.getByRole('button', { name: 'Aceitar e continuar' });
  await expect(acceptButton).toBeDisabled();
  await page.getByRole('checkbox', { name: 'Confirmo que li e aceito este documento.' }).check();
  await expect(acceptButton).toBeEnabled();
  await acceptButton.click();

  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();
});

test('renders the terms acceptance flow in all supported locales', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin'], false, false, 'BR', 'pilot-v1');
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();

  for (const locale of termsAcceptanceLocales()) {
    await page.goto(`/?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getTermsAcceptanceMessage(locale, 'intro'), exact: true })).toBeVisible();
    await expect(page.getByRole('button', { name: getTermsAcceptanceMessage(locale, 'acceptButton') })).toBeDisabled();
  }
});
