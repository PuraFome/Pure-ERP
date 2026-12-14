import { expect, test } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { getTermsAcceptanceMessage } from '../src/app/auth/terms-acceptance-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

test('signs in, reviews the tenant locale terms, and accepts them', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin'], false, false, 'BR', 'pilot-v1');
  await page.goto('/?locale=en-GB');
  await page.locator('input[name=email]').fill(testCredentials.email);
  await page.locator('input[name=password]').fill(testCredentials.password);
  await page.locator('button[type=submit]').click();
  await page.getByRole('button', { name: 'loja-demo' }).click();

  await expect(page.getByRole('heading', { name: getTermsAcceptanceMessage('en-GB', 'intro') })).toBeVisible();
  await expect(page.locator('.terms-metadata dd').nth(1)).toHaveText('pt-BR');
  const accept = page.getByRole('button', { name: 'Accept and continue' });
  await expect(accept).toBeDisabled();
  await page.getByRole('checkbox', { name: 'I confirm that I have read and accept this document.' }).check();
  await accept.click();
  await expect(page.getByRole('heading', { name: 'Welcome to Pure ERP' })).toBeVisible();
});

test('submits a public catalog request', async ({ page }) => {
  let received: Record<string, unknown> | undefined;
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED);
  await page.route('**/api/stock.v1.IdentityService/GetCurrentIdentity', route => route.fulfill({
    status: 401, contentType: 'application/json', body: JSON.stringify({ code: 'unauthenticated', message: 'unauthenticated' }),
  }));
  await page.route('**/api/public/catalog/loja-demo', route => route.fulfill({
    status: 200, contentType: 'application/json', body: JSON.stringify({
      slug: 'loja-demo', currency: 'BRL',
      privacyNotice: { controllerName: 'Loja Demo', privacyContact: 'privacy@example.test', noticeUrl: 'https://example.test/privacy', noticeVersion: 'v1', requestEnabled: true },
      products: [{ id: 'p1', name: 'Café', description: '', price: '18.90', available: false }],
    }),
  }));
  await page.route('**/api/public/catalog/loja-demo/requests', async route => {
    received = route.request().postDataJSON() as Record<string, unknown>;
    await route.fulfill({ status: 201, contentType: 'application/json', body: '{}' });
  });
  await page.goto('/store/loja-demo');
  await page.getByRole('button', { name: 'Solicitar produto' }).click();
  await page.getByLabel('Seu nome').fill('Joana');
  await page.getByLabel('Como podemos entrar em contato?').fill('joana@example.test');
  await page.getByLabel('Quantidade desejada').fill('2');
  await page.getByRole('button', { name: 'Enviar solicitação' }).click();
  await expect(page.getByRole('status')).toContainText('Recebemos sua solicitação para análise.');
  expect(received).toMatchObject({ productId: 'p1', quantity: 2, customerName: 'Joana', contact: 'joana@example.test', noticeVersion: 'v1' });
});

test('records a sale and shows a non-fiscal receipt', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['sales'], false, true);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await page.getByRole('link', { name: 'Vendas' }).click();
  await expect(page.getByRole('heading', { name: 'Vendas', exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'Adicionar', exact: true }).click();
  await page.getByLabel('Quantidade (un)').fill('1');
  await page.getByLabel('Valor (BRL)').fill('18,90');
  await page.getByRole('button', { name: 'Adicionar pagamento' }).click();
  await page.getByRole('button', { name: 'Concluir venda' }).click();
  await expect(page.locator('.receipt-note')).toHaveText('Comprovante não fiscal');
  await expect(page.locator('.sale-result')).toContainText('18,90');
});
