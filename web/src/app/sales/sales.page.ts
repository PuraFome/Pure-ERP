import { Component, ElementRef, inject, signal, ViewChild } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { create } from '@bufbuild/protobuf';
import { RouterLink } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { Code, ConnectError } from '@connectrpc/connect';
import { timestampDate, timestampFromDate } from '@bufbuild/protobuf/wkt';
import { IDENTITY_CLIENT } from '../app';
import { GetCurrentIdentityRequestSchema } from '../gen/stock/v1/health_pb';
import { GetProductRequestSchema, ListProductsRequestSchema, type Product } from '../gen/stock/v1/catalog_pb';
import { ListStockRequestSchema } from '../gen/stock/v1/inventory_pb';
import { ListCashRegistersRequestSchema } from '../gen/stock/v1/cash_register_pb';
import { GetActiveCashSessionRequestSchema } from '../gen/stock/v1/cash_session_pb';
import { ApproveSaleReturnRefundRequestSchema, CompleteSaleRequestSchema, CompleteSaleReturnRequestSchema, ListSalesRequestSchema, SaleItemInputSchema, SalePaymentInputSchema, SaleReturnItemInputSchema, type Sale, type SaleReturn } from '../gen/stock/v1/sales_pb';
import { MoneySchema } from '../gen/google/type/money_pb';
import { getInterfaceMessage } from '../locale-translations';
import { formatMinorUnits, moneyFieldsFromMinorUnits, moneyToMinorUnits, parseMinorUnits } from '../money';
import { CATALOG_CLIENT } from '../catalog/catalog-client';
import { INVENTORY_CLIENT } from '../inventory/inventory-client';
import { CASH_REGISTER_CLIENT } from '../cash/cash-register-client';
import { CASH_SESSION_CLIENT } from '../cash/cash-session-client';
import { SALES_CLIENT } from './sales-client';
import { getSalesMessage } from './sales-translations';

type CartLine = { product: Product; quantity: number; priceMinor: bigint; needsPriceConfirmation: boolean };
type PaymentLine = { method: string; amount: string };
type Receipt = { id: string; status: string; fiscalStatus: string; totalMinor: bigint; items: { name: string; quantity: bigint; lineTotalMinor: bigint }[]; payments: { method: string; amountMinor: bigint }[] };
type DateFilters = { after: string; before: string };

@Component({
  selector: 'app-sales-page',
  standalone: true,
  imports: [FormsModule, MatButtonModule, MatFormFieldModule, MatInputModule, MatSelectModule, RouterLink],
  templateUrl: './sales.page.html',
  styleUrl: './sales.page.scss',
})
export class SalesPage {
  @ViewChild('pageTitle', { static: true }) private pageTitle!: ElementRef<HTMLHeadingElement>;
  private readonly identityClient = inject(IDENTITY_CLIENT);
  private readonly catalogClient = inject(CATALOG_CLIENT);
  private readonly inventoryClient = inject(INVENTORY_CLIENT);
  private readonly registerClient = inject(CASH_REGISTER_CLIENT);
  private readonly sessionClient = inject(CASH_SESSION_CLIENT);
  private readonly salesClient = inject(SALES_CLIENT);
  protected readonly loading = signal(true);
  protected readonly busy = signal(false);
  protected readonly canOperate = signal(false);
  protected readonly canApproveRefund = signal(false);
  protected readonly registers = signal<{ id: string; code: string; name: string; active: boolean }[]>([]);
  protected readonly products = signal<Product[]>([]);
  protected readonly stock = signal(new Map<string, bigint>());
  protected readonly cart = signal<CartLine[]>([]);
  protected readonly invalidQuantityIds = signal(new Set<string>());
  protected readonly payments = signal<PaymentLine[]>([]);
  protected readonly receipt = signal<Receipt | null>(null);
  protected readonly fiscalRequired = signal(false);
  protected readonly countryCode = signal('');
  protected readonly priceNeedsConfirmation = signal(false);
  protected readonly priceConfirmed = signal(false);
  protected readonly loadingProducts = signal(false);
  protected readonly salesHistory = signal<Sale[]>([]);
  protected readonly loadingHistory = signal(false);
  protected readonly selectedReturnSale = signal<Sale | null>(null);
  protected readonly errorMessage = signal('');
  protected readonly locale = signal(this.readLocale());
  protected currency = 'BRL';
  protected selectedRegisterId = '';
  protected sessionId = '';
  protected searchQuery = '';
  protected historySearch = '';
  protected historyDates: DateFilters = { after: '', before: '' };
  protected returnReason = '';
  protected requestedRefund = '';
  protected returnQuantities: Record<string, string> = {};
  protected restockableQuantities: Record<string, string> = {};
  protected currencyScale = 2;
  protected paymentMethod = 'cash';
  protected paymentAmount = '';
  private idempotencyKey = crypto.randomUUID();
  private searchTimer: ReturnType<typeof setTimeout> | undefined;
  private historyTimer: ReturnType<typeof setTimeout> | undefined;
  private returnIdempotencyKey = crypto.randomUUID();

  constructor() { void this.initialize(); }

  protected message(key: Parameters<typeof getSalesMessage>[1]): string { return getSalesMessage(this.locale(), key); }
  protected interfaceMessage(id: string): string { return getInterfaceMessage(this.locale(), id) ?? ''; }
  protected isOpen(): boolean { return !!this.sessionId; }
  protected totalMinor(): bigint { return this.cart().reduce((sum, line) => sum + line.priceMinor * BigInt(line.quantity), 0n); }
  protected lineTotal(line: CartLine): bigint { return line.priceMinor * BigInt(line.quantity); }
  protected paymentAmountValue(payment: PaymentLine): string {
    const minor = parseMinorUnits(payment.amount, this.currency, this.locale());
    return this.formatMoney(minor ?? 0n);
  }
  protected paidMinor(): bigint { return this.payments().reduce((sum, payment) => sum + (parseMinorUnits(payment.amount, this.currency, this.locale()) ?? 0n), 0n); }
  protected available(product: Product): bigint { return this.stock().get(product.id) ?? 0n; }
  protected hasStock(product: Product): boolean { return this.available(product) > 0n; }
  protected formatMoney(minor: bigint): string { return formatMinorUnits(minor, this.currency, this.locale()); }
  protected price(product: Product): bigint { return moneyToMinorUnits(product.salePrice, this.currency, this.locale()) ?? 0n; }

  protected async selectRegister(id: string): Promise<void> {
    this.selectedRegisterId = id;
    await this.loadSession();
    if (this.sessionId) await this.searchProducts();
    else { this.products.set([]); this.stock.set(new Map()); }
  }
  protected searchChanged(value: string): void {
    this.searchQuery = value;
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.searchTimer = setTimeout(() => void this.searchProducts(), 250);
  }

  protected historySearchChanged(value: string): void {
    this.historySearch = value;
    if (this.historyTimer) clearTimeout(this.historyTimer);
    this.historyTimer = setTimeout(() => void this.loadSalesHistory(), 250);
  }

  protected historyDateChanged(field: keyof DateFilters, value: string): void {
    this.historyDates = { ...this.historyDates, [field]: value };
    void this.loadSalesHistory();
  }

  protected startReturn(sale: Sale): void {
    this.selectedReturnSale.set(sale);
    this.returnReason = '';
    this.requestedRefund = '';
    this.returnQuantities = {};
    this.restockableQuantities = {};
    this.returnIdempotencyKey = crypto.randomUUID();
    this.errorMessage.set('');
  }

  protected cancelReturn(): void { this.selectedReturnSale.set(null); }

  protected returnable(item: Sale['items'][number]): bigint {
    return item.quantity > item.quantityReturned ? item.quantity - item.quantityReturned : 0n;
  }

  protected hasReturnableQuantity(item: Sale['items'][number]): boolean { return this.returnable(item) > 0n; }
  protected saleHasReturnableItems(sale: Sale): boolean { return sale.items.some(item => this.hasReturnableQuantity(item)); }
  protected hasRefund(sale: Sale): boolean { return sale.totalRefundedMinor > 0n; }
  protected saleDate(sale: Sale): string { return sale.createdAt ? timestampDate(sale.createdAt).toLocaleString(this.locale()) : ''; }
  protected setReturnQuantity(productId: string, value: string | number): void {
    this.returnQuantities = { ...this.returnQuantities, [productId]: String(value ?? '') };
  }
  protected setRestockableQuantity(productId: string, value: string | number): void {
    this.restockableQuantities = { ...this.restockableQuantities, [productId]: String(value ?? '') };
  }

  protected async submitReturn(): Promise<void> {
    const sale = this.selectedReturnSale();
    if (!sale || !this.sessionId || this.busy()) return;
    const items = sale.items.flatMap(item => {
      const returned = Number(this.returnQuantities[item.productId] ?? 0);
      const restockable = Number(this.restockableQuantities[item.productId] ?? 0);
      if (!Number.isSafeInteger(returned) || !Number.isSafeInteger(restockable) || returned <= 0 || restockable < 0 || restockable > returned || BigInt(returned) > this.returnable(item)) return [];
      return [create(SaleReturnItemInputSchema, { productId: item.productId, quantityReturned: BigInt(returned), quantityRestockable: BigInt(restockable) })];
    });
    const refund = this.requestedRefund.trim() === '' ? 0n : parseMinorUnits(this.requestedRefund, this.currency, this.locale());
    if (items.length === 0 || this.returnReason.trim().length < 3 || refund === undefined || refund < 0n) {
      this.errorMessage.set(this.message('invalidCart'));
      return;
    }
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      await this.salesClient.completeSaleReturn(create(CompleteSaleReturnRequestSchema, {
        saleId: sale.id, sessionId: this.sessionId, idempotencyKey: this.returnIdempotencyKey,
        reason: this.returnReason.trim(), items, requestedRefundMinor: refund,
      }));
      this.selectedReturnSale.set(null);
      this.returnIdempotencyKey = crypto.randomUUID();
      await this.loadSalesHistory();
    } catch {
      this.errorMessage.set(this.message('returnError'));
    } finally {
      this.busy.set(false);
    }
  }

  protected async approveRefund(saleReturn: SaleReturn): Promise<void> {
    if (this.busy() || !this.sessionId || saleReturn.status !== 'refund_pending' || saleReturn.requestedRefundMinor <= 0n) return;
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      await this.salesClient.approveSaleReturnRefund(create(ApproveSaleReturnRefundRequestSchema, {
        saleReturnId: saleReturn.id, sessionId: this.sessionId, amountMinor: saleReturn.requestedRefundMinor,
        method: this.paymentMethod, reference: '',
      }));
      await this.loadSalesHistory();
    } catch {
      this.errorMessage.set(this.message('returnError'));
    } finally {
      this.busy.set(false);
    }
  }

  protected async loadSalesHistory(): Promise<void> {
    this.loadingHistory.set(true);
    try {
      const after = this.dateTimestamp(this.historyDates.after);
      const beforeDate = this.historyDates.before ? new Date(`${this.historyDates.before}T00:00:00Z`) : undefined;
      if (beforeDate) beforeDate.setUTCDate(beforeDate.getUTCDate() + 1);
      const before = beforeDate ? timestampFromDate(beforeDate) : undefined;
      const response = await this.salesClient.listSales(create(ListSalesRequestSchema, {
        searchQuery: this.historySearch.trim(), limit: 50n, offset: 0n, createdAfter: after, createdBefore: before,
      }));
      this.salesHistory.set(response.sales);
    } catch {
      this.errorMessage.set(this.message('error'));
    } finally {
      this.loadingHistory.set(false);
    }
  }

  protected async searchProducts(): Promise<void> {
    this.loadingProducts.set(true);
    try {
      const [catalog, inventory] = await Promise.all([
        this.catalogClient.listProducts(create(ListProductsRequestSchema, { includeInactive: false, limit: 50, offset: 0, searchQuery: this.searchQuery.trim(), categoryId: '' })),
        this.inventoryClient.listStock(create(ListStockRequestSchema, { searchQuery: this.searchQuery.trim(), lowStockOnly: false, limit: 100, offset: 0 })),
      ]);
      const available = new Map(inventory.items.map(item => [item.product?.id ?? '', item.physicalBalance]));
      this.products.set(catalog.products.filter(product => product.active && product.unit === 'un' && product.salePrice?.currencyCode === this.currency && moneyToMinorUnits(product.salePrice, this.currency, this.locale()) !== undefined));
      this.stock.set(available);
    } catch {
      this.errorMessage.set(this.message('error'));
    } finally {
      this.loadingProducts.set(false);
    }
  }

  protected addProduct(product: Product): void {
    if (this.receipt() || this.available(product) <= 0n) return;
    const lines = [...this.cart()];
    const current = lines.find(line => line.product.id === product.id);
    if (current) {
      if (BigInt(current.quantity + 1) > this.available(product)) return;
      current.quantity += 1;
    } else {
      lines.push({ product, quantity: 1, priceMinor: this.price(product), needsPriceConfirmation: false });
    }
    this.cart.set(lines);
    this.payloadChanged();
  }

  protected setQuantity(productId: string, raw: string): void {
    const quantity = Number(raw);
    const line = this.cart().find(item => item.product.id === productId);
    if (!line) return;
    const invalid = !Number.isSafeInteger(quantity) || quantity < 1 || BigInt(quantity) > this.available(line.product);
    this.invalidQuantityIds.update(ids => {
      const next = new Set(ids);
      if (invalid) next.add(productId);
      else next.delete(productId);
      return next;
    });
    if (invalid) return;
    this.cart.update(lines => lines.map(item => item.product.id === productId ? { ...item, quantity } : item));
    this.payloadChanged();
  }

  protected removeProduct(productId: string): void {
    this.cart.update(lines => lines.filter(item => item.product.id !== productId));
    this.invalidQuantityIds.update(ids => { const next = new Set(ids); next.delete(productId); return next; });
    this.payloadChanged();
  }

  protected addPayment(): void {
    const amount = parseMinorUnits(this.paymentAmount, this.currency, this.locale());
    if (amount === undefined || amount <= 0n) { this.errorMessage.set(this.message('invalidCart')); return; }
    this.payments.update(items => [...items, { method: this.paymentMethod, amount: this.paymentAmount.trim() }]);
    this.paymentAmount = '';
    this.errorMessage.set('');
    this.payloadChanged();
  }

  protected removePayment(index: number): void {
    this.payments.update(items => items.filter((_, current) => current !== index));
    this.payloadChanged();
  }

  protected async refreshPrices(): Promise<void> {
    if (!this.cart().length) return;
    this.busy.set(true);
    try {
      const refreshed = new Map<string, Product>();
      for (const line of this.cart()) {
        const response = await this.catalogClient.getProduct(create(GetProductRequestSchema, { id: line.product.id }));
        if (response.product) refreshed.set(line.product.id, response.product);
      }
      this.cart.update(lines => lines.map(line => {
        const product = refreshed.get(line.product.id) ?? line.product;
        return { ...line, product, priceMinor: this.price(product), needsPriceConfirmation: true };
      }));
      this.priceNeedsConfirmation.set(true);
      this.priceConfirmed.set(false);
      this.errorMessage.set('');
      this.payloadChanged();
    } catch {
      this.errorMessage.set(this.message('error'));
    } finally {
      this.busy.set(false);
    }
  }

  protected confirmUpdatedPrices(value: boolean): void { this.priceConfirmed.set(value); }

  protected async completeSale(): Promise<void> {
    const cart = this.cart();
    if (!this.sessionId || !cart.length || this.invalidQuantityIds().size > 0 || this.paidMinor() !== this.totalMinor() || this.priceNeedsConfirmation() && !this.priceConfirmed()) return;
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      const response = await this.salesClient.completeSale(create(CompleteSaleRequestSchema, {
        sessionId: this.sessionId,
        idempotencyKey: this.idempotencyKey,
        items: cart.map(line => create(SaleItemInputSchema, {
          productId: line.product.id,
          quantity: BigInt(line.quantity),
          confirmedUnitPrice: create(MoneySchema, moneyFieldsFromMinorUnits(line.priceMinor, this.currency, this.locale())),
        })),
        payments: this.payments().flatMap(payment => {
          const amount = parseMinorUnits(payment.amount, this.currency, this.locale());
          return amount === undefined ? [] : [create(SalePaymentInputSchema, { method: payment.method, amountMinor: amount })];
        }),
      }));
      const sale = response.sale;
      if (!sale) throw new Error('empty sale response');
      this.receipt.set({ id: sale.id, status: sale.status, fiscalStatus: sale.fiscalStatus, totalMinor: sale.totalMinor, items: sale.items.map(item => ({ name: item.productName, quantity: item.quantity, lineTotalMinor: item.lineTotalMinor })), payments: sale.payments.map(payment => ({ method: payment.method, amountMinor: payment.amountMinor })) });
      this.fiscalRequired.set(sale.fiscalStatus === 'pending');
      this.priceNeedsConfirmation.set(false);
      this.focusPageTitle();
      await this.loadSalesHistory();
      void this.searchProducts();
    } catch (error) {
      if (error instanceof ConnectError && error.code === Code.FailedPrecondition && error.message.toLocaleLowerCase().includes('preço ou estado do produto mudou')) {
        this.errorMessage.set(this.message('stalePrice'));
        this.priceNeedsConfirmation.set(true);
        this.priceConfirmed.set(false);
        await this.refreshPrices();
        this.errorMessage.set(this.message('stalePrice'));
      } else {
        this.errorMessage.set(this.message('error'));
      }
    } finally {
      this.busy.set(false);
    }
  }

  protected startNewSale(): void {
    this.receipt.set(null);
    this.cart.set([]);
    this.invalidQuantityIds.set(new Set());
    this.payments.set([]);
    this.priceNeedsConfirmation.set(false);
    this.priceConfirmed.set(false);
    this.idempotencyKey = crypto.randomUUID();
  }

  protected printReceipt(): void { window.print(); }
  private focusPageTitle(): void {
    requestAnimationFrame(() => this.pageTitle.nativeElement.focus());
  }
  protected paymentLabel(method: string): string {
    switch (method) {
      case 'cash': return this.message('paymentCash');
      case 'card': return this.message('paymentCard');
      case 'pix': return this.message('paymentPix');
      default: return this.message('paymentOther');
    }
  }
  private payloadChanged(): void {
    this.idempotencyKey = crypto.randomUUID();
    this.priceNeedsConfirmation.set(this.cart().some(line => line.needsPriceConfirmation));
    this.priceConfirmed.set(false);
  }

  private async initialize(): Promise<void> {
    try {
      const identity = await this.identityClient.getCurrentIdentity(create(GetCurrentIdentityRequestSchema));
      this.locale.set(this.readLocale(identity.defaultLocale));
      this.countryCode.set(identity.countryCode.toUpperCase());
      this.currency = identity.currencyCode || 'BRL';
      this.currencyScale = new Intl.NumberFormat(this.locale(), { style: 'currency', currency: this.currency }).resolvedOptions().maximumFractionDigits ?? 2;
      this.canOperate.set(identity.roleCodes.includes('admin') || identity.roleCodes.includes('sales'));
      this.canApproveRefund.set(identity.roleCodes.includes('admin'));
      if (!this.canOperate()) return;
      await this.loadSalesHistory();
      const response = await this.registerClient.listCashRegisters(create(ListCashRegistersRequestSchema, { includeInactive: false }));
      this.registers.set(response.registers.filter(register => register.active));
      this.selectedRegisterId = this.registers()[0]?.id ?? '';
      if (this.selectedRegisterId) {
        await this.loadSession();
        if (this.sessionId) await this.searchProducts();
      }
    } catch {
      this.errorMessage.set(this.message('error'));
    } finally {
      this.loading.set(false);
    }
  }

  private async loadSession(): Promise<void> {
    this.sessionId = '';
    if (!this.selectedRegisterId) return;
    try {
      const response = await this.sessionClient.getActiveCashSession(create(GetActiveCashSessionRequestSchema, { registerId: this.selectedRegisterId }));
      this.sessionId = response.session && !response.session.closedAt ? response.session.id : '';
    } catch {
      this.errorMessage.set(this.message('error'));
    }
  }

  private dateTimestamp(value: string) {
    if (!value) return undefined;
    const date = new Date(`${value}T00:00:00Z`);
    return timestampFromDate(date);
  }

  private readLocale(fallback?: string): string {
    if (typeof window === 'undefined') return fallback || 'pt-BR';
    return new URLSearchParams(window.location.search).get('locale') || window.localStorage.getItem('pure-erp.locale') || fallback || 'pt-BR';
  }
}
