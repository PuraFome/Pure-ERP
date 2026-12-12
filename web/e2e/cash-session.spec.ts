import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { cashSessionLocales, getCashSessionMessage } from '../src/app/cash/cash-session-translations';
import { getCashApprovalMessage } from '../src/app/cash/cash-approval-translations';
import { mockIdentityApi, testCredentials } from './identity-api';
import { expectVisibleFocusIndicator, signInWithKeyboard, tabTo } from './keyboard';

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

test('keyboard cash opening and closing preserve focus and tab order', async ({ page }) => {
  await signInWithKeyboard(page, ['sales']);
  await page.goto('/cash');

  const openingFloat = page.locator('input[name="openingFloat"]');
  await tabTo(page, openingFloat);
  await page.keyboard.type('100,00');
  const openSession = page.getByRole('button', { name: 'Abrir sessão' });
  await tabTo(page, openSession);
  await page.keyboard.press('Enter');

  const pageTitle = page.getByRole('heading', { name: 'Caixa', exact: true });
  await expect(pageTitle).toBeFocused();
  await expect(page.getByRole('status')).toContainText('Sessão aberta');
  await expectVisibleFocusIndicator(pageTitle);
  await page.keyboard.press('Tab');
  await expect(page.getByRole('link', { name: 'Voltar ao painel' })).toBeFocused();

  const countedCash = page.locator('input[name="countedCash"]');
  await tabTo(page, countedCash);
  await page.keyboard.type('100,00');
  const closeSession = page.getByTestId('close-session');
  await tabTo(page, closeSession);
  await page.keyboard.press('Enter');

  await expect(pageTitle).toBeFocused();
  await expect(page.getByRole('status')).toContainText('R$ 100,00');
  await expectVisibleFocusIndicator(pageTitle);
  await page.keyboard.press('Tab');
  await expect(page.getByRole('link', { name: 'Voltar ao painel' })).toBeFocused();
});

test('route /cash hides adjustments from sales and renders all supported locales', async ({ page }) => {
  await signIn(page, ['sales']);
  for (const [index, locale] of cashSessionLocales().entries()) {
    await page.goto(`/cash?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getCashSessionMessage(locale, 'title'), exact: true })).toBeVisible();
    if (index === 0) await expect(page.getByLabel(new RegExp(getCashSessionMessage(locale, 'openingFloat'), 'i'))).toBeVisible();
    await expect(page.getByRole('button', { name: getCashSessionMessage(locale, 'supply'), exact: true })).toHaveCount(0);
    await expect(page.getByRole('button', { name: getCashSessionMessage(locale, 'withdrawal'), exact: true })).toHaveCount(0);
    if (index === 0) {
      await page.getByLabel(new RegExp(getCashSessionMessage(locale, 'openingFloat'), 'i')).fill('100');
      await page.getByRole('button', { name: getCashSessionMessage(locale, 'openSession') }).click();
    }
    await expect(page.getByRole('button', { name: getCashApprovalMessage(locale, 'requestSupply') })).toBeVisible();
  }
});

test('administrator approves a seller request and the till balance changes', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin'], true);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await page.goto('/cash');
  await expect(page.getByText('Troco adicional')).toBeVisible();
  await page.getByRole('button', { name: 'Aprovar' }).click();
  await expect(page.getByText('Aprovada')).toBeVisible();
  await expect(page.getByText('R$\u00a0105,00', { exact: true })).toBeVisible();
});

test('administrator can reject a request and then close the session', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin'], true);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await page.goto('/cash');
  await page.getByRole('button', { name: 'Rejeitar' }).click();
  await expect(page.getByText('Rejeitada')).toBeVisible();
  await page.getByLabel('Dinheiro contado (BRL)').fill('100,00');
  await page.getByTestId('close-session').click();
  await expect(page.getByRole('status')).toContainText('R$ 100,00');
});

test('seller requests cash and an unresolved request blocks closing', async ({ page }) => {
  await signIn(page, ['sales']);
  await page.goto('/cash');
  await page.getByLabel('Fundo inicial (BRL)').fill('100,00');
  await page.getByRole('button', { name: 'Abrir sessão' }).click();
  await page.getByLabel('Valor (BRL)').fill('5,00');
  await page.getByLabel('Motivo').fill('Troco adicional');
  await page.getByTestId('cash-request').click();
  await expect(page.getByText('Troco adicional')).toBeVisible();
  await expect(page.getByText('Pendente')).toBeVisible();
  await page.getByLabel('Dinheiro contado (BRL)').fill('100,00');
  await page.getByTestId('close-session').click();
  await expect(page.getByRole('alert')).toBeVisible();
});
