import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { create, toJson } from '@bufbuild/protobuf';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { GetDailySummaryResponseSchema } from '../src/app/gen/stock/v1/reports_pb';
import { mockIdentityApi, testCredentials } from './identity-api';
import { getAccountShellMessage } from '../src/app/auth/account-shell-translations';
import { supportedInterfaceLocales } from '../src/app/locale-translations';

const authenticatedRoutes = [
  '/catalog/categories',
  '/catalog/products',
  '/inventory',
  '/cash',
  '/settings/cash-registers',
  '/sales',
  '/fiscal-demo',
  '/reports',
  '/settings/access',
  '/settings/fiscal-profile',
  '/settings/privacy',
  '/settings/privacy/rights',
  '/catalog/requests',
];

async function signIn(page: Page): Promise<void> {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin'], false, true);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();
}

test('keyboard users can skip the global navigation to the main content', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.TOTP_REQUIRED);

  for (const locale of supportedInterfaceLocales) {
    await page.goto(locale === 'pt-BR' ? '/' : `/?locale=${locale}`);
    const skipLink = page.getByRole('link', {
      name: getAccountShellMessage(locale, 'skipToContent'),
      exact: true,
    });
    await page.keyboard.press('Tab');
    await expect(skipLink).toBeFocused();
    if (locale === 'pt-BR') {
      await page.keyboard.press('Enter');
      await expect(page.locator('#main-content')).toBeFocused();
    }
  }
});

test('keyboard reaches and names visible controls on authenticated routes', async ({ page }) => {
  test.setTimeout(900_000);
  await signIn(page);

  for (const locale of supportedInterfaceLocales) {
    for (const route of authenticatedRoutes) {
      await page.goto(`${route}?locale=${locale}`);
      await expect(page.locator('#main-content')).toBeVisible();
      const skipLink = page.getByRole('link', {
        name: getAccountShellMessage(locale, 'skipToContent'),
        exact: true,
      });
      await page.keyboard.press('Tab');
      await expect(skipLink).toBeFocused();
      await page.keyboard.press('Enter');
      await expect(page.locator('#main-content')).toBeFocused();

      const controls = page.locator(
        'a[href]:visible:not(.skip-link), button:not([disabled]):visible, input:not([disabled]):not([type="hidden"]):visible, select:not([disabled]):visible, textarea:not([disabled]):visible, [tabindex="0"]:visible:not(.skip-link)',
      );
      const expectedControls = await controls.evaluateAll((elements) =>
        elements.map((element, index) => {
          const auditId = String(index);
          element.setAttribute('data-keyboard-audit-id', auditId);

          const ariaLabel = element.getAttribute('aria-label')?.trim();
          if (ariaLabel) return { auditId, accessibleName: ariaLabel };

          const labelledBy = element.getAttribute('aria-labelledby');
          if (labelledBy) {
            const label = labelledBy
              .split(/\s+/)
              .map((id) => document.getElementById(id)?.textContent?.trim())
              .filter(Boolean)
              .join(' ');
            if (label) return { auditId, accessibleName: label };
          }

          const formLabels =
            'labels' in element
              ? Array.from((element as HTMLInputElement).labels ?? [])
                  .map((label) => label.textContent?.trim())
                  .filter(Boolean)
                  .join(' ')
              : '';
          return {
            auditId,
            accessibleName:
              formLabels ||
              element.getAttribute('title')?.trim() ||
              element.textContent?.trim() ||
              '',
          };
        }),
      );
      expect(
        expectedControls.length,
        `${route} (${locale}) should expose operable controls`,
      ).toBeGreaterThan(0);
      for (const [index, control] of expectedControls.entries()) {
        expect(
          control.accessibleName,
          `${route} (${locale}) control ${index + 1} should have an accessible name`,
        ).not.toBe('');
      }

      const reachedControls = new Set<string>();
      const maxTabs = Math.max(expectedControls.length * 3, 80);
      for (
        let attempt = 0;
        attempt < maxTabs && reachedControls.size < expectedControls.length;
        attempt += 1
      ) {
        await page.keyboard.press('Tab');
        const auditId = await page.evaluate(() =>
          document.activeElement?.getAttribute('data-keyboard-audit-id'),
        );
        if (auditId !== null) reachedControls.add(auditId);
      }

      expect(
        [...reachedControls].sort(),
        `${route} (${locale}) should reach every visible operable control by keyboard`,
      ).toEqual(expectedControls.map((control) => control.auditId).sort());
    }
  }
});

async function scan(
  page: Page,
  route: string,
  locale: string,
  theme: 'light' | 'dark' | 'system-dark',
  viewport?: { width: number; height: number },
): Promise<void> {
  if (viewport) await page.setViewportSize(viewport);
  if (theme === 'system-dark') await page.emulateMedia({ colorScheme: 'dark' });
  await page.goto(`${route}?locale=${locale}`);
  await page.evaluate(
    (mode) => localStorage.setItem('pure-erp.theme', mode),
    theme === 'system-dark' ? 'system' : theme,
  );
  await page.reload();
  await expect(page.locator('h1').first()).toBeVisible();
  await page.waitForLoadState('networkidle');

  const results = await new AxeBuilder({ page })
    .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22a', 'wcag22aa'])
    .analyze();

  expect(
    results.violations,
    `${route} (${locale}, ${theme}): ${results.violations.map((item) => `${item.id}: ${item.help}`).join('; ')}`,
  ).toEqual([]);
}

test('main authenticated routes pass WCAG 2.2 A/AA scans in light pt-BR and dark en-GB', async ({
  page,
}) => {
  test.setTimeout(180_000);
  await signIn(page);

  for (const route of authenticatedRoutes) {
    await scan(page, route, 'pt-BR', 'light');
    await scan(page, route, 'en-GB', 'dark');
  }
});

test('reports pass WCAG 2.2 A/AA scans on desktop and mobile viewports', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin']);
  await page.route('**/api/stock.v1.ReportsService/GetDailySummary', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify(
        toJson(
          GetDailySummaryResponseSchema,
          create(GetDailySummaryResponseSchema, {
            currencyCode: 'BRL',
            currencyScale: 2,
            grossMinor: 12345n,
            refundedMinor: 2345n,
            netMinor: 10000n,
            completedSaleCount: 3n,
            payments: [{ method: 'pix', amountMinor: 10000n }],
            openCashSessionCount: 1n,
            lowStockCount: 1n,
            lowStockProducts: [
              { productId: 'p-1', sku: 'CAF-1', name: 'Café', balance: 1n, threshold: 2n },
            ],
          }),
        ),
      ),
    }),
  );
  await signIn(page);

  await scan(page, '/reports', 'pt-BR', 'light', { width: 390, height: 844 });
  expect(await page.locator('body').evaluate((element) => element.scrollWidth)).toBeLessThanOrEqual(
    390,
  );
  await scan(page, '/reports', 'en-GB', 'dark', { width: 1280, height: 800 });
});

test('inventory passes WCAG 2.2 A/AA with the system dark theme preference', async ({ page }) => {
  await signIn(page);
  await scan(page, '/inventory', 'en-GB', 'system-dark');
  await expect(page.locator('html')).not.toHaveClass(/theme-dark|theme-light/);
});

test('public catalogue passes WCAG 2.2 A/AA scans in both locales and themes', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED);
  await page.route('**/api/public/catalog/loja-demo', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        slug: 'loja-demo',
        currency: 'BRL',
        products: [
          {
            id: 'published-1',
            name: 'Café',
            description: 'Torra média',
            category: 'Bebidas',
            price: '18.90',
            available: true,
          },
        ],
      }),
    }),
  );

  for (const [locale, theme] of [
    ['pt-BR', 'light'],
    ['en-GB', 'dark'],
  ] as const) {
    await scan(page, '/store/loja-demo', locale, theme);
  }
});

test('critical inventory, sales, and public catalogue flows reflow at the supported viewport matrix', async ({
  page,
}) => {
  await signIn(page);
  const publicPage = await page.context().newPage();
  await mockIdentityApi(publicPage, AuthenticationStep.AUTHENTICATED);
  await publicPage.route('**/api/stock.v1.IdentityService/GetCurrentIdentity', (route) =>
    route.fulfill({
      status: 401,
      contentType: 'application/json',
      body: JSON.stringify({ code: 'unauthenticated', message: 'unauthenticated' }),
    }),
  );
  await publicPage.route('**/api/public/catalog/loja-demo', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        slug: 'loja-demo',
        currency: 'BRL',
        products: [
          {
            id: 'published-1',
            name: 'Café',
            description: 'Torra média',
            category: 'Bebidas',
            price: '18.90',
            available: true,
          },
        ],
      }),
    }),
  );

  const viewports = [
    { width: 390, height: 844 },
    { width: 768, height: 1024 },
    { width: 1440, height: 900 },
    // 640 CSS px approximates a 1280 px viewport at 200% zoom and WCAG reflow.
    { width: 640, height: 450 },
  ];

  for (const viewport of viewports) {
    await page.setViewportSize(viewport);
    await publicPage.setViewportSize(viewport);

    await page.goto('/inventory');
    await expect(page.getByRole('heading', { name: 'Estoque' })).toBeVisible();
    await expect(page.getByTestId('select-product-1')).toBeVisible();
    await expect(page.getByTestId('record-movement')).toBeVisible();
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
      `inventory at ${viewport.width}px`,
    ).toBe(true);

    await page.goto('/sales');
    await expect(page.getByRole('heading', { name: 'Vendas', exact: true })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Adicionar', exact: true })).toBeVisible();
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
      `sales at ${viewport.width}px`,
    ).toBe(true);

    await publicPage.goto('/store/loja-demo');
    await expect(publicPage.getByRole('heading', { name: 'Catálogo' })).toBeVisible();
    await expect(publicPage.getByRole('heading', { name: 'Café' })).toBeVisible();
    expect(
      await publicPage.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
      `public catalogue at ${viewport.width}px`,
    ).toBe(true);
  }
  await publicPage.close();
});
