import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { mockIdentityApi, testCredentials } from './identity-api';

test('route /catalog/categories creates and edits categories in every theme', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['stock']);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();

  await page.getByRole('link', { name: 'Categorias' }).click();
  await expect(page).toHaveURL(/\/catalog\/categories$/);
  await expect(page.getByRole('heading', { name: 'Categorias' })).toBeVisible();
  await expect(page.getByText('Bebidas', { exact: true })).toBeVisible();

  for (const [theme, className] of [['system', ''], ['light', 'theme-light'], ['dark', 'theme-dark']]) {
    await page.evaluate(mode => localStorage.setItem('pure-erp.theme', mode), theme);
    await page.reload();
    if (theme === 'system') await expect(page.locator('html')).not.toHaveClass(/theme-dark|theme-light/);
    else await expect(page.locator('html')).toHaveClass(new RegExp(className));
    await expect(page.getByRole('heading', { name: 'Categorias' })).toBeVisible();
    const textColor = await page.getByRole('heading', { name: 'Categorias' }).evaluate(el => getComputedStyle(el).color);
    const surfaceColor = await page.locator('.catalog-page').evaluate(el => getComputedStyle(el).backgroundColor);
    expect(textColor).not.toBe(surfaceColor);
  }

  await page.getByLabel('Nome da categoria').fill('Lanches');
  await page.getByRole('button', { name: 'Salvar categoria' }).click();
  await expect(page.getByText('Lanches', { exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'Editar Bebidas' }).click();
  await page.getByLabel('Nome da categoria').fill('Bebidas frias');
  await page.getByRole('button', { name: 'Salvar alterações' }).click();
  await expect(page.getByText('Bebidas frias', { exact: true })).toBeVisible();
});

test('sales can view categories but cannot change them', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['sales']);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await page.getByRole('link', { name: 'Categorias' }).click();
  await expect(page.getByText('Bebidas', { exact: true })).toBeVisible();
  await expect(page.getByTestId('new-category')).toHaveCount(0);
});
