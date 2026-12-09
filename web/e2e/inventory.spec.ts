import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { getInventoryMessage } from '../src/app/inventory/inventory-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

async function signIn(page: import('@playwright/test').Page, roles: string[] = ['stock']): Promise<void> {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, roles);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();
}

test('route /inventory records a receipt and remains legible across themes', async ({ page }) => {
  await signIn(page);
  await page.getByRole('link', { name: 'Estoque' }).click();
  await expect(page).toHaveURL(/\/inventory$/);
  await expect(page.getByRole('heading', { name: 'Estoque' })).toBeVisible();
  await expect(page.getByTestId('select-product-1')).toContainText('CAF-001');
  await expect(page.getByText('3', { exact: true })).toBeVisible();

  for (const [theme, className] of [['system', ''], ['light', 'theme-light'], ['dark', 'theme-dark']]) {
    await page.evaluate(mode => localStorage.setItem('pure-erp.theme', mode), theme);
    await page.reload();
    if (theme === 'system') await expect(page.locator('html')).not.toHaveClass(/theme-dark|theme-light/);
    else await expect(page.locator('html')).toHaveClass(new RegExp(className));
    const titleColor = await page.getByRole('heading', { name: 'Estoque' }).evaluate(el => getComputedStyle(el).color);
    const surfaceColor = await page.locator('.stock-row').evaluate(el => getComputedStyle(el).backgroundColor);
    expect(titleColor).not.toBe(surfaceColor);
    await expect(page.getByRole('button', { name: 'Registrar movimento' })).toBeVisible();
  }

  await page.getByLabel('Quantidade').fill('4');
  await page.getByLabel('Motivo').fill('Reposição semanal');
  await page.getByLabel('Referência do documento (opcional)').fill('NF-42');
  await page.getByTestId('record-movement').click();
  await expect(page.getByText('+4', { exact: true })).toBeVisible();
  await expect(page.getByText('Reposição semanal')).toBeVisible();
  await expect(page.locator('.stock-balance strong')).toHaveText('7');
  await page.getByTestId('reconcile-stock').click();
  await expect(page.getByRole('status')).toHaveText('Nenhuma divergência encontrada.');
});

test('route /inventory is read-only for sales and labels render in every locale', async ({ page }) => {
  await signIn(page, ['sales']);
  for (const locale of ['pt-BR','bg-BG','hr-HR','cs-CZ','da-DK','nl-NL','en-GB','et-EE','fi-FI','fr-FR','de-DE','el-GR','hu-HU','ga-IE','it-IT','lv-LV','lt-LT','mt-MT','pl-PL','pt-PT','ro-RO','sk-SK','sl-SI','es-ES','sv-SE']) {
    await page.goto(`/inventory?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getInventoryMessage(locale, 'title'), exact: true })).toBeVisible();
    await expect(page.getByTestId('record-movement')).toHaveCount(0);
  }
});
