import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { create } from '@bufbuild/protobuf';
import { timestampDate, timestampFromDate } from '@bufbuild/protobuf/wkt';
import { MatButtonModule } from '@angular/material/button';
import { RouterLink } from '@angular/router';
import { IDENTITY_CLIENT } from '../app';
import { GetCurrentIdentityRequestSchema } from '../gen/stock/v1/health_pb';
import {
  CatalogRequestStatus,
  ListCatalogRequestsRequestSchema,
  UpdateCatalogRequestRequestSchema,
  type CatalogRequest,
} from '../gen/stock/v1/catalog_pb';
import { getInterfaceMessage } from '../locale-translations';
import { CATALOG_REQUESTS_CLIENT } from './catalog-requests-client';
import { getCatalogRequestAdminMessage } from './catalog-request-admin-translations';
import { getCatalogRequestQueueMessage, type CatalogRequestQueueKey } from './catalog-request-queue-translations';

@Component({
  selector: 'app-catalog-requests-page',
  standalone: true,
  imports: [FormsModule, MatButtonModule, RouterLink],
  templateUrl: './catalog-requests.page.html',
  styleUrl: './catalog-requests.page.scss',
})
export class CatalogRequestsPage {
  private readonly client = inject(CATALOG_REQUESTS_CLIENT);
  private readonly identityClient = inject(IDENTITY_CLIENT);
  protected readonly loading = signal(true);
  protected readonly canManage = signal(false);
  protected readonly errorMessage = signal('');
  protected readonly successMessage = signal('');
  protected readonly busyId = signal('');
  protected readonly requests = signal<CatalogRequest[]>([]);
  protected readonly noteValues = signal<Record<string, string>>({});
  protected readonly locale = signal(this.readLocale());
  protected readonly CatalogRequestStatus = CatalogRequestStatus;
  protected filterStatus = CatalogRequestStatus.UNSPECIFIED;
  protected productQuery = '';
  protected dateFrom = '';
  protected dateUntil = '';

  constructor() { void this.initialize(); }

  protected message(key: Parameters<typeof getCatalogRequestAdminMessage>[1]): string {
    return getCatalogRequestAdminMessage(this.locale(), key);
  }

  protected interfaceMessage(id: string): string { return getInterfaceMessage(this.locale(), id) ?? ''; }

  protected statusLabel(status: CatalogRequestStatus): string {
    switch (status) {
      case CatalogRequestStatus.NEW: return this.message('new');
      case CatalogRequestStatus.IN_PROGRESS: return this.message('inProgress');
      case CatalogRequestStatus.CLOSED: return this.message('closed');
      case CatalogRequestStatus.CANCELED: return this.message('canceled');
      case CatalogRequestStatus.NO_FORECAST: return this.queueMessage('noForecast');
      default: return this.message('new');
    }
  }

  protected queueMessage(key: CatalogRequestQueueKey): string {
    return getCatalogRequestQueueMessage(this.locale(), key);
  }

  protected receivedAt(request: CatalogRequest): string {
    return request.createdAt ? timestampDate(request.createdAt).toLocaleString(this.locale()) : '';
  }

  protected retentionUntil(request: CatalogRequest): string {
    return request.retentionUntil ? timestampDate(request.retentionUntil).toLocaleString(this.locale()) : '';
  }

  protected setNote(id: string, value: string): void {
    this.noteValues.update(notes => ({ ...notes, [id]: value }));
  }

  protected async applyFilters(): Promise<void> {
    if (this.dateFrom && this.dateUntil && this.dateUntil < this.dateFrom) {
      this.errorMessage.set(this.queueMessage('invalidDateRange'));
      return;
    }
    this.loading.set(true);
    this.errorMessage.set('');
    try {
      const response = await this.client.listCatalogRequests(create(ListCatalogRequestsRequestSchema, {
        status: this.filterStatus,
        productQuery: this.productQuery.trim(),
        createdAtStart: this.dateFrom ? timestampFromDate(new Date(`${this.dateFrom}T00:00:00.000Z`)) : undefined,
        createdAtEnd: this.dateUntil ? timestampFromDate(this.nextDate(this.dateUntil)) : undefined,
        limit: 200,
        offset: 0,
      }));
      this.requests.set(response.requests);
      this.noteValues.set(Object.fromEntries(response.requests.map(request => [request.id, request.internalNote])));
    } catch {
      this.errorMessage.set(this.message('queueLoadError'));
    } finally {
      this.loading.set(false);
    }
  }

  protected clearFilters(): void {
    this.filterStatus = CatalogRequestStatus.UNSPECIFIED;
    this.productQuery = '';
    this.dateFrom = '';
    this.dateUntil = '';
    void this.applyFilters();
  }

  protected async saveNote(request: CatalogRequest): Promise<void> {
    if (!this.canManage() || this.busyId()) return;
    this.busyId.set(request.id);
    this.errorMessage.set('');
    this.successMessage.set('');
    const internalNote = this.noteValues()[request.id] ?? request.internalNote;
    try {
      const response = await this.client.updateCatalogRequest(create(UpdateCatalogRequestRequestSchema, {
        id: request.id,
        status: CatalogRequestStatus.UNSPECIFIED,
        internalNote,
      }));
      if (response.request) this.requests.update(items => items.map(item => item.id === request.id ? response.request! : item));
      this.successMessage.set(this.queueMessage('noteSaved'));
    } catch {
      this.errorMessage.set(this.message('updateError'));
    } finally {
      this.busyId.set('');
    }
  }

  protected async updateStatus(request: CatalogRequest, status: CatalogRequestStatus): Promise<void> {
    if (!this.canManage() || this.busyId()) return;
    this.busyId.set(request.id);
    this.errorMessage.set('');
    this.successMessage.set('');
    try {
      const response = await this.client.updateCatalogRequest(create(UpdateCatalogRequestRequestSchema, {
        id: request.id,
        status,
        internalNote: this.noteValues()[request.id] ?? request.internalNote,
      }));
      if (response.request) this.requests.update(items => items.map(item => item.id === request.id ? response.request! : item));
      this.successMessage.set(this.message('updated'));
    } catch {
      this.errorMessage.set(this.message('updateError'));
    } finally {
      this.busyId.set('');
    }
  }

  private async initialize(): Promise<void> {
    try {
      const identity = await this.identityClient.getCurrentIdentity(create(GetCurrentIdentityRequestSchema));
      this.locale.set(this.readLocale());
      this.canManage.set(identity.roleCodes.includes('admin') || identity.roleCodes.includes('stock'));
      if (!this.canManage()) return;
      await this.applyFilters();
    } catch {
      this.errorMessage.set(this.message('queueLoadError'));
    } finally {
      this.loading.set(false);
    }
  }

  private nextDate(date: string): Date {
    const value = new Date(`${date}T00:00:00.000Z`);
    value.setUTCDate(value.getUTCDate() + 1);
    return value;
  }

  private readLocale(): string {
    if (typeof window === 'undefined') return 'pt-BR';
    return new URLSearchParams(window.location.search).get('locale') || window.localStorage.getItem('pure-erp.locale') || 'pt-BR';
  }
}
