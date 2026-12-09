import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { expect, test } from '@playwright/test';

const docsCss = readFileSync(resolve(process.cwd(), '../docs/assets/docs.css'), 'utf8');
const docsJs = resolve(process.cwd(), '../docs/assets/docs.js');

test('documentation theme follows the system and supports saved light and dark choices', async ({ page }) => {
  await page.emulateMedia({ colorScheme: 'dark' });
  await page.goto('/');
  await page.addStyleTag({ content: docsCss });
  await page.evaluate(() => {
    const controls = document.createElement('nav');
    controls.className = 'docs-controls';
    controls.innerHTML = '<label for="docs-theme">Theme</label><select id="docs-theme"><option value="system">System</option><option value="light">Light</option><option value="dark">Dark</option></select>';
    document.body.prepend(controls);
  });
  await page.addScriptTag({ path: docsJs });

  const theme = page.getByLabel('Theme');
  await expect(theme).toHaveValue('system');
  await expect.poll(() => page.locator('body').evaluate((body) => getComputedStyle(body).backgroundColor)).toBe('rgb(23, 18, 22)');

  await theme.selectOption('light');
  await expect.poll(() => page.locator('body').evaluate((body) => getComputedStyle(body).backgroundColor)).toBe('rgb(255, 250, 250)');
  await expect.poll(() => page.evaluate(() => localStorage.getItem('pure-erp.docs-theme'))).toBe('light');

  await theme.selectOption('dark');
  await expect.poll(() => page.locator('body').evaluate((body) => getComputedStyle(body).backgroundColor)).toBe('rgb(23, 18, 22)');
  await expect.poll(() => page.evaluate(() => localStorage.getItem('pure-erp.docs-theme'))).toBe('dark');
});
