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
import {
  CreateCategoryResponseSchema,
  CreateProductResponseSchema,
  DeactivateProductResponseSchema,
  ListCategoriesResponseSchema,
  ListProductsResponseSchema,
  SetProductPriceResponseSchema,
  UpdateCategoryResponseSchema,
  UpdateProductResponseSchema,
} from '../src/app/gen/stock/v1/catalog_pb';
import {
  ListMovementsResponseSchema,
  ListStockResponseSchema,
  ReconcileStockResponseSchema,
  RecordMovementResponseSchema,
} from '../src/app/gen/stock/v1/inventory_pb';
import {
  CreateCashRegisterResponseSchema,
  ListCashRegistersResponseSchema,
  UpdateCashRegisterResponseSchema,
} from '../src/app/gen/stock/v1/cash_register_pb';
import {
  CashMovementKind,
  CloseCashSessionResponseSchema,
  GetActiveCashSessionResponseSchema,
  OpenCashSessionResponseSchema,
  RecordCashMovementResponseSchema,
  RequestCashMovementResponseSchema,
  ListCashMovementRequestsResponseSchema,
  DecideCashMovementRequestResponseSchema,
} from '../src/app/gen/stock/v1/cash_session_pb';

const identity = {
  userId: '11111111-1111-4111-8111-111111111111',
  tenantId: '22222222-2222-4222-8222-222222222222',
  roleCodes: ['admin'] as string[],
  currencyCode: 'BRL',
  defaultLocale: 'pt-BR',
};

export async function mockIdentityApi(page: Page, selectStep: AuthenticationStep, roleCodes: string[] = ['admin'], seedPendingCashRequest = false): Promise<void> {
  identity.roleCodes = roleCodes;
  let currentIdentityCalls = 0;
  const categories = [{ id: 'cat-1', name: 'Bebidas', active: true }];
  const products = [{
    id: 'product-1', sku: 'CAF-001', name: 'Café', description: 'Café torrado', contentLocale: 'pt-BR',
    categoryId: 'cat-1', salePrice: { currencyCode: 'BRL', units: 18n, nanos: 900000000 }, unit: 'un',
    lowStockThreshold: 2n, imageUrl: '', active: true,
  }];
  const stockItems = [{ product: products[0], physicalBalance: 3n, lowStock: false }];
  const movements: Record<string, unknown>[] = [];
  const cashRegisters = [{ id: 'register-1', code: 'CX-01', name: 'Caixa principal', active: true }];
  let cashSession: Record<string, unknown> | undefined;
  const cashRequests: Record<string, unknown>[] = [];
  if (seedPendingCashRequest) {
    cashSession = { id: 'session-1', registerId: 'register-1', registerCode: 'CX-01', registerName: 'Caixa principal',
      openedBy: identity.userId, openingFloat: 10000n, expectedCash: 10000n,
      openedAt: { seconds: BigInt(Math.floor(Date.now() / 1000)), nanos: 0 } };
    cashRequests.push({ id: 'request-1', sessionId: 'session-1', kind: CashMovementKind.SUPPLY,
      amount: 500n, reason: 'Troco adicional', requestedBy: 'seller-1', status: 'pending',
      createdAt: { seconds: BigInt(Math.floor(Date.now() / 1000)), nanos: 0 } });
  }
  const normalizeProduct = (base: (typeof products)[number], body: Record<string, unknown>) => {
    const rawPrice = body.salePrice as { currencyCode: string; units: string | number | bigint; nanos: number } | undefined;
    return {
      ...base,
      ...body,
      lowStockThreshold: body.lowStockThreshold === undefined ? undefined : BigInt(String(body.lowStockThreshold)),
      ...(rawPrice ? { salePrice: { ...rawPrice, units: BigInt(String(rawPrice.units)) } } : {}),
    } as (typeof products)[number];
  };
  await page.route('**/api/csrf', (route) => route.fulfill({ status: 204 }));
  await page.route('**/api/uploads/product-images', async (route) => {
    await route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ imageUrl: '/api/uploads/product-images/0123456789abcdef0123456789abcdef.png' }) });
  });
  await page.route('**/api/uploads/product-images/*', async (route) => {
    await route.fulfill({ status: 200, contentType: 'image/png', headers: { 'X-Content-Type-Options': 'nosniff' }, body: Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]) });
  });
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
        case 'ListCategories':
          return [ListCategoriesResponseSchema, { categories }];
        case 'CreateCategory': {
          const body = route.request().postDataJSON() as { name: string };
          const category = { id: `cat-${categories.length + 1}`, name: body.name, active: true };
          categories.push(category);
          return [CreateCategoryResponseSchema, { category }];
        }
        case 'UpdateCategory': {
          const body = route.request().postDataJSON() as { id: string; name: string; active: boolean };
          const index = categories.findIndex((category) => category.id === body.id);
          if (index >= 0) categories[index] = { ...categories[index], name: body.name || categories[index].name, active: body.active ?? false };
          return [UpdateCategoryResponseSchema, { category: categories[index] }];
        }
        case 'ListProducts': {
          const body = route.request().postDataJSON() as { searchQuery?: string; categoryId?: string; includeInactive?: boolean };
          const query = (body.searchQuery ?? '').toLocaleLowerCase();
          const visible = products.filter(product => (body.includeInactive || product.active)
            && (!query || product.name.toLocaleLowerCase().startsWith(query) || product.sku.toLocaleLowerCase().startsWith(query))
            && (!body.categoryId || product.categoryId === body.categoryId));
          return [ListProductsResponseSchema, { products: visible, totalCount: BigInt(visible.length) }];
        }
        case 'CreateProduct': {
          const body = route.request().postDataJSON() as Record<string, unknown>;
          const product = { ...normalizeProduct(products[0], body), id: `product-${products.length + 1}`, active: true };
          products.push(product);
          return [CreateProductResponseSchema, { product }];
        }
        case 'UpdateProduct': {
          const body = route.request().postDataJSON() as { id: string } & Record<string, unknown>;
          const index = products.findIndex(product => product.id === body.id);
          if (index < 0) return undefined;
          products[index] = normalizeProduct(products[index], body);
          return [UpdateProductResponseSchema, { product: products[index] }];
        }
        case 'SetProductPrice': {
          const body = route.request().postDataJSON() as { id: string; salePrice: (typeof products)[number]['salePrice'] };
          const index = products.findIndex(product => product.id === body.id);
          if (index < 0) return undefined;
          products[index] = { ...products[index], salePrice: body.salePrice };
          return [SetProductPriceResponseSchema, { product: products[index] }];
        }
        case 'DeactivateProduct': {
          const body = route.request().postDataJSON() as { id: string };
          const index = products.findIndex(product => product.id === body.id);
          if (index < 0) return undefined;
          products[index] = { ...products[index], active: false };
          return [DeactivateProductResponseSchema, { product: products[index] }];
        }
        case 'ListStock':
          return [ListStockResponseSchema, { items: stockItems, totalCount: BigInt(stockItems.length) }];
        case 'ListMovements':
          return [ListMovementsResponseSchema, { movements: [...movements].reverse(), totalCount: BigInt(movements.length) }];
        case 'ReconcileStock':
          return [ReconcileStockResponseSchema, { discrepancies: [], checkedAt: { seconds: BigInt(Math.floor(Date.now() / 1000)), nanos: 0 } }];
        case 'RecordMovement': {
          const body = route.request().postDataJSON() as Record<string, unknown>;
          const index = stockItems.findIndex(item => item.product.id === body.productId);
          if (index < 0) return undefined;
          const quantity = BigInt(String(body.quantity ?? '0'));
          const counted = body.countedQuantity === undefined ? undefined : BigInt(String(body.countedQuantity));
          const delta = counted === undefined ? quantity : counted - stockItems[index].physicalBalance;
          stockItems[index] = { ...stockItems[index], physicalBalance: stockItems[index].physicalBalance + delta, lowStock: false };
          const movement = {
            id: `movement-${movements.length + 1}`, productId: String(body.productId), productName: stockItems[index].product.name,
            sku: stockItems[index].product.sku, kind: Number(body.kind), quantityDelta: delta,
            ...(counted === undefined ? {} : { countedQuantity: counted }), reason: String(body.reason),
            sourceReference: String(body.sourceReference ?? ''), idempotencyKey: String(body.idempotencyKey),
            actorUserId: identity.userId, createdAt: { seconds: BigInt(Math.floor(Date.now() / 1000)), nanos: 0 },
          };
          movements.push(movement);
          return [RecordMovementResponseSchema, { movement, newBalance: stockItems[index].physicalBalance, replayed: false }];
        }
        case 'ListCashRegisters': {
          const body = route.request().postDataJSON() as { includeInactive?: boolean };
          return [ListCashRegistersResponseSchema, { registers: cashRegisters.filter(register => body.includeInactive || register.active) }];
        }
        case 'CreateCashRegister': {
          const body = route.request().postDataJSON() as { code: string; name: string };
          const register = { id: `register-${cashRegisters.length + 1}`, code: body.code.toUpperCase(), name: body.name, active: true };
          cashRegisters.push(register);
          return [CreateCashRegisterResponseSchema, { register }];
        }
        case 'UpdateCashRegister': {
          const body = route.request().postDataJSON() as { id: string; name: string; active: boolean };
          const index = cashRegisters.findIndex(register => register.id === body.id);
          if (index < 0) return undefined;
          cashRegisters[index] = { ...cashRegisters[index], name: body.name, active: body.active };
          return [UpdateCashRegisterResponseSchema, { register: cashRegisters[index] }];
        }
        case 'GetActiveCashSession':
          return [GetActiveCashSessionResponseSchema, { session: cashSession }];
        case 'OpenCashSession': {
          const body = route.request().postDataJSON() as { registerId: string; openingFloat: string };
          const register = cashRegisters.find(item => item.id === body.registerId);
          if (!register || cashSession) return undefined;
          cashSession = {
            id: 'session-1', registerId: register.id, registerCode: register.code, registerName: register.name,
            openedBy: identity.userId, openingFloat: BigInt(body.openingFloat), expectedCash: BigInt(body.openingFloat),
            openedAt: { seconds: BigInt(Math.floor(Date.now() / 1000)), nanos: 0 }, countedCash: 0n, cashDifference: 0n,
          };
          return [OpenCashSessionResponseSchema, { session: cashSession, replayed: false }];
        }
        case 'RecordCashMovement': {
          const body = route.request().postDataJSON() as { sessionId: string; kind: number | string; amount: string };
          if (!cashSession || cashSession.id !== body.sessionId) return undefined;
          const kind = body.kind === CashMovementKind.SUPPLY || body.kind === 'CASH_MOVEMENT_KIND_SUPPLY'
            ? CashMovementKind.SUPPLY : CashMovementKind.WITHDRAWAL;
          const delta = BigInt(body.amount) * (kind === CashMovementKind.SUPPLY ? 1n : -1n);
          cashSession = { ...cashSession, expectedCash: BigInt(String(cashSession.expectedCash)) + delta };
          return [RecordCashMovementResponseSchema, {
            movement: { id: 'cash-movement-1', sessionId: body.sessionId, kind, amount: BigInt(body.amount),
              reason: String((route.request().postDataJSON() as { reason: string }).reason), idempotencyKey: 'movement-key',
              actorUserId: identity.userId, createdAt: { seconds: BigInt(Math.floor(Date.now() / 1000)), nanos: 0 } },
            expectedCash: BigInt(String(cashSession.expectedCash)), replayed: false,
          }];
        }
        case 'RequestCashMovement': {
          const body = route.request().postDataJSON() as { sessionId: string; kind: number | string; amount: string; reason: string };
          if (!cashSession || cashSession.id !== body.sessionId) return undefined;
          const request = { id: `request-${cashRequests.length + 1}`, sessionId: body.sessionId,
            kind: body.kind === CashMovementKind.SUPPLY || body.kind === 'CASH_MOVEMENT_KIND_SUPPLY' ? CashMovementKind.SUPPLY : CashMovementKind.WITHDRAWAL,
            amount: BigInt(body.amount), reason: body.reason, requestedBy: identity.userId, status: 'pending',
            createdAt: { seconds: BigInt(Math.floor(Date.now() / 1000)), nanos: 0 } };
          cashRequests.push(request);
          return [RequestCashMovementResponseSchema, { request, replayed: false }];
        }
        case 'ListCashMovementRequests':
          return [ListCashMovementRequestsResponseSchema, { requests: cashRequests.filter(request => identity.roleCodes.includes('admin') || request.requestedBy === identity.userId) }];
        case 'DecideCashMovementRequest': {
          if (!identity.roleCodes.includes('admin')) return undefined;
          const body = route.request().postDataJSON() as { requestId: string; approve: boolean };
          const request = cashRequests.find(item => item.id === body.requestId);
          if (!request || request.status !== 'pending') return undefined;
          request.status = body.approve ? 'approved' : 'rejected';
          request.decidedBy = identity.userId;
          if (body.approve && cashSession) {
            const delta = BigInt(String(request.amount)) * (request.kind === CashMovementKind.SUPPLY ? 1n : -1n);
            cashSession.expectedCash = BigInt(String(cashSession.expectedCash)) + delta;
          }
          return [DecideCashMovementRequestResponseSchema, { request, replayed: false }];
        }
        case 'CloseCashSession': {
          const body = route.request().postDataJSON() as { sessionId: string; countedCash: string };
          if (!cashSession || cashSession.id !== body.sessionId) return undefined;
          if (cashRequests.some(request => request.sessionId === body.sessionId && request.status === 'pending')) return undefined;
          const countedCash = BigInt(body.countedCash);
          cashSession = { ...cashSession, closedAt: { seconds: BigInt(Math.floor(Date.now() / 1000)), nanos: 0 },
            countedCash, cashDifference: countedCash - BigInt(String(cashSession.expectedCash)) };
          return [CloseCashSessionResponseSchema, { session: cashSession }];
        }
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
