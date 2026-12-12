import { create, toJson } from '@bufbuild/protobuf';
import { expect, test, type Page } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import {
  CatalogRequestSchema,
  CatalogRequestStatus,
} from '../src/app/gen/stock/v1/catalog_pb';
import {
  AnonymizeCatalogRequestPersonalDataResponseSchema,
  CorrectCatalogRequestPersonalDataResponseSchema,
  ExportCatalogRequestsForPrivacyResponseSchema,
} from '../src/app/gen/stock/v1/privacy_pb';
import { getPrivacyRightsMessage, privacyRightsLocales } from '../src/app/settings/privacy-rights-translations';
import { mockIdentityApi, testCredentials } from './identity-api';

const caseId = '33333333-3333-4333-8333-333333333333';
const requestId = '44444444-4444-4444-8444-444444444444';

async function signIn(page: Page, roles: string[] = ['admin']): Promise<void> {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, roles, false, true);
  await page.goto('/');
  await page.getByLabel('E-mail').fill(testCredentials.email);
  await page.getByLabel('Senha').fill(testCredentials.password);
  await page.getByRole('button', { name: 'Continuar' }).click();
  await page.getByRole('button', { name: 'loja-demo' }).click();
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();
}

async function mockPrivacyRightsApi(page: Page): Promise<void> {
  const now = new Date().toISOString();
  let currentCase: Record<string, unknown> = {
    id: caseId,
    rightType: 'PRIVACY_RIGHT_TYPE_ACCESS',
    status: 'PRIVACY_CASE_STATUS_RECEIVED',
    receivedAt: now,
    identityVerifiedBy: '',
    createdBy: '11111111-1111-4111-8111-111111111111',
    updatedAt: now,
  };
  let customerName = 'Pessoa de Teste';
  let contact = 'titular@example.test';
  let personalDataExpired = false;

  await page.route('**/stock.v1.PrivacyService/*', async route => {
    const method = new URL(route.request().url()).pathname.split('/').at(-1);
    const body = route.request().postDataJSON() as Record<string, unknown>;
    const fulfill = (response: unknown) => route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify(response),
    });

    switch (method) {
      case 'ListPrivacyCases':
        return fulfill({ privacyCases: [currentCase] });
      case 'CreatePrivacyCase':
        currentCase = {
          id: caseId,
          rightType: body.rightType,
          status: 'PRIVACY_CASE_STATUS_RECEIVED',
          receivedAt: now,
          identityVerifiedBy: '',
          createdBy: '11111111-1111-4111-8111-111111111111',
          updatedAt: now,
        };
        return fulfill({ privacyCase: currentCase });
      case 'UpdatePrivacyCase': {
        currentCase = {
          ...currentCase,
          status: body.status,
          ...(body.identityVerified === true ? {
            identityVerifiedAt: now,
            identityVerifiedBy: '11111111-1111-4111-8111-111111111111',
          } : {}),
          updatedAt: now,
        };
        return fulfill({ privacyCase: currentCase });
      }
      case 'SearchCatalogRequestsForPrivacy': {
        const requests = body.contact === contact && !personalDataExpired ? [create(CatalogRequestSchema, {
          id: requestId,
          productId: 'product-1',
          productName: 'Café',
          quantity: 2n,
          customerName,
          contact,
          status: CatalogRequestStatus.NEW,
          noticeVersion: 'v1',
          createdAt: { seconds: BigInt(Math.floor(Date.now() / 1000)), nanos: 0 },
          personalDataExpired: false,
        })] : [];
        return fulfill({ requests: requests.map(item => toJson(CatalogRequestSchema, item)) });
      }
      case 'ExportCatalogRequestsForPrivacy':
        return fulfill(toJson(ExportCatalogRequestsForPrivacyResponseSchema, create(ExportCatalogRequestsForPrivacyResponseSchema, {
          jsonContent: new TextEncoder().encode(JSON.stringify([{ id: requestId, customerName, contact }])),
          filename: 'privacy-export.json',
        })));
      case 'CorrectCatalogRequestPersonalData':
        customerName = String(body.customerName);
        contact = String(body.contact);
        return fulfill(toJson(CorrectCatalogRequestPersonalDataResponseSchema, create(CorrectCatalogRequestPersonalDataResponseSchema, {
          request: create(CatalogRequestSchema, {
            id: requestId, productId: 'product-1', productName: 'Café', quantity: 2n,
            customerName, contact, status: CatalogRequestStatus.NEW, noticeVersion: 'v1', personalDataExpired: false,
          }),
        })));
      case 'AnonymizeCatalogRequestPersonalData':
        personalDataExpired = true;
        customerName = '';
        contact = '';
        return fulfill(toJson(AnonymizeCatalogRequestPersonalDataResponseSchema, create(AnonymizeCatalogRequestPersonalDataResponseSchema, {
          request: create(CatalogRequestSchema, {
            id: requestId, productId: 'product-1', productName: 'Café', quantity: 2n,
            customerName, contact, status: CatalogRequestStatus.NEW, noticeVersion: 'v1', personalDataExpired: true,
          }),
        })));
      default:
        return route.fulfill({ status: 404, contentType: 'application/json', body: JSON.stringify({ code: 'not_found' }) });
    }
  });
}

test('administrator verifies a protocol and exports, corrects, and erases catalog request data', async ({ page }) => {
  await signIn(page);
  await mockPrivacyRightsApi(page);
  await page.goto('/settings/privacy/rights');
  await expect(page.getByRole('heading', { name: 'Direitos de titulares' })).toBeVisible();
  await expect(page.getByRole('heading', { name: `Protocolo: ${caseId}` })).toBeVisible();
  await page.getByRole('button', { name: 'Registrar verificação' }).click();
  await expect(page.getByText('Identidade verificada pelo responsável', { exact: true })).toBeVisible();

  await page.getByLabel('Contato informado').fill(' titular@example.test ');
  await page.getByRole('button', { name: 'Buscar', exact: true }).click();
  await expect(page.locator('.sr-only[role="status"]')).toContainText('Nenhuma solicitação correspondente.');

  await page.getByLabel('Contato informado').fill('titular@example.test');
  await page.getByRole('button', { name: 'Buscar', exact: true }).click();
  await expect(page.getByText('Café', { exact: true })).toBeVisible();
  await page.getByRole('checkbox').check();

  const downloadPromise = page.waitForEvent('download');
  await page.getByRole('button', { name: 'Exportar dados' }).click();
  expect((await downloadPromise).suggestedFilename()).toBe('privacy-export.json');

  await page.getByLabel('Corrigir nome').fill('Pessoa Atualizada');
  await page.getByLabel('Corrigir contato').fill('novo@example.test');
  await page.getByRole('button', { name: 'Aplicar correção' }).click();
  await expect(page.getByText('novo@example.test')).toBeVisible();

  page.once('dialog', dialog => dialog.accept());
  await page.getByRole('button', { name: 'Anonimizar dados' }).click();
  await expect(page.locator('.request-copy')).toContainText('Contato: —');

  await page.getByRole('button', { name: 'Encaminhar ao controlador' }).click();
  await page.getByRole('button', { name: 'Iniciar atendimento' }).click();
  await page.getByRole('button', { name: 'Concluir pedido' }).click();
  await expect(page.getByText('Operação concluída.', { exact: true })).toBeVisible();
});

test('privacy rights route labels are available in all supported locales', async ({ page }) => {
  await signIn(page);
  await mockPrivacyRightsApi(page);
  for (const locale of privacyRightsLocales()) {
    await page.goto(`/settings/privacy/rights?locale=${locale}`);
    await expect(page.getByRole('heading', { name: getPrivacyRightsMessage(locale, 'title'), exact: true })).toBeVisible();
    await expect(page.getByRole('button', { name: getPrivacyRightsMessage(locale, 'createCase') })).toBeVisible();
  }
  await page.goto('/settings/privacy/rights?locale=invalid-locale');
  await expect(page.getByRole('heading', { name: 'Direitos de titulares', exact: true })).toBeVisible();
});

test('sales role cannot access privacy rights cases', async ({ page }) => {
  await signIn(page, ['sales']);
  await page.goto('/settings/privacy/rights');
  await expect(page.getByText('Somente administradores podem atender pedidos de titulares.')).toBeVisible();
});
