import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { create } from '@bufbuild/protobuf';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { IDENTITY_CLIENT } from '../app';
import { GetCurrentIdentityRequestSchema } from '../gen/stock/v1/health_pb';
import { GetDailySummaryRequestSchema, type GetDailySummaryResponse } from '../gen/stock/v1/reports_pb';
import { formatMinorUnits } from '../money';
import { REPORTS_CLIENT } from './reports-client';
import { getReportsMessage, type ReportsKey } from './reports-translations';
import { getNewCatalogRequestsLabel } from './new-requests-translations';

type ExportDataset = 'products' | 'balances' | 'movements' | 'sales';

@Component({
  selector: 'app-reports-page',
  standalone: true,
  imports: [FormsModule, MatButtonModule, MatFormFieldModule, MatInputModule, MatSelectModule],
  templateUrl: './reports.page.html',
  styleUrl: './reports.page.scss',
})
export class ReportsPage {
  private readonly identityClient = inject(IDENTITY_CLIENT);
  private readonly reportsClient = inject(REPORTS_CLIENT);
  protected readonly loading = signal(true);
  protected readonly canAccess = signal(false);
  protected readonly summary = signal<GetDailySummaryResponse | null>(null);
  protected readonly errorMessage = signal('');
  protected readonly locale = signal(this.readLocale());
  protected readonly exportDatasets = signal<ExportDataset[]>([]);
  protected readonly exporting = signal<ExportDataset | null>(null);
  protected startDate = '';
  protected endDate = '';
  protected saleStatus = 'all';
  protected paymentMethod = 'all';

  constructor() {
    void this.initialize();
  }

  protected message(key: ReportsKey): string {
    return getReportsMessage(this.locale(), key);
  }

  protected newCatalogRequestsLabel(): string {
    return getNewCatalogRequestsLabel(this.locale());
  }

  protected formatMoney(minor: bigint): string {
    const currency = this.summary()?.currencyCode ?? 'BRL';
    return formatMinorUnits(minor, currency, this.locale());
  }

  protected formatCount(count: bigint): string {
    return new Intl.NumberFormat(this.locale()).format(count);
  }

  protected paymentLabel(method: string): string {
    const key: ReportsKey = method === 'cash' ? 'cash' : method === 'card' ? 'card' : method === 'pix' ? 'pix' : 'other';
    return this.message(key);
  }

  protected async downloadCSV(dataset: ExportDataset): Promise<void> {
    this.exporting.set(dataset);
    this.errorMessage.set('');
    try {
      const query = new URLSearchParams();
      if (dataset === 'sales') {
        const start = this.dateAtUTCStart(this.startDate);
        const end = this.dateAtUTCStart(this.endDate, true);
        if (start) query.set('start', start);
        if (end) query.set('end', end);
        if (this.saleStatus !== 'all') query.set('status', this.saleStatus);
        if (this.paymentMethod !== 'all') query.set('method', this.paymentMethod);
      }
      const suffix = query.size ? `?${query.toString()}` : '';
      const response = await fetch(`/api/reports/csv/${dataset}${suffix}`, { credentials: 'same-origin' });
      if (!response.ok) throw new Error('CSV export failed');
      const blob = await response.blob();
      const url = URL.createObjectURL(blob);
      const anchor = document.createElement('a');
      anchor.href = url;
      anchor.download = `pure-erp-${dataset}-${new Date().toISOString().slice(0, 10)}.csv`;
      anchor.click();
      URL.revokeObjectURL(url);
    } catch {
      this.errorMessage.set(this.message('exportError'));
    } finally {
      this.exporting.set(null);
    }
  }

  private async initialize(): Promise<void> {
    try {
      const identity = await this.identityClient.getCurrentIdentity(create(GetCurrentIdentityRequestSchema));
      const roles = new Set(identity.roleCodes);
      const datasets: ExportDataset[] = [];
      if (roles.has('admin') || roles.has('stock')) datasets.push('products');
      if (roles.has('admin') || roles.has('stock') || roles.has('sales')) datasets.push('balances', 'movements');
      if (roles.has('admin') || roles.has('sales')) datasets.push('sales');
      this.exportDatasets.set(datasets);
      this.canAccess.set(datasets.length > 0);
      if (roles.has('admin')) {
        this.summary.set(await this.reportsClient.getDailySummary(create(GetDailySummaryRequestSchema)));
      }
    } catch {
      this.errorMessage.set(this.message('error'));
    } finally {
      this.loading.set(false);
    }
  }

  private dateAtUTCStart(value: string, exclusiveEnd = false): string | undefined {
    if (!value) return undefined;
    const date = new Date(`${value}T00:00:00.000Z`);
    if (Number.isNaN(date.valueOf())) return undefined;
    if (exclusiveEnd) date.setUTCDate(date.getUTCDate() + 1);
    return date.toISOString();
  }

  private readLocale(): string {
    const requested = new URLSearchParams(window.location.search).get('locale')
      ?? window.localStorage.getItem('pure-erp.locale')
      ?? 'pt-BR';
    return requested;
  }
}
