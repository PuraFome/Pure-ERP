import { expect, test } from '@playwright/test';
import { create, toJson } from '@bufbuild/protobuf';
import { AuthenticationStep, AcceptInvitationResponseSchema } from '../src/app/gen/stock/v1/health_pb';
import { getAccountMessage } from '../src/app/auth/account-translations';
import { reportsLocales } from '../src/app/reports/reports-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

async function signInAsAdmin(page: import('@playwright/test').Page): Promise<void> {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, ['admin']);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();
}

test('administrator invites a sales user from access settings', async ({ page }) => {
  let invitation: Record<string, unknown> | undefined;
  await signInAsAdmin(page);
  await page.route('**/api/stock.v1.IdentityService/CreateInvitation', async route => {
    invitation = route.request().postDataJSON() as Record<string, unknown>;
    await route.fulfill({ status: 200, contentType: 'application/json', body: '{}' });
  });
  await page.getByRole('link', { name: 'Acessos' }).click();
  await expect(page).toHaveURL(/\/settings\/access$/);
  await expect(page.getByRole('heading', { name: 'Convidar pessoa' })).toBeVisible();
  await page.getByLabel('E-mail').fill('seller@example.test');
  await page.getByLabel('Perfil').click();
  await page.getByRole('option', { name: 'Vendas' }).click();
  await page.getByRole('button', { name: 'Enviar convite' }).click();
  await expect(page.getByRole('status')).toContainText('Convite enviado.');
  expect(invitation).toMatchObject({ email: 'seller@example.test', roleCode: 'sales' });
});

test('invited user accepts the email link and can request a password reset', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED);
  let accepted: Record<string, unknown> | undefined;
  await page.route('**/api/stock.v1.IdentityService/AcceptInvitation', async route => {
    accepted = route.request().postDataJSON() as Record<string, unknown>;
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify(toJson(AcceptInvitationResponseSchema, create(AcceptInvitationResponseSchema, { accountExists: false }))),
    });
  });
  await page.goto('/invite/22222222-2222-4222-8222-222222222222?token=invite-token');
  await page.getByLabel('Nome').fill('Seller Example');
  await page.getByLabel('Senha').fill('a secure invitation password');
  await page.getByRole('button', { name: 'Aceitar convite' }).click();
  await expect(page.getByRole('status')).toContainText('Convite aceito.');
  expect(accepted).toMatchObject({ tenantId: '22222222-2222-4222-8222-222222222222', token: 'invite-token', name: 'Seller Example' });

  await page.goto('/reset-password');
  await page.getByLabel('E-mail').fill('seller@example.test');
  await page.getByRole('button', { name: 'Enviar link' }).click();
  await expect(page.getByRole('status')).toContainText('Se a conta puder ser recuperada');
});

test('password reset link accepts a new password', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED);
  let reset: Record<string, unknown> | undefined;
  await page.route('**/api/stock.v1.IdentityService/ResetPassword', async route => {
    reset = route.request().postDataJSON() as Record<string, unknown>;
    await route.fulfill({ status: 200, contentType: 'application/json', body: '{}' });
  });
  await page.goto('/reset-password?token=reset-token');
  await page.getByLabel('Nova senha').fill('another strong password');
  await page.getByRole('button', { name: 'Salvar senha' }).click();
  await expect(page.getByRole('status')).toContainText('Senha atualizada.');
  expect(reset).toMatchObject({ token: 'reset-token', password: 'another strong password' });
});

test('account access headings are translated in every supported locale', async ({ page }) => {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED);
  for (const locale of reportsLocales()) {
    await page.goto(`/invite/22222222-2222-4222-8222-222222222222?locale=${locale}&token=invalid`);
    await expect(page.getByRole('heading', { name: getAccountMessage(locale, 'inviteTitle'), exact: true })).toBeVisible();
    await page.goto(`/reset-password?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getAccountMessage(locale, 'recoveryTitle'), exact: true })).toBeVisible();
  }
});
