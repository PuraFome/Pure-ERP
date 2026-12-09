import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { cashSessionLocales, getCashSessionMessage } from '../src/app/cash/cash-session-translations';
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

test('route /cash opens, supplies, and closes a register session in every theme', async ({ page }) => {
  await signIn(page);
  await page.getByRole('link', { name: 'Caixa', exact: true }).click();
  await expect(page).toHaveURL(/\/cash$/);
  await expect(page.getByRole('heading', { name: 'Caixa' })).toBeVisible();

  for (const [theme, className] of [['system', ''], ['light', 'theme-light'], ['dark', 'theme-dark']]) {
    await page.evaluate(mode => localStorage.setItem('pure-erp.theme', mode), theme);
    await page.reload();
    if (theme === 'system') await expect(page.locator('html')).not.toHaveClass(/theme-dark|theme-light/);
    else await expect(page.locator('html')).toHaveClass(new RegExp(className));
    const titleColor = await page.getByRole('heading', { name: 'Caixa' }).evaluate(el => getComputedStyle(el).color);
    const surfaceColor = await page.locator('.cash-session-page').evaluate(el => getComputedStyle(el).backgroundColor);
    expect(titleColor).not.toBe(surfaceColor);
    const backLinkColor = await page.getByRole('link', { name: 'Voltar ao painel' }).evaluate(el => getComputedStyle(el).color);
    expect(backLinkColor).not.toBe(surfaceColor);
    await expect(page.getByRole('button', { name: 'Abrir sessão' })).toBeVisible();
  }

  await page.getByLabel('Fundo inicial (BRL)').fill('100,00');
  await page.getByRole('button', { name: 'Abrir sessão' }).click();
  await expect(page.getByRole('heading', { name: 'Caixa principal · CX-01' })).toBeVisible();
  await expect(page.getByText('R$ 100,00', { exact: true })).toBeVisible();

  await page.getByLabel('Valor (BRL)').fill('50,00');
  await page.getByLabel('Motivo').fill('Suprimento para troco');
  await page.getByTestId('cash-movement').click();
  await expect(page.getByText('R$ 150,00', { exact: true })).toBeVisible();

  await page.getByLabel('Dinheiro contado (BRL)').fill('145,00');
  await page.getByTestId('close-session').click();
  const closingSummary = page.getByRole('status');
  await expect(closingSummary).toContainText('R$ 145,00');
  await expect(closingSummary).toContainText('-R$ 5,00');
});

test('route /cash hides adjustments from sales and renders all supported locales', async ({ page }) => {
  await signIn(page, ['sales']);
  for (const locale of cashSessionLocales()) {
    await page.goto(`/cash?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getCashSessionMessage(locale, 'title'), exact: true })).toBeVisible();
    await expect(page.getByLabel(new RegExp(getCashSessionMessage(locale, 'openingFloat'), 'i'))).toBeVisible();
    await expect(page.getByRole('button', { name: getCashSessionMessage(locale, 'supply'), exact: true })).toHaveCount(0);
    await expect(page.getByRole('button', { name: getCashSessionMessage(locale, 'withdrawal'), exact: true })).toHaveCount(0);
  }
});
