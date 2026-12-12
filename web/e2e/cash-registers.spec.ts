import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { cashRegisterLocales, getCashRegisterMessage } from '../src/app/cash/cash-register-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

async function signIn(page: import('@playwright/test').Page, roles: string[] = ['admin']): Promise<void> {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, roles);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();
}

test('route /settings/cash-registers creates, edits, deactivates and reactivates terminals across themes', async ({ page }) => {
  await signIn(page);
  await page.getByRole('link', { name: getCashRegisterMessage('pt-BR', 'title') }).click();
  await expect(page).toHaveURL(/\/settings\/cash-registers$/);
  await expect(page.getByRole('heading', { name: getCashRegisterMessage('pt-BR', 'title') })).toBeVisible();
  await expect(page.getByText('Caixa principal', { exact: true })).toBeVisible();

  for (const [theme, className] of [['system', ''], ['light', 'theme-light'], ['dark', 'theme-dark']]) {
    await page.evaluate(mode => localStorage.setItem('pure-erp.theme', mode), theme);
    await page.reload();
    if (theme === 'system') await expect(page.locator('html')).not.toHaveClass(/theme-dark|theme-light/);
    else await expect(page.locator('html')).toHaveClass(new RegExp(className));
    const titleColor = await page.getByRole('heading', { name: getCashRegisterMessage('pt-BR', 'title') }).evaluate(el => getComputedStyle(el).color);
    const surfaceColor = await page.locator('.register-row').first().evaluate(el => getComputedStyle(el).backgroundColor);
    expect(titleColor).not.toBe(surfaceColor);
    await expect(page.getByTestId('new-cash-register')).toBeVisible();
  }

  await page.getByLabel(getCashRegisterMessage('pt-BR', 'code')).fill('cx-02');
  await page.getByLabel(getCashRegisterMessage('pt-BR', 'name')).fill('Caixa lateral');
  await page.getByTestId('new-cash-register').click();
  await expect(page.getByText('Caixa lateral', { exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'Editar Caixa lateral' }).click();
  const registerName = page.getByLabel(getCashRegisterMessage('pt-BR', 'name'));
  await expect(registerName).toHaveValue('Caixa lateral');
  await registerName.fill('Caixa do fundo');
  await registerName.press('Tab');
  await expect(registerName).toHaveValue('Caixa do fundo');
  await page.getByRole('button', { name: 'Salvar alterações' }).click();
  await expect(page.getByText('Caixa do fundo', { exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'Inativar Caixa do fundo' }).click();
  await expect(page.getByText(getCashRegisterMessage('pt-BR', 'inactive'))).toBeVisible();
  await page.getByRole('button', { name: 'Ativar Caixa do fundo' }).click();
  await expect(page.getByText(getCashRegisterMessage('pt-BR', 'inactive'))).toHaveCount(0);
});

test('route /settings/cash-registers is read-only for sales and displays all supported locales', async ({ page }) => {
  await signIn(page, ['sales']);
  for (const locale of cashRegisterLocales()) {
    await page.goto(`/settings/cash-registers?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getCashRegisterMessage(locale, 'title'), exact: true })).toBeVisible();
    await expect(page.getByTestId('new-cash-register')).toHaveCount(0);
    await expect(page.getByText('Caixa principal', { exact: true })).toBeVisible();
  }
});
