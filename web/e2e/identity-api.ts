import { create, toJson } from '@bufbuild/protobuf';
import type { Page, Route } from '@playwright/test';
import {
  AuthenticationStep,
  CheckResponseSchema,
  CompleteTOTPResponseSchema,
  GetCurrentIdentityResponseSchema,
  LoginResponseSchema,
  LogoutResponseSchema,
  SelectTenantResponseSchema,
} from '../src/app/gen/stock/v1/health_pb';

const identity = {
  userId: '11111111-1111-4111-8111-111111111111',
  tenantId: '22222222-2222-4222-8222-222222222222',
  roleCodes: ['admin'],
};

export async function mockIdentityApi(page: Page, selectStep: AuthenticationStep): Promise<void> {
  let currentIdentityCalls = 0;
  await page.route('**/api/csrf', (route) => route.fulfill({ status: 204 }));
  await page.route('**/api/stock.v1.**', async (route: Route) => {
    const method = new URL(route.request().url()).pathname.split('/').at(-1);
    if (method === 'GetCurrentIdentity' && currentIdentityCalls++ === 0) {
      await route.fulfill({
        status: 401,
        contentType: 'application/json',
        body: JSON.stringify({ code: 'unauthenticated', message: 'unauthenticated' }),
      });
      return;
    }

    const reply = (() => {
      switch (method) {
        case 'Check':
          return [CheckResponseSchema, { status: 'healthy' }];
        case 'Login':
          return [LoginResponseSchema, { tenantChoices: [{ tenantId: identity.tenantId, slug: 'loja-demo' }] }];
        case 'SelectTenant':
          return [SelectTenantResponseSchema, { nextStep: selectStep, totpSecret: selectStep === AuthenticationStep.TOTP_SETUP_REQUIRED ? 'ABCD1234' : '' }];
        case 'CompleteTOTP':
          return [CompleteTOTPResponseSchema, {}];
        case 'GetCurrentIdentity':
          return [GetCurrentIdentityResponseSchema, identity];
        case 'Logout':
          return [LogoutResponseSchema, {}];
        default:
          return undefined;
      }
    })();
    if (!reply) {
      await route.fulfill({ status: 404, contentType: 'application/json', body: JSON.stringify({ code: 'not_found' }) });
      return;
    }

    const [schema, value] = reply as [typeof CheckResponseSchema, Record<string, unknown>];
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify(toJson(schema, create(schema, value))),
    });
  });
}

export const testCredentials = { email: 'admin@example.com', password: 'a-secure-password', totp: '123456' };
