import { create, toJson } from '@bufbuild/protobuf';
import type { Page, Route } from '@playwright/test';
import {
  AuthenticationStep,
  AcceptTermsDocumentResponseSchema,
  GetCurrentTermsDocumentResponseSchema,
  CheckResponseSchema,
  CompleteTOTPResponseSchema,
  AcceptInvitationResponseSchema,
  CreateInvitationResponseSchema,
  GetCurrentIdentityResponseSchema,
  LoginResponseSchema,
  LogoutResponseSchema,
  RequestPasswordResetResponseSchema,
  ResetPasswordResponseSchema,
  SelectTenantResponseSchema,
} from '../src/app/gen/stock/v1/health_pb';
import {
  CreateCategoryResponseSchema,
  CreateProductResponseSchema,
  DeactivateProductResponseSchema,
  GetProductResponseSchema,
  ListCategoriesResponseSchema,
  ListProductsResponseSchema,
  SetProductPriceResponseSchema,
  UpdateCategoryResponseSchema,
  UpdateProductResponseSchema,
  CatalogRequestStatus,
  ListCatalogRequestsResponseSchema,
  UpdateCatalogRequestResponseSchema,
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
import {
  ApproveSaleReturnRefundResponseSchema,
  CompleteSaleResponseSchema,
  CompleteSaleReturnResponseSchema,
  ListSalesResponseSchema,
  SaleItemSchema,
  SalePaymentSchema,
  SaleReturnItemSchema,
  SaleReturnSchema,
  SaleSchema,
} from '../src/app/gen/stock/v1/sales_pb';
import { MoneySchema } from '../src/app/gen/google/type/money_pb';
import { GetFiscalProfileResponseSchema, UpdateFiscalProfileResponseSchema } from '../src/app/gen/stock/v1/fiscal_profile_pb';
import { GetPrivacySettingsResponseSchema, UpdatePrivacySettingsResponseSchema } from '../src/app/gen/stock/v1/privacy_pb';

const identity = {
  userId: '11111111-1111-4111-8111-111111111111',
  tenantId: '22222222-2222-4222-8222-222222222222',
  roleCodes: ['admin'] as string[],
  currencyCode: 'BRL',
  defaultLocale: 'pt-BR',
  countryCode: 'BR',
};

export async function mockIdentityApi(page: Page, selectStep: AuthenticationStep, roleCodes: string[] = ['admin'], seedPendingCashRequest = false, seedOpenCashSession = false, countryCode = 'BR', termsVersion = ''): Promise<void> {
  identity.roleCodes = roleCodes;
  identity.countryCode = countryCode;
  identity.activeTermsVersion = termsVersion;
  let acceptedTermsVersion = '';
  let currentIdentityCalls = 0;
  const categories = [{ id: 'cat-1', name: 'Bebidas', active: true }];
  const products = [{
    id: 'product-1', sku: 'CAF-001', barcode: '7891234567890', name: 'Café', description: 'Café torrado', contentLocale: 'pt-BR',
    categoryId: 'cat-1', salePrice: { currencyCode: 'BRL', units: 18n, nanos: 900000000 }, unit: 'un',
    lowStockThreshold: 2n, imageUrl: '', active: true,
    publicVisible: false,
  }];
  const stockItems = [{ product: products[0], physicalBalance: 3n, lowStock: false }];
  const movements: Record<string, unknown>[] = [];
  const cashRegisters = [{ id: 'register-1', code: 'CX-01', name: 'Caixa principal', active: true }];
  let cashSession: Record<string, unknown> | undefined;
  const cashRequests: Record<string, unknown>[] = [];
  const fiscalProfile: Record<string, unknown> = {
    companyName: 'Loja Demo', taxId: '', stateRegistration: '', taxRegime: '', addressStreet: '', addressNumber: '',
    addressComplement: '', addressDistrict: '', addressCity: '', municipalityCode: '', postalCode: '', state: '', nfceSeries: '',
  };
  let privacySettings: Record<string, unknown> = {
    controllerName: '', privacyContact: '', noticeUrl: '', noticeVersion: '', requestRetentionDays: 90,
  };
  const catalogRequests: Record<string, unknown>[] = [];
  const sales: ReturnType<typeof create<typeof SaleSchema>>[] = [];
  const saleReturns: ReturnType<typeof create<typeof SaleReturnSchema>>[] = [];
  if (seedOpenCashSession || seedPendingCashRequest) {
    cashSession = { id: 'session-1', registerId: 'register-1', registerCode: 'CX-01', registerName: 'Caixa principal',
      openedBy: identity.userId, openingFloat: 10000n, expectedCash: 10000n,
      openedAt: { seconds: BigInt(Math.floor(Date.now() / 1000)), nanos: 0 } };
  }
  if (seedPendingCashRequest) {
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
          return [GetCurrentIdentityResponseSchema, { ...identity, acceptedTermsVersion }];
        case 'GetCurrentTermsDocument':
          {
            const request = route.request().postDataJSON() as { locale?: string };
          return [GetCurrentTermsDocumentResponseSchema, {
            version: termsVersion, locale: request.locale ?? identity.defaultLocale, content: '# Termos de demonstração\n\nTexto fictício para teste.',
            sha256: 'a'.repeat(64), accepted: acceptedTermsVersion === termsVersion,
          }];
          }
        case 'AcceptTermsDocument':
          acceptedTermsVersion = termsVersion;
          return [AcceptTermsDocumentResponseSchema, {
            accepted: true, version: termsVersion, locale: identity.defaultLocale, sha256: 'a'.repeat(64),
          }];
        case 'Logout':
          return [LogoutResponseSchema, {}];
        case 'CreateInvitation':
          return [CreateInvitationResponseSchema, {}];
        case 'AcceptInvitation':
          return [AcceptInvitationResponseSchema, { accountExists: false }];
        case 'RequestPasswordReset':
          return [RequestPasswordResetResponseSchema, {}];
        case 'ResetPassword':
          return [ResetPasswordResponseSchema, {}];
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
              && (!query || product.name.toLocaleLowerCase().startsWith(query) || product.sku.toLocaleLowerCase().startsWith(query) || product.barcode.toLocaleLowerCase().startsWith(query))
            && (!body.categoryId || product.categoryId === body.categoryId));
          return [ListProductsResponseSchema, { products: visible, totalCount: BigInt(visible.length) }];
        }
        case 'GetProduct': {
          const body = route.request().postDataJSON() as { id: string };
          const product = products.find(item => item.id === body.id);
          return product ? [GetProductResponseSchema, { product }] : undefined;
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
        case 'GetFiscalProfile':
          return [GetFiscalProfileResponseSchema, { profile: fiscalProfile }];
        case 'UpdateFiscalProfile': {
          const body = route.request().postDataJSON() as { profile: Record<string, unknown> };
          Object.assign(fiscalProfile, body.profile);
          return [UpdateFiscalProfileResponseSchema, { profile: fiscalProfile }];
        }
        case 'GetPrivacySettings':
          return [GetPrivacySettingsResponseSchema, { settings: privacySettings }];
        case 'UpdatePrivacySettings': {
          const body = route.request().postDataJSON() as { settings: Record<string, unknown> };
          privacySettings = body.settings;
          return [UpdatePrivacySettingsResponseSchema, { settings: privacySettings }];
        }
        case 'ListCatalogRequests':
          return [ListCatalogRequestsResponseSchema, { requests: catalogRequests }];
        case 'UpdateCatalogRequest': {
          const body = route.request().postDataJSON() as { id: string; status: number };
          const request = catalogRequests.find(item => item.id === body.id);
          if (!request) return undefined;
          request.status = body.status === CatalogRequestStatus.IN_PROGRESS ? 'CATALOG_REQUEST_STATUS_IN_PROGRESS'
            : body.status === CatalogRequestStatus.CLOSED ? 'CATALOG_REQUEST_STATUS_CLOSED' : 'CATALOG_REQUEST_STATUS_CANCELED';
          return [UpdateCatalogRequestResponseSchema, { request }];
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
        case 'CompleteSale': {
          const body = route.request().postDataJSON() as {
            sessionId: string; idempotencyKey: string;
            items: { productId: string; quantity: string; confirmedUnitPrice?: { currencyCode: string; units: string; nanos: number } }[];
            payments: { method: string; amountMinor: string }[];
          };
          const saleItems = body.items.map(item => {
            const product = products.find(value => value.id === item.productId);
            const unitPrice = item.confirmedUnitPrice;
            const minor = BigInt(unitPrice?.units ?? '0') * 100n + BigInt(Math.trunc((unitPrice?.nanos ?? 0) / 10_000_000));
            const quantity = BigInt(item.quantity);
            return create(SaleItemSchema, {
              productId: item.productId, sku: product?.sku ?? '', productName: product?.name ?? '', quantity,
              unitPrice: create(MoneySchema, { currencyCode: unitPrice?.currencyCode ?? 'BRL', units: BigInt(unitPrice?.units ?? '0'), nanos: unitPrice?.nanos ?? 0 }),
              lineTotalMinor: minor * quantity,
            });
          });
          const salePayments = body.payments.map(payment => create(SalePaymentSchema, { method: payment.method, amountMinor: BigInt(payment.amountMinor) }));
          const totalMinor = saleItems.reduce((sum, item) => sum + item.lineTotalMinor, 0n);
          const sale = create(SaleSchema, {
            id: 'sale-1', sessionId: body.sessionId, status: 'completed', fiscalStatus: 'not_required',
            currencyCode: 'BRL', currencyScale: 2, totalMinor, items: saleItems, payments: salePayments,
            idempotencyKey: body.idempotencyKey, actorUserId: identity.userId,
            createdAt: { seconds: BigInt(Math.floor(Date.now() / 1000)), nanos: 0 },
          });
          sales.unshift(sale);
          return [CompleteSaleResponseSchema, { sale, replayed: false }];
        }
        case 'ListSales':
          return [ListSalesResponseSchema, { sales: sales.slice(0, 50), totalCount: BigInt(sales.length) }];
        case 'CompleteSaleReturn': {
          const body = route.request().postDataJSON() as {
            saleId: string; sessionId: string; reason: string; requestedRefundMinor: string;
            items: { productId: string; quantityReturned: string; quantityRestockable: string }[];
          };
          const sale = sales.find(item => item.id === body.saleId);
          if (!sale) return undefined;
          const items = body.items.flatMap(input => {
            const item = sale.items.find(value => value.productId === input.productId);
            if (!item) return [];
            const returned = BigInt(input.quantityReturned);
            const restockable = BigInt(input.quantityRestockable);
            item.quantityReturned += returned;
            return [create(SaleReturnItemSchema, {
              productId: item.productId, sku: item.sku, productName: item.productName,
              quantityReturned: returned, quantityRestockable: restockable, quantityDiscarded: returned - restockable,
            })];
          });
          const saleReturn = create(SaleReturnSchema, {
            id: `return-${saleReturns.length + 1}`, saleId: sale.id, sessionId: body.sessionId,
            status: BigInt(body.requestedRefundMinor) > 0n ? 'refund_pending' : 'completed', reason: body.reason,
            items, refundAmountMinor: 0n, refundMethod: '', actorUserId: identity.userId,
            requestedRefundMinor: BigInt(body.requestedRefundMinor),
            createdAt: { seconds: BigInt(Math.floor(Date.now() / 1000)), nanos: 0 },
          });
          sale.returns.push(saleReturn);
          saleReturns.push(saleReturn);
          return [CompleteSaleReturnResponseSchema, { saleReturn, replayed: false }];
        }
        case 'ApproveSaleReturnRefund': {
          const body = route.request().postDataJSON() as { saleReturnId: string; amountMinor: string; method: string };
          const saleReturn = saleReturns.find(item => item.id === body.saleReturnId);
          const sale = sales.find(item => item.id === saleReturn?.saleId);
          if (!saleReturn || !sale) return undefined;
          saleReturn.status = 'refunded';
          saleReturn.refundAmountMinor = BigInt(body.amountMinor);
          saleReturn.refundMethod = body.method;
          sale.totalRefundedMinor += BigInt(body.amountMinor);
          return [ApproveSaleReturnRefundResponseSchema, { saleReturn }];
        }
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
