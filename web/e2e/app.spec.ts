import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { mockIdentityApi, testCredentials } from './identity-api';

test('route / renders the login screen without browser errors', async ({ page }) => {
  const pageErrors: string[] = [];
  page.on('pageerror', (error) => pageErrors.push(error.message));
  await mockIdentityApi(page, AuthenticationStep.TOTP_REQUIRED);
  await page.goto('/');

  await expect(page.getByRole('heading', { name: 'Estoque e vendas, com dados rastreáveis.' })).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Entrar' })).toBeVisible();
  await expect(page.getByLabel('E-mail')).toBeVisible();
  await expect(page.getByLabel('Senha')).toBeVisible();
  await expect(page.getByText('API conectada')).toBeVisible();
  expect(pageErrors).toEqual([]);
});

test('route / supports login, store selection, TOTP setup, dashboard and logout', async ({ page }) => {
  const pageErrors: string[] = [];
  page.on('pageerror', (error) => pageErrors.push(error.message));
  await mockIdentityApi(page, AuthenticationStep.TOTP_SETUP_REQUIRED);
  await page.goto('/');

  await expect(page.getByRole('heading', { name: 'Entrar' })).toBeVisible();
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();

  await expect(page.getByRole('heading', { name: 'Escolha uma loja' })).toBeVisible();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.locator('.totp-secret')).toHaveText('ABCD1234');
  await page.getByLabel('Código de seis dígitos').fill(testCredentials.totp);
  await page.getByRole('button', { name: 'Verificar código' }).click();

  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();
  await page.getByRole('button', { name: 'Sair' }).click();
  await expect(page.getByRole('heading', { name: 'Entrar' })).toBeVisible();
  expect(pageErrors).toEqual([]);
});

test('route / displays the TOTP challenge for an already-enrolled administrator', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.TOTP_REQUIRED);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Verificação em duas etapas' })).toBeVisible();
  await expect(page.getByLabel('Código de seis dígitos')).toBeVisible();
});

test('route / persists theme and changes to a translated interface locale', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.TOTP_REQUIRED);
  await page.goto('/');

  await page.getByRole('combobox', { name: 'Tema' }).click();
  await page.getByRole('option', { name: 'Escuro' }).click();
  await expect(page.locator('html')).toHaveClass(/theme-dark/);

  await page.getByRole('combobox', { name: 'Idioma' }).click();
  await page.getByRole('option', { name: 'Français' }).click();
  await expect(page).toHaveURL(/locale=fr-FR/);

  await expect(page.getByRole('heading', { name: 'Bienvenue dans Pure ERP' })).toBeVisible();
  await page.reload();
  await expect(page.locator('html')).toHaveClass(/theme-dark/);
  await expect(page.getByRole('heading', { name: 'Bienvenue dans Pure ERP' })).toBeVisible();
});
