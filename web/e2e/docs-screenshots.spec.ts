import { mkdir } from 'node:fs/promises';
import { resolve } from 'node:path';
import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { getCashRegisterMessage } from '../src/app/cash/cash-register-translations';
import { getCashSessionMessage } from '../src/app/cash/cash-session-translations';
import { getSalesMessage } from '../src/app/sales/sales-translations';
import { getFiscalDemoMessage } from '../src/app/fiscal-demo/fiscal-demo-translations';
import { supportedInterfaceLocales } from '../src/app/locale-translations';
import { getPublicCatalogCopy } from '../src/app/public-catalog/public-catalog-translations';
import { capturePageScreenshot } from './capture-screenshot';
import { mockIdentityApi, testCredentials } from './identity-api';

test('captures all documented screens after their data loads', async ({ page }) => {
  test.setTimeout(360_000);
  await mkdir(resolve(process.cwd(), '../docs/screenshots'), { recursive: true });
  await page.addInitScript(() => {
    if (!localStorage.getItem('pure-erp.theme')) localStorage.setItem('pure-erp.theme', 'light');
  });
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin']);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();

  if (process.env.DOCS_CAPTURE_ALL_LOCALES === '1') {
    let sessionOpened = false;
    for (const locale of supportedInterfaceLocales) {
      await mkdir(resolve(process.cwd(), `../docs/screenshots/${locale}`), { recursive: true });
      for (const theme of ['light', 'dark'] as const) {
        await page.evaluate((value) => localStorage.setItem('pure-erp.theme', value), theme);
        for (const [route, filename] of [
          ['/catalog/categories', 'categories'], ['/catalog/products', 'products'],
          ['/inventory', 'inventory'], ['/settings/cash-registers', 'cash-registers'],
          ['/cash', 'cash-session'], ['/sales', 'sales'],
          ['/fiscal-demo', 'fiscal-demo'],
        ] as const) {
          await page.goto(`${route}?locale=${locale}`);
          await expect(page.locator('html')).toHaveClass(new RegExp(`theme-${theme}`));
          await expect(page.locator('h1').first()).toBeVisible();
          if (route === '/catalog/categories') await expect(page.getByText('Bebidas', { exact: true })).toBeVisible();
          if (route === '/catalog/products') await expect(page.getByText('SKU: CAF-001', { exact: true })).toBeVisible();
          if (route === '/inventory') await expect(page.getByTestId('select-product-1')).toBeVisible();
          if (route === '/settings/cash-registers') await expect(page.getByText('CX-01', { exact: true })).toBeVisible();
          if (route === '/cash' && !sessionOpened) {
            await page.getByLabel(`${getCashSessionMessage(locale, 'openingFloat')} (BRL)`).fill('100,00');
            await page.getByRole('button', { name: getCashSessionMessage(locale, 'openSession') }).click();
            sessionOpened = true;
          }
          if (route === '/cash') await expect(page.getByRole('heading', { name: /CX-01/ })).toBeVisible();
          if (route === '/sales') {
            await expect(page.getByRole('heading', { name: getSalesMessage(locale, 'title'), exact: true })).toBeVisible();
            await expect(page.getByText('CAF-001')).toBeVisible();
          }
          if (route === '/fiscal-demo') {
            await expect(page.getByRole('heading', { name: getFiscalDemoMessage(locale, 'title'), exact: true })).toBeVisible();
            await expect(page.getByRole('note')).toContainText(getFiscalDemoMessage(locale, 'warningTitle'));
          }
          await capturePageScreenshot(page, resolve(process.cwd(), `../docs/screenshots/${locale}/${filename}-${theme}.png`));
        }
      }
    }
    return;
  }

  for (const [route, heading, filename] of [
    ['/catalog/categories', 'Categorias', 'categories.png'],
    ['/catalog/products', 'Produtos', 'products.png'],
    ['/inventory', 'Estoque', 'inventory.png'],
    ['/settings/cash-registers', getCashRegisterMessage('pt-BR', 'title'), 'cash-registers.png'],
    ['/cash', getCashSessionMessage('pt-BR', 'title'), 'cash-session.png'],
    ['/sales', getSalesMessage('pt-BR', 'title'), 'sales.png'],
    ['/fiscal-demo', getFiscalDemoMessage('pt-BR', 'title'), 'fiscal-demo.png'],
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
    if (route === '/sales') await expect(page.getByText('CAF-001')).toBeVisible();
    if (route === '/fiscal-demo') await expect(page.getByRole('note')).toContainText(getFiscalDemoMessage('pt-BR', 'warningTitle'));
    await capturePageScreenshot(page, resolve(process.cwd(), `../docs/screenshots/${filename}`));
  }

  for (const theme of ['light', 'dark'] as const) {
    await page.evaluate(value => localStorage.setItem('pure-erp.theme', value), theme);
    await page.goto('/sales?locale=pt-BR');
    await expect(page.locator('html')).toHaveClass(new RegExp(`theme-${theme}`));
    await expect(page.getByRole('heading', { name: getSalesMessage('pt-BR', 'title'), exact: true })).toBeVisible();
    await expect(page.getByText('CAF-001')).toBeVisible();
    await capturePageScreenshot(page, resolve(process.cwd(), `../docs/screenshots/pt-BR/sales-${theme}.png`));
  }
});

test('captures the cash session in every locale and theme', async ({ page }) => {
  test.setTimeout(180_000);
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin'], false, true);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await page.goto('/cash');
  for (const locale of supportedInterfaceLocales) {
    await mkdir(resolve(process.cwd(), `../docs/screenshots/${locale}`), { recursive: true });
    for (const theme of ['light', 'dark'] as const) {
      await page.evaluate(value => localStorage.setItem('pure-erp.theme', value), theme);
      await page.goto(`/cash?locale=${locale}`);
      await expect(page.locator('html')).toHaveClass(new RegExp(`theme-${theme}`));
      await expect(page.getByRole('heading', { name: /CX-01/ })).toBeVisible({ timeout: 15_000 });
      await capturePageScreenshot(page, resolve(process.cwd(), `../docs/screenshots/${locale}/cash-session-${theme}.png`));
    }
  }
});

test('captures the public catalogue in every locale and theme', async ({ page }) => {
  test.setTimeout(180_000);
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED);
  await page.route('**/api/stock.v1.IdentityService/GetCurrentIdentity', route => route.fulfill({
    status: 401, contentType: 'application/json', body: JSON.stringify({ code: 'unauthenticated', message: 'unauthenticated' }),
  }));
  await page.route('**/api/public/catalog/loja-demo', route => route.fulfill({
    status: 200, contentType: 'application/json', body: JSON.stringify({ slug: 'loja-demo', currency: 'BRL', products: [
      { id: 'published-1', name: 'Café', description: 'Torra média', category: 'Bebidas', price: '18.90', available: true },
      { id: 'published-2', name: 'Chá', description: '', price: '8.00', available: false },
    ] }),
  }));
  for (const locale of supportedInterfaceLocales) {
    await mkdir(resolve(process.cwd(), `../docs/screenshots/${locale}`), { recursive: true });
    for (const theme of ['light', 'dark'] as const) {
      await page.goto(`/store/loja-demo?locale=${locale}`);
      await page.evaluate(value => localStorage.setItem('pure-erp.theme', value), theme);
      await page.reload();
      await expect(page.locator('html')).toHaveClass(new RegExp(`theme-${theme}`));
      await expect(page.getByRole('heading', { name: getPublicCatalogCopy(locale).title })).toBeVisible();
      await expect(page.getByRole('heading', { name: 'Café' })).toBeVisible();
      await capturePageScreenshot(page, resolve(process.cwd(), `../docs/screenshots/${locale}/public-catalog-${theme}.png`));
    }
  }
});
