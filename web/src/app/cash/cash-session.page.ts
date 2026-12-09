import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { create } from '@bufbuild/protobuf';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { RouterLink } from '@angular/router';
import { GetCurrentIdentityRequestSchema } from '../gen/stock/v1/health_pb';
import { IDENTITY_CLIENT } from '../app';
import { getInterfaceMessage } from '../locale-translations';
import { getInventoryMessage } from '../inventory/inventory-translations';
import { type CashRegister, ListCashRegistersRequestSchema } from '../gen/stock/v1/cash_register_pb';
import {
  CashMovementKind,
  CloseCashSessionRequestSchema,
  GetActiveCashSessionRequestSchema,
  OpenCashSessionRequestSchema,
  RecordCashMovementRequestSchema,
  RequestCashMovementRequestSchema,
  ListCashMovementRequestsRequestSchema,
  DecideCashMovementRequestRequestSchema,
  type CashMovementRequest,
  type CashSession,
} from '../gen/stock/v1/cash_session_pb';
import { CASH_REGISTER_CLIENT } from './cash-register-client';
import { CASH_SESSION_CLIENT } from './cash-session-client';
import { getCashRegisterMessage } from './cash-register-translations';
import { getCashSessionMessage } from './cash-session-translations';
import { getCashApprovalMessage } from './cash-approval-translations';

@Component({
  selector: 'app-cash-session-page',
  standalone: true,
  imports: [FormsModule, MatButtonModule, MatFormFieldModule, MatInputModule, MatSelectModule, RouterLink],
  templateUrl: './cash-session.page.html',
  styleUrl: './cash-session.page.scss',
})
export class CashSessionPage {
  private readonly sessionClient = inject(CASH_SESSION_CLIENT);
  private readonly registerClient = inject(CASH_REGISTER_CLIENT);
  private readonly identityClient = inject(IDENTITY_CLIENT);
  protected readonly registers = signal<CashRegister[]>([]);
  protected readonly session = signal<CashSession | null>(null);
  protected readonly requests = signal<CashMovementRequest[]>([]);
  protected readonly loading = signal(true);
  protected readonly busy = signal(false);
  protected readonly canOperate = signal(false);
  protected readonly isAdmin = signal(false);
  protected readonly errorMessage = signal('');
  protected readonly CashMovementKind = CashMovementKind;
  protected readonly locale = signal(this.readLocale());
  protected currency = 'BRL';
  protected selectedRegisterId = '';
  protected openingFloat = '';
  protected countedCash = '';
  protected amount = '';
  protected reason = '';

  constructor() { void this.initialize(); }

  protected message(key: Parameters<typeof getCashSessionMessage>[1]): string {
    return getCashSessionMessage(this.locale(), key);
  }

  protected approvalMessage(key: Parameters<typeof getCashApprovalMessage>[1]): string { return getCashApprovalMessage(this.locale(), key); }

  protected registerMessage(key: Parameters<typeof getCashRegisterMessage>[1]): string {
    return getCashRegisterMessage(this.locale(), key);
  }

  protected commonMessage(key: Parameters<typeof getInventoryMessage>[1]): string {
    return getInventoryMessage(this.locale(), key);
  }

  protected interfaceMessage(id: string): string {
    return getInterfaceMessage(this.locale(), id) ?? '';
  }

  protected isOpen(): boolean { return !!this.session() && !this.session()?.closedAt; }
  protected expectedCashValue(): bigint { return this.session()?.expectedCash ?? BigInt(0); }
  protected openingFloatValue(): bigint { return this.session()?.openingFloat ?? BigInt(0); }
  protected countedCashValue(): bigint { return this.session()?.countedCash ?? BigInt(0); }
  protected cashDifferenceValue(): bigint { return this.session()?.cashDifference ?? BigInt(0); }

  protected async selectRegister(id: string): Promise<void> {
    this.selectedRegisterId = id;
    await this.loadSession();
  }

  protected async openSession(): Promise<void> {
    if (!this.canOperate() || this.isOpen() || !this.selectedRegisterId) return;
    const openingFloat = this.parseMinor(this.openingFloat);
    if (openingFloat === undefined) {
      this.errorMessage.set(this.message('error'));
      return;
    }
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      const response = await this.sessionClient.openCashSession(create(OpenCashSessionRequestSchema, {
        registerId: this.selectedRegisterId,
        openingFloat,
        idempotencyKey: crypto.randomUUID(),
      }));
      this.session.set(response.session ?? null);
      this.openingFloat = '';
    } catch {
      this.errorMessage.set(this.message('error'));
    } finally {
      this.busy.set(false);
    }
  }

  protected async record(kind: CashMovementKind): Promise<void> {
    const active = this.session();
    if (!this.isAdmin() || !active || !this.isOpen()) return;
    const amount = this.parseMinor(this.amount);
    const reason = this.reason.trim();
    if (amount === undefined || amount <= 0n || reason.length < 3) {
      this.errorMessage.set(this.message('error'));
      return;
    }
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      await this.sessionClient.recordCashMovement(create(RecordCashMovementRequestSchema, {
        sessionId: active.id,
        kind,
        amount,
        reason,
        idempotencyKey: crypto.randomUUID(),
      }));
      this.amount = '';
      this.reason = '';
      await this.loadSession();
    } catch {
      this.errorMessage.set(this.message('error'));
    } finally {
      this.busy.set(false);
    }
  }

  protected async requestMovement(kind: CashMovementKind): Promise<void> {
    const active = this.session();
    if (!this.canOperate() || !active || !this.isOpen()) return;
    const amount = this.parseMinor(this.amount);
    const reason = this.reason.trim();
    if (amount === undefined || amount <= 0n || reason.length < 3) { this.errorMessage.set(this.message('error')); return; }
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      await this.sessionClient.requestCashMovement(create(RequestCashMovementRequestSchema, {
        sessionId: active.id, kind, amount, reason, idempotencyKey: crypto.randomUUID(),
      }));
      this.amount = '';
      this.reason = '';
      await this.loadRequests(active.id);
    } catch { this.errorMessage.set(this.message('error')); }
    finally { this.busy.set(false); }
  }

  protected async decide(request: CashMovementRequest, approve: boolean): Promise<void> {
    if (!this.isAdmin() || request.status !== 'pending') return;
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      await this.sessionClient.decideCashMovementRequest(create(DecideCashMovementRequestRequestSchema, {
        requestId: request.id, approve, idempotencyKey: crypto.randomUUID(),
      }));
      await this.loadSession();
    } catch { this.errorMessage.set(this.message('error')); }
    finally { this.busy.set(false); }
  }

  protected async closeSession(): Promise<void> {
    const active = this.session();
    if (!this.canOperate() || !active || !this.isOpen()) return;
    const countedCash = this.parseMinor(this.countedCash);
    if (countedCash === undefined) {
      this.errorMessage.set(this.message('error'));
      return;
    }
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      const response = await this.sessionClient.closeCashSession(create(CloseCashSessionRequestSchema, {
        sessionId: active.id,
        countedCash,
      }));
      this.session.set(response.session ?? null);
      this.countedCash = '';
    } catch {
      this.errorMessage.set(this.message('error'));
    } finally {
      this.busy.set(false);
    }
  }

  protected formatMoney(minor: bigint): string {
    const scale = this.currencyScale();
    const unit = 10n ** BigInt(scale);
    const absolute = minor < 0n ? -minor : minor;
    const whole = absolute / unit;
    const fraction = (absolute % unit).toString().padStart(scale, '0');
    const template = new Intl.NumberFormat(this.locale(), { style: 'currency', currency: this.currency, minimumFractionDigits: scale, maximumFractionDigits: scale })
      .formatToParts(minor < 0n ? -1 : 0);
    const grouped = new Intl.NumberFormat(this.locale(), { useGrouping: true, maximumFractionDigits: 0 }).format(whole);
    return template.map(part => {
      if (part.type === 'integer') return grouped;
      if (part.type === 'group') return '';
      if (part.type === 'fraction') return fraction;
      return part.value;
    }).join('');
  }

  private parseMinor(value: string): bigint | undefined {
    const raw = value.trim();
    if (!raw) return undefined;
    const parts = new Intl.NumberFormat(this.locale(), { style: 'currency', currency: this.currency }).formatToParts(12345.6);
    const decimal = parts.find(part => part.type === 'decimal')?.value ?? ',';
    const group = parts.find(part => part.type === 'group')?.value;
    let normalized = raw.replace(/[\s\u00a0]/g, '');
    if (group) normalized = normalized.split(group).join('');
    if (decimal !== '.') normalized = normalized.replace(decimal, '.');
    const scale = this.currencyScale();
    const fractionPattern = scale > 0 ? `(?:\\.\\d{1,${scale}})?` : '';
    if (!new RegExp(`^\\d+${fractionPattern}$`).test(normalized)) return undefined;
    const [whole, fraction = ''] = normalized.split('.');
    return BigInt(whole) * (10n ** BigInt(scale)) + BigInt((fraction + '0'.repeat(scale)).slice(0, scale) || '0');
  }

  private currencyScale(): number {
    return new Intl.NumberFormat(this.locale(), { style: 'currency', currency: this.currency }).resolvedOptions().maximumFractionDigits ?? 2;
  }

  private async initialize(): Promise<void> {
    try {
      const identity = await this.identityClient.getCurrentIdentity(create(GetCurrentIdentityRequestSchema));
      this.locale.set(this.readLocale());
      this.currency = identity.currencyCode || 'BRL';
      this.isAdmin.set(identity.roleCodes.includes('admin'));
      this.canOperate.set(identity.roleCodes.includes('admin') || identity.roleCodes.includes('sales'));
      if (!this.canOperate()) {
        this.loading.set(false);
        return;
      }
      const response = await this.registerClient.listCashRegisters(create(ListCashRegistersRequestSchema, { includeInactive: this.isAdmin() }));
      const activeRegisters = response.registers.filter(register => register.active);
      this.registers.set(activeRegisters);
      this.selectedRegisterId = activeRegisters[0]?.id ?? '';
      if (this.selectedRegisterId) await this.loadSession();
      else this.loading.set(false);
    } catch {
      this.errorMessage.set(this.message('error'));
      this.loading.set(false);
    }
  }

  private async loadSession(): Promise<void> {
    if (!this.selectedRegisterId) { this.session.set(null); return; }
    this.loading.set(true);
    this.errorMessage.set('');
    try {
      const response = await this.sessionClient.getActiveCashSession(create(GetActiveCashSessionRequestSchema, { registerId: this.selectedRegisterId }));
      this.session.set(response.session ?? null);
      if (response.session && !response.session.closedAt) await this.loadRequests(response.session.id);
      else this.requests.set([]);
    } catch {
      this.errorMessage.set(this.message('error'));
    } finally {
      this.loading.set(false);
    }
  }

  private async loadRequests(sessionId: string): Promise<void> {
    const response = await this.sessionClient.listCashMovementRequests(create(ListCashMovementRequestsRequestSchema, { sessionId }));
    this.requests.set(response.requests);
  }

  private readLocale(): string {
    if (typeof window === 'undefined') return 'pt-BR';
    return new URLSearchParams(window.location.search).get('locale') || window.localStorage.getItem('pure-erp.locale') || 'pt-BR';
  }
}
