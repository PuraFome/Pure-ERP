import { mkdir } from 'node:fs/promises';
import { resolve } from 'node:path';
import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { supportedInterfaceLocales } from '../src/app/locale-translations';
import { getCashSessionMessage } from '../src/app/cash/cash-session-translations';
import { getSalesMessage } from '../src/app/sales/sales-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

test('captures the sales screen in every locale and theme', async ({ page }) => {
  test.setTimeout(180_000);
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin']);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();

  await page.goto('/cash');
  await page.getByLabel(`${getCashSessionMessage('pt-BR', 'openingFloat')} (BRL)`).fill('100,00');
  await page.getByRole('button', { name: getCashSessionMessage('pt-BR', 'openSession') }).click();
  for (const locale of supportedInterfaceLocales) {
    await mkdir(resolve(process.cwd(), `../docs/screenshots/${locale}`), { recursive: true });
    for (const theme of ['light', 'dark'] as const) {
      await page.evaluate(value => localStorage.setItem('pure-erp.theme', value), theme);
      await page.goto(`/sales?locale=${locale}`);
      await expect(page.locator('html')).toHaveClass(new RegExp(`theme-${theme}`));
      await expect(page.getByRole('heading', { name: getSalesMessage(locale, 'title'), exact: true })).toBeVisible();
      await expect(page.getByText('CAF-001')).toBeVisible({ timeout: 15_000 });
      await page.screenshot({ path: resolve(process.cwd(), `../docs/screenshots/${locale}/sales-${theme}.png`), fullPage: true });
    }
  }
});
