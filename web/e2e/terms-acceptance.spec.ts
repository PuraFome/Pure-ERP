import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { getTermsAcceptanceMessage, termsAcceptanceLocales } from '../src/app/auth/terms-acceptance-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

test('requires the published terms and records acceptance before opening the workspace', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin'], false, false, 'BR', 'pilot-v1');
  await page.goto('/?locale=en-GB');
  await page.locator('input[name=email]').fill(testCredentials.email);
  await page.locator('input[name=password]').fill(testCredentials.password);
  await page.locator('button[type=submit]').click();
  await page.getByRole('button', { name: 'loja-demo' }).click();

  await expect(page.getByRole('heading', { name: getTermsAcceptanceMessage('en-GB', 'intro') })).toBeVisible();
  await expect(page.locator('.terms-document pre')).toContainText('# Termos de demonstração');
  await expect(page.locator('.terms-metadata dd').nth(1)).toHaveText('pt-BR');
  const acceptButton = page.getByRole('button', { name: getTermsAcceptanceMessage('en-GB', 'acceptButton') });
  await expect(acceptButton).toBeDisabled();
  await page.getByRole('checkbox', { name: getTermsAcceptanceMessage('en-GB', 'acceptConfirmation') }).check();
  await expect(acceptButton).toBeEnabled();
  await acceptButton.click();

  await expect(page.getByRole('heading', { name: 'Welcome to Pure ERP' })).toBeVisible();
});

test('renders the terms acceptance flow in all supported locales', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin'], false, false, 'BR', 'pilot-v1');
  await page.goto('/');
  await page.locator('input[name=email]').fill(testCredentials.email);
  await page.locator('input[name=password]').fill(testCredentials.password);
  await page.locator('button[type=submit]').click();
  await page.getByRole('button', { name: 'loja-demo' }).click();

  for (const locale of termsAcceptanceLocales()) {
    await page.goto(`/?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getTermsAcceptanceMessage(locale, 'intro'), exact: true })).toBeVisible();
    await expect(page.getByRole('button', { name: getTermsAcceptanceMessage(locale, 'acceptButton') })).toBeDisabled();
  }
});
