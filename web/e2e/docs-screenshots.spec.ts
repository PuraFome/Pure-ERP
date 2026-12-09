import { mkdir } from 'node:fs/promises';
import { resolve } from 'node:path';
import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { getCashRegisterMessage } from '../src/app/cash/cash-register-translations';
import { getCashSessionMessage } from '../src/app/cash/cash-session-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

test('captures all documented screens after their data loads', async ({ page }) => {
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
    ['/cash', getCashSessionMessage('pt-BR', 'title'), 'cash-session.png'],
  ]) {
    await page.goto(route);
    await expect(page.getByRole('heading', { name: heading, exact: true })).toBeVisible();
    if (route === '/catalog/categories') await expect(page.getByText('Bebidas', { exact: true })).toBeVisible();
    if (route === '/catalog/products') await expect(page.getByText('SKU: CAF-001', { exact: true })).toBeVisible();
    if (route === '/inventory') await expect(page.getByTestId('select-product-1')).toBeVisible();
    if (route === '/settings/cash-registers') await expect(page.getByText('CX-01', { exact: true })).toBeVisible();
    if (route === '/cash') {
      await expect(page.getByRole('button', { name: getCashSessionMessage('pt-BR', 'openSession') })).toBeVisible();
      await page.getByLabel(`${getCashSessionMessage('pt-BR', 'openingFloat')} (BRL)`).fill('100,00');
      await page.getByRole('button', { name: getCashSessionMessage('pt-BR', 'openSession') }).click();
      await expect(page.getByRole('heading', { name: 'Caixa principal · CX-01' })).toBeVisible();
    }
    await page.screenshot({ path: resolve(process.cwd(), `../docs/screenshots/${filename}`), fullPage: true });
  }
});
