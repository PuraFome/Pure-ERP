import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { getInterfaceMessage, interfaceLocaleOptions } from '../src/app/locale-translations';
import { getProductMessage } from '../src/app/catalog/product-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

function message(locale: string, id: string): string {
  const value = getInterfaceMessage(locale, id);
  if (!value) throw new Error(`Missing ${locale} message ${id}`);
  return value.replaceAll('{$PH}', 'Bebidas');
}

function actionMessage(locale: string, id: string, name: string): string {
  const value = getInterfaceMessage(locale, id);
  if (!value) throw new Error(`Missing ${locale} message ${id}`);
  return value.replaceAll('{$PH}', name);
}

for (const locale of interfaceLocaleOptions()) {
  test(`routes and category actions are translated and visible in ${locale.code} across all themes`, async ({ page }) => {
    test.setTimeout(60_000);
    await mockIdentityApi(page, AuthenticationStep.TOTP_SETUP_REQUIRED, ['admin']);
    await page.goto(`/?locale=${locale.code}`);

    await expect(page.getByRole('heading', { name: message(locale.code, '5447278449369717562') })).toBeVisible();
    await page.getByLabel(message(locale.code, '1890300073702152532')).fill(testCredentials.email);
    await page.getByLabel(message(locale.code, '150555469217751648')).fill(testCredentials.password);
    await page.getByRole('button', { name: message(locale.code, '9221473411956413346') }).click();
    await expect(page.getByRole('heading', { name: message(locale.code, '1317858169357035246') })).toBeVisible();
    await page.getByRole('button', { name: 'loja-demo' }).click();
    await expect(page.getByRole('heading', { name: message(locale.code, '5500050187728393458') })).toBeVisible();
    await page.getByLabel(message(locale.code, '2068111122453773471')).fill(testCredentials.totp);
    await page.getByRole('button', { name: message(locale.code, '1070047325038462123') }).click();
    await expect(page.getByRole('heading', { name: message(locale.code, '2134962510488427591') })).toBeVisible();

    await page.getByRole('link', { name: message(locale.code, '6201089368133165687') }).click();
    await expect(page).toHaveURL(/\/catalog\/categories/);
    await expect(page.getByRole('heading', { name: message(locale.code, '6201089368133165687') })).toBeVisible();
    await expect(page.getByText('Bebidas', { exact: true })).toBeVisible();

    await expect(page.getByRole('combobox', { name: message(locale.code, '2473708249335920209') })).toBeVisible();
    for (const [theme, className] of [
      ['system', ''],
      ['light', 'theme-light'],
      ['dark', 'theme-dark'],
    ]) {
      await page.evaluate(mode => localStorage.setItem('pure-erp.theme', mode), theme);
      await page.reload();
      if (theme === 'system') await expect(page.locator('html')).not.toHaveClass(/theme-light|theme-dark/);
      else await expect(page.locator('html')).toHaveClass(new RegExp(className));
      await expect(page.getByRole('heading', { name: message(locale.code, '6201089368133165687') })).toBeVisible();
      const contrast = await page.locator('.catalog-page').evaluate(element => {
        const style = getComputedStyle(element);
        return style.color !== style.backgroundColor;
      });
      expect(contrast).toBe(true);
    }

    await page.locator('input[name="categoryName"]').fill(`Demo ${locale.code}`);
    await page.getByRole('button', { name: message(locale.code, '7157919404078365985') }).click();
    await expect(page.getByText(`Demo ${locale.code}`, { exact: true })).toBeVisible();
    await page.getByTestId('edit-cat-1').click();
    await expect(page.locator('input[name="categoryName"]')).toHaveValue('Bebidas');
    await page.locator('input[name="categoryName"]').fill('Bebidas frias');
    await page.getByRole('button', { name: message(locale.code, '3342869446480915530') }).click();
    await expect(page.locator('[data-category-id="cat-1"] strong')).toHaveText('Bebidas frias');
    await page.locator('[data-category-id="cat-1"] button').last().click();
    await expect(page.getByText(message(locale.code, '914991782064799311'), { exact: true })).toBeVisible();

    await page.getByRole('link', { name: getProductMessage(locale.code, 'title') }).click();
    await expect(page).toHaveURL(/\/catalog\/products/);
    await expect(page.getByRole('heading', { name: getProductMessage(locale.code, 'title'), exact: true })).toBeVisible();
    await expect(page.getByLabel(getProductMessage(locale.code, 'search'))).toBeVisible();
    await expect(page.getByText('Café', { exact: true })).toBeVisible();
    const productContrast = await page.locator('.products-page').evaluate(element => {
      const style = getComputedStyle(element);
      return style.color !== style.backgroundColor;
    });
    expect(productContrast).toBe(true);
    const productRow = page.locator('[data-product-id="product-1"]');
    await productRow.getByRole('button', { name: actionMessage(locale.code, '6966758020830507755', 'Café') }).click();
    await expect(productRow.locator('.status-pill')).toHaveText(message(locale.code, '914991782064799311'));
    await productRow.getByRole('button', { name: actionMessage(locale.code, '1607968336176762725', 'Café') }).click();
    await expect(productRow.locator('.status-pill')).toHaveCount(0);
  });
}
