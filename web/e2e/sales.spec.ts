import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { getSalesMessage, salesLocales } from '../src/app/sales/sales-translations';
import { mockIdentityApi, testCredentials } from './identity-api';
import { expectVisibleFocusIndicator, signInWithKeyboard, tabTo } from './keyboard';

async function signInWithOpenSession(page: import('@playwright/test').Page, roles: string[] = ['admin']): Promise<void> {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, roles, true);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();
}

test('route /sales records a split-payment sale and prints a non-fiscal receipt', async ({ page }) => {
  await signInWithOpenSession(page, ['sales']);
  await page.goto('/sales');
  await expect(page.getByRole('heading', { name: 'Vendas', exact: true })).toBeVisible();
  await expect(page.getByText('CAF-001')).toBeVisible();

  for (const [theme, className] of [['system', ''], ['light', 'theme-light'], ['dark', 'theme-dark']]) {
    await page.evaluate(mode => localStorage.setItem('pure-erp.theme', mode), theme);
    await page.reload();
    if (theme === 'system') await expect(page.locator('html')).not.toHaveClass(/theme-dark|theme-light/);
    else await expect(page.locator('html')).toHaveClass(new RegExp(className));
    const titleColor = await page.getByRole('heading', { name: 'Vendas', exact: true }).evaluate(el => getComputedStyle(el).color);
    const surfaceColor = await page.locator('.product-panel').evaluate(el => getComputedStyle(el).backgroundColor);
    expect(titleColor).not.toBe(surfaceColor);
    await expect(page.getByRole('button', { name: 'Adicionar', exact: true })).toBeVisible();
  }
  const barcodeSearch = page.locator('input[name="productSearch"]');
  await barcodeSearch.fill('7891234567890');
  await expect(page.getByText('CAF-001')).toBeVisible();
  await barcodeSearch.clear();
  await page.setViewportSize({ width: 375, height: 812 });
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  await page.setViewportSize({ width: 1280, height: 800 });

  await page.getByRole('button', { name: 'Adicionar', exact: true }).click();
  await page.getByLabel('Quantidade (un)').fill('2');
  await page.getByLabel('Valor (BRL)').fill('18,90');
  await page.getByRole('button', { name: 'Adicionar pagamento' }).click();
  await page.getByLabel('Forma de pagamento').click();
  await page.getByRole('option', { name: 'Cartão' }).click();
  await page.getByLabel('Valor (BRL)').fill('18,90');
  await page.getByRole('button', { name: 'Adicionar pagamento' }).click();
  await expect(page.locator('.payment-row')).toHaveCount(2);
  await page.getByRole('button', { name: 'Concluir venda' }).click();
  await expect(page.locator('.receipt-note')).toHaveText('Comprovante não fiscal');
  await expect(page.locator('.sale-result')).toContainText('Café');
  await expect(page.locator('.sale-result')).toContainText('37,80');
  await expect(page.getByRole('button', { name: 'Imprimir comprovante' })).toBeVisible();
  await page.emulateMedia({ media: 'print' });
  await expect(page.locator('.receipt-print')).toBeVisible();
  await expect(page.locator('.sale-result')).toBeHidden();
});

test('keyboard sale completion preserves focus and follows receipt tab order', async ({ page }) => {
  await signInWithKeyboard(page, ['sales'], true);
  await page.goto('/sales');

  const addProduct = page.getByRole('button', { name: 'Adicionar', exact: true });
  await expect(addProduct).toBeVisible();
  await tabTo(page, addProduct);
  await page.keyboard.press('Enter');

  const paymentAmount = page.locator('input[name="paymentAmount"]');
  await tabTo(page, paymentAmount);
  await page.keyboard.type('18,90');
  const addPayment = page.getByRole('button', { name: 'Adicionar pagamento' });
  await tabTo(page, addPayment);
  await page.keyboard.press('Enter');

  const completeSale = page.getByRole('button', { name: 'Concluir venda' });
  await tabTo(page, completeSale);
  await page.keyboard.press('Enter');

  const pageTitle = page.getByRole('heading', { name: 'Vendas', exact: true });
  await expect(pageTitle).toBeFocused();
  await expect(page.getByRole('status')).toContainText('Comprovante não fiscal');
  await expectVisibleFocusIndicator(pageTitle);

  await page.keyboard.press('Tab');
  await expect(page.getByRole('link', { name: 'Voltar ao painel' })).toBeFocused();
  await page.keyboard.press('Tab');
  await expect(page.getByRole('button', { name: 'Imprimir comprovante' })).toBeFocused();
  await page.keyboard.press('Tab');
  await expect(page.locator('.sale-actions button').nth(1)).toBeFocused();
});

test('route /sales labels render in every supported locale', async ({ page }) => {
  await signInWithOpenSession(page, ['sales']);
  for (const locale of salesLocales()) {
    await page.goto(`/sales?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getSalesMessage(locale, 'title'), exact: true })).toBeVisible();
  }
});

test('route /sales displays the fiscal notice for other markets in every supported locale', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['sales'], false, true, 'PT');
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  for (const locale of salesLocales()) {
    await page.goto(`/sales?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getSalesMessage(locale, 'title'), exact: true })).toBeVisible();
    await expect(page.locator('.fiscal-market-notice')).toHaveText(getSalesMessage(locale, 'fiscalMarketNotice'));
  }
});

test('route /sales records a partial return and an administrator approves its refund', async ({ page }) => {
  await signInWithOpenSession(page, ['admin']);
  await page.goto('/sales');
  await page.getByRole('button', { name: 'Adicionar', exact: true }).click();
  await page.getByLabel('Valor (BRL)').fill('18,90');
  await page.getByRole('button', { name: 'Adicionar pagamento' }).click();
  await page.getByRole('button', { name: 'Concluir venda' }).click();

  const history = page.getByRole('region', { name: 'Histórico de vendas' });
  const startReturn = history.getByRole('button', { name: 'Devolver itens' });
  await expect(startReturn).toBeEnabled();
  await startReturn.click();
  await page.getByLabel('Quantidade (un)').fill('1');
  await page.getByLabel('Aprovado para revenda').fill('1');
  await page.getByLabel('Motivo da devolução').fill('Produto fechado devolvido');
  await page.getByLabel('Reembolso solicitado (BRL)').fill('18,90');
  await page.getByRole('button', { name: 'Registrar devolução' }).click();
  await expect(history).toContainText('Aguardando aprovação do reembolso');

  await page.getByRole('button', { name: /Aprovar reembolso/ }).click();
  await expect(history).toContainText('Devolução registrada.');
  await expect(history).toContainText('18,90');
});
