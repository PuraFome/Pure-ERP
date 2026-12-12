import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { create } from '@bufbuild/protobuf';
import { timestampDate, timestampFromDate } from '@bufbuild/protobuf/wkt';
import { MatButtonModule } from '@angular/material/button';
import { RouterLink } from '@angular/router';
import { IDENTITY_CLIENT } from '../app';
import { GetCurrentIdentityRequestSchema } from '../gen/stock/v1/health_pb';
import { CatalogRequestStatus, type CatalogRequest } from '../gen/stock/v1/catalog_pb';
import {
  AnonymizeCatalogRequestPersonalDataRequestSchema,
  CreatePrivacyCaseRequestSchema,
  ExportCatalogRequestsForPrivacyRequestSchema,
  ListPrivacyCasesRequestSchema,
  PrivacyCaseStatus,
  PrivacyRightType,
  SearchCatalogRequestsForPrivacyRequestSchema,
  UpdatePrivacyCaseRequestSchema,
  CorrectCatalogRequestPersonalDataRequestSchema,
  type PrivacyCase,
} from '../gen/stock/v1/privacy_pb';
import { getInterfaceMessage, supportedInterfaceLocales } from '../locale-translations';
import { PRIVACY_CLIENT } from './privacy-client';
import { getPrivacyRightsMessage } from './privacy-rights-translations';

@Component({
  selector: 'app-privacy-rights-page',
  standalone: true,
  imports: [FormsModule, MatButtonModule, RouterLink],
  templateUrl: './privacy-rights.page.html',
  styleUrl: './privacy-rights.page.scss',
})
export class PrivacyRightsPage {
  private readonly client = inject(PRIVACY_CLIENT);
  private readonly identityClient = inject(IDENTITY_CLIENT);
  protected readonly loading = signal(true);
  protected readonly canManage = signal(false);
  protected readonly busy = signal(false);
  protected readonly errorMessage = signal('');
  protected readonly successMessage = signal('');
  protected readonly cases = signal<PrivacyCase[]>([]);
  protected readonly selectedCaseId = signal('');
  protected readonly results = signal<CatalogRequest[]>([]);
  protected readonly hasSearched = signal(false);
  protected readonly selectedRequestIds = signal<string[]>([]);
  protected readonly locale = signal(this.readLocale());
  protected readonly PrivacyRightType = PrivacyRightType;
  protected readonly PrivacyCaseStatus = PrivacyCaseStatus;
  protected readonly CatalogRequestStatus = CatalogRequestStatus;
  protected readonly rightTypes = [
    { value: PrivacyRightType.ACCESS, key: 'rightAccess' },
    { value: PrivacyRightType.CORRECTION, key: 'rightCorrection' },
    { value: PrivacyRightType.DELETION, key: 'rightDeletion' },
    { value: PrivacyRightType.OBJECTION, key: 'rightObjection' },
    { value: PrivacyRightType.PORTABILITY, key: 'rightPortability' },
    { value: PrivacyRightType.OTHER, key: 'rightOther' },
  ] as const;
  protected newRightType = PrivacyRightType.ACCESS;
  protected contactSearch = '';
  protected correctionName = '';
  protected correctionContact = '';
  protected controllerDueAt = '';

  constructor() { void this.initialize(); }

  protected message(key: Parameters<typeof getPrivacyRightsMessage>[1]): string {
    return getPrivacyRightsMessage(this.locale(), key);
  }

  protected interfaceMessage(id: string): string { return getInterfaceMessage(this.locale(), id) ?? ''; }
  protected selectedCase(): PrivacyCase | undefined { return this.cases().find(item => item.id === this.selectedCaseId()); }
  protected canHandleData(): boolean { return !!this.selectedCase()?.identityVerifiedAt; }
  protected canForward(): boolean { return this.selectedCase()?.status === PrivacyCaseStatus.VERIFIED; }
  protected canWork(): boolean { return this.selectedCase()?.status === PrivacyCaseStatus.FORWARDED; }
  protected canClose(): boolean { return this.selectedCase()?.status === PrivacyCaseStatus.IN_PROGRESS; }

  protected rightTypeLabel(value: PrivacyRightType): string {
    switch (value) {
      case PrivacyRightType.ACCESS: return this.message('rightAccess');
      case PrivacyRightType.CORRECTION: return this.message('rightCorrection');
      case PrivacyRightType.DELETION: return this.message('rightDeletion');
      case PrivacyRightType.OBJECTION: return this.message('rightObjection');
      case PrivacyRightType.PORTABILITY: return this.message('rightPortability');
      default: return this.message('rightOther');
    }
  }

  protected statusLabel(status: PrivacyCaseStatus): string {
    const labels: Partial<Record<PrivacyCaseStatus, Parameters<typeof getPrivacyRightsMessage>[1]>> = {
      [PrivacyCaseStatus.RECEIVED]: 'statusReceived',
      [PrivacyCaseStatus.VERIFICATION_PENDING]: 'statusVerificationPending',
      [PrivacyCaseStatus.VERIFIED]: 'statusVerified',
      [PrivacyCaseStatus.FORWARDED]: 'statusForwarded',
      [PrivacyCaseStatus.IN_PROGRESS]: 'statusInProgress',
      [PrivacyCaseStatus.COMPLETED]: 'statusCompleted',
      [PrivacyCaseStatus.REJECTED]: 'statusRejected',
    };
    return this.message(labels[status] ?? 'statusReceived');
  }

  protected receivedAt(item: PrivacyCase): string {
    return item.receivedAt ? timestampDate(item.receivedAt).toLocaleString(this.locale()) : '';
  }

  protected verifiedAt(item: PrivacyCase): string {
    return item.identityVerifiedAt ? timestampDate(item.identityVerifiedAt).toLocaleString(this.locale()) : '';
  }

  protected requestCreatedAt(item: CatalogRequest): string {
    return item.createdAt ? timestampDate(item.createdAt).toLocaleString(this.locale()) : '';
  }

  protected selectCase(item: PrivacyCase): void {
    this.selectedCaseId.set(item.id);
    this.results.set([]);
    this.hasSearched.set(false);
    this.selectedRequestIds.set([]);
    this.contactSearch = '';
    this.clearCorrection();
    this.errorMessage.set('');
  }

  protected async createCase(): Promise<void> {
    if (!this.canManage() || this.busy()) return;
    this.run(async () => {
      const response = await this.client.createPrivacyCase(create(CreatePrivacyCaseRequestSchema, { rightType: this.newRightType }));
      if (!response.privacyCase) throw new Error('missing protocol');
      this.cases.update(items => [response.privacyCase!, ...items]);
      this.selectCase(response.privacyCase);
      this.successMessage.set(this.message('createCaseSuccess'));
    }, 'createCaseError');
  }

  protected async searchContact(): Promise<void> {
    const selected = this.selectedCase();
    const contact = this.contactSearch;
    if (!selected || !this.canHandleData() || !contact.trim() || this.busy()) return;
    await this.run(async () => {
      const response = await this.client.searchCatalogRequestsForPrivacy(create(SearchCatalogRequestsForPrivacyRequestSchema, {
        caseId: selected.id, contact, limit: 50,
      }));
      this.results.set(response.requests);
      this.hasSearched.set(true);
      this.selectedRequestIds.set([]);
      this.successMessage.set('');
    }, 'operationError');
  }

  protected toggleRequest(id: string): void {
    this.selectedRequestIds.update(items => items.includes(id) ? items.filter(item => item !== id) : [...items, id]);
    const selected = this.results().find(item => item.id === id);
    if (selected) {
      this.correctionName = selected.customerName;
      this.correctionContact = selected.contact;
    }
  }

  protected isRequestSelected(id: string): boolean { return this.selectedRequestIds().includes(id); }

  protected async exportRequests(): Promise<void> {
    const selected = this.selectedCase();
    const requestIds = this.selectedRequestIds();
    if (!selected || !this.canHandleData() || requestIds.length === 0 || this.busy()) return;
    await this.run(async () => {
      const response = await this.client.exportCatalogRequestsForPrivacy(create(ExportCatalogRequestsForPrivacyRequestSchema, {
        caseId: selected.id, requestIds,
      }));
      const content = new Uint8Array(response.jsonContent).buffer as ArrayBuffer;
      const url = URL.createObjectURL(new Blob([content], { type: 'application/json;charset=utf-8' }));
      const anchor = document.createElement('a');
      anchor.href = url;
      anchor.download = response.filename || 'dados-do-titular.json';
      anchor.click();
      URL.revokeObjectURL(url);
      this.successMessage.set(this.message('operationSuccess'));
    }, 'operationError');
  }

  protected async applyCorrection(): Promise<void> {
    const selected = this.selectedCase();
    const requestId = this.selectedRequestIds().length === 1 ? this.selectedRequestIds()[0] : '';
    if (!selected || !requestId || !this.canHandleData() || this.busy()) return;
    await this.run(async () => {
      const response = await this.client.correctCatalogRequestPersonalData(create(CorrectCatalogRequestPersonalDataRequestSchema, {
        caseId: selected.id, requestId, customerName: this.correctionName.trim(), contact: this.correctionContact.trim(),
      }));
      this.replaceRequest(response.request);
      this.successMessage.set(this.message('operationSuccess'));
    }, 'operationError');
  }

  protected async eraseRequest(item: CatalogRequest): Promise<void> {
    const selected = this.selectedCase();
    if (!selected || !this.canHandleData() || this.busy()) return;
    if (!window.confirm(this.message('eraseConfirm'))) return;
    await this.run(async () => {
      const response = await this.client.anonymizeCatalogRequestPersonalData(create(AnonymizeCatalogRequestPersonalDataRequestSchema, {
        caseId: selected.id, requestId: item.id,
      }));
      this.replaceRequest(response.request);
      this.successMessage.set(this.message('operationSuccess'));
    }, 'operationError');
  }

  protected async verifyIdentity(): Promise<void> {
    await this.updateCase(PrivacyCaseStatus.VERIFIED, true);
  }

  protected async forwardCase(): Promise<void> {
    await this.updateCase(PrivacyCaseStatus.FORWARDED, false);
  }

  protected async startWork(): Promise<void> {
    await this.updateCase(PrivacyCaseStatus.IN_PROGRESS, false);
  }

  protected async completeCase(): Promise<void> {
    await this.updateCase(PrivacyCaseStatus.COMPLETED, false);
  }

  protected async rejectCase(): Promise<void> {
    await this.updateCase(PrivacyCaseStatus.REJECTED, false);
  }

  private async updateCase(status: PrivacyCaseStatus, identityVerified: boolean): Promise<void> {
    const selected = this.selectedCase();
    if (!selected || this.busy()) return;
    await this.run(async () => {
      const response = await this.client.updatePrivacyCase(create(UpdatePrivacyCaseRequestSchema, {
        id: selected.id,
        status,
        ...(identityVerified ? { identityVerified: true } : {}),
        ...(status === PrivacyCaseStatus.FORWARDED && this.controllerDueAt
          ? { controllerDueAt: timestampFromDate(new Date(this.controllerDueAt)) }
          : {}),
      }));
      if (!response.privacyCase) throw new Error('missing case');
      this.cases.update(items => items.map(item => item.id === selected.id ? response.privacyCase! : item));
      this.successMessage.set(this.message(identityVerified ? 'identityVerified' : 'operationSuccess'));
    }, 'operationError');
  }

  private replaceRequest(item?: CatalogRequest): void {
    if (item) this.results.update(items => items.map(existing => existing.id === item.id ? item : existing));
  }

  private clearCorrection(): void {
    this.correctionName = '';
    this.correctionContact = '';
  }

  private async run(action: () => Promise<void>, errorKey: Parameters<typeof getPrivacyRightsMessage>[1]): Promise<void> {
    this.busy.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');
    try { await action(); }
    catch { this.errorMessage.set(this.message(errorKey)); }
    finally { this.busy.set(false); }
  }

  private async initialize(): Promise<void> {
    try {
      const identity = await this.identityClient.getCurrentIdentity(create(GetCurrentIdentityRequestSchema));
      this.locale.set(this.readLocale());
      this.canManage.set(identity.roleCodes.includes('admin'));
      if (!this.canManage()) return;
      const response = await this.client.listPrivacyCases(create(ListPrivacyCasesRequestSchema, { limit: 100, offset: 0 }));
      this.cases.set(response.privacyCases);
      this.selectedCaseId.set(response.privacyCases[0]?.id ?? '');
    } catch {
      this.errorMessage.set(this.message('operationError'));
    } finally {
      this.loading.set(false);
    }
  }

  private readLocale(): string {
    if (typeof window === 'undefined') return 'pt-BR';
    const requested = new URLSearchParams(window.location.search).get('locale') || window.localStorage.getItem('pure-erp.locale') || 'pt-BR';
    return (supportedInterfaceLocales as readonly string[]).includes(requested) ? requested : 'pt-BR';
  }
}
