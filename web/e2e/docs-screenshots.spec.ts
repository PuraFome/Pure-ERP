import { mkdir } from 'node:fs/promises';
import { resolve } from 'node:path';
import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { getCashRegisterMessage } from '../src/app/cash/cash-register-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

test('captures the documented catalog and inventory screens', async ({ page }) => {
  await mkdir(resolve(process.cwd(), '../docs/screenshots'), { recursive: true });
  await page.addInitScript(() => localStorage.setItem('pure-erp.theme', 'light'));
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin']);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();

  for (const [route, heading, filename] of [
    ['/catalog/categories', 'Categorias', 'categories.png'],
    ['/catalog/products', 'Produtos', 'products.png'],
    ['/inventory', 'Estoque', 'inventory.png'],
    ['/settings/cash-registers', getCashRegisterMessage('pt-BR', 'title'), 'cash-registers.png'],
  ]) {
    await page.goto(route);
    await expect(page.getByRole('heading', { name: heading, exact: true })).toBeVisible();
    await page.screenshot({ path: resolve(process.cwd(), `../docs/screenshots/${filename}`), fullPage: true });
  }
});
