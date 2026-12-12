import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { create } from '@bufbuild/protobuf';
import { timestampDate, timestampFromDate } from '@bufbuild/protobuf/wkt';
import { MatButtonModule } from '@angular/material/button';
import { RouterLink } from '@angular/router';
import { IDENTITY_CLIENT } from '../app';
import { GetCurrentIdentityRequestSchema } from '../gen/stock/v1/health_pb';
import { GetPrivacySettingsRequestSchema, PrivacySettingsSchema, UpdatePrivacySettingsRequestSchema } from '../gen/stock/v1/privacy_pb';
import { getInterfaceMessage } from '../locale-translations';
import { PRIVACY_CLIENT } from './privacy-client';
import { getCatalogRequestAdminMessage, getCatalogPrivacyDisableMessage } from '../catalog/catalog-request-admin-translations';
import { getPrivacyRightsMessage } from './privacy-rights-translations';

@Component({
  selector: 'app-privacy-page',
  standalone: true,
  imports: [FormsModule, MatButtonModule, RouterLink],
  templateUrl: './privacy.page.html',
  styleUrl: './privacy.page.scss',
})
export class PrivacyPage {
  private readonly client = inject(PRIVACY_CLIENT);
  private readonly identityClient = inject(IDENTITY_CLIENT);
  protected readonly loading = signal(true);
  protected readonly busy = signal(false);
  protected readonly canManage = signal(false);
  protected readonly errorMessage = signal('');
  protected readonly successMessage = signal('');
  protected readonly locale = signal(this.readLocale());
  protected settings = this.emptySettings();

  constructor() { void this.initialize(); }

  protected message(key: Parameters<typeof getCatalogRequestAdminMessage>[1]): string {
    return getCatalogRequestAdminMessage(this.locale(), key);
  }

  protected interfaceMessage(id: string): string { return getInterfaceMessage(this.locale(), id) ?? ''; }

  protected isValid(): boolean {
    const days = this.settings.requestRetentionDays;
    const date = new Date(this.settings.effectiveAt);
    return !!this.settings.controllerName.trim() && !!this.settings.privacyContact.trim()
      && /^https:\/\//i.test(this.settings.noticeUrl.trim()) && !!this.settings.noticeVersion.trim()
      && Number.isInteger(days) && Number(days) >= 1 && Number(days) <= 3650
      && !!this.settings.effectiveAt && Number.isFinite(date.getTime());
  }

  protected hasConfiguration(): boolean { return !this.isEmpty(); }

  protected async disableRequests(): Promise<void> {
    if (!this.canManage() || !this.hasConfiguration()) return;
    const cleared = this.emptySettings();
    if (await this.persist(cleared)) this.settings = cleared;
  }

  protected async save(): Promise<void> {
    if (!this.canManage() || !this.isValid()) return;
    await this.persist(this.settings);
  }

  private async persist(settings: typeof this.settings): Promise<boolean> {
    this.busy.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');
    try {
      await this.client.updatePrivacySettings(create(UpdatePrivacySettingsRequestSchema, {
        settings: create(PrivacySettingsSchema, {
          controllerName: settings.controllerName.trim(),
          privacyContact: settings.privacyContact.trim(),
          noticeUrl: settings.noticeUrl.trim(),
          noticeVersion: settings.noticeVersion.trim(),
          effectiveAt: settings.effectiveAt ? timestampFromDate(new Date(settings.effectiveAt)) : undefined,
          requestRetentionDays: settings.requestRetentionDays === '' ? undefined : Number(settings.requestRetentionDays),
        }),
      }));
      this.successMessage.set(this.message('saved'));
      return true;
    } catch {
      this.errorMessage.set(this.message('saveError'));
      return false;
    } finally {
      this.busy.set(false);
    }
  }

  private async initialize(): Promise<void> {
    try {
      const identity = await this.identityClient.getCurrentIdentity(create(GetCurrentIdentityRequestSchema));
      this.locale.set(this.readLocale());
      this.canManage.set(identity.roleCodes.includes('admin'));
      if (!this.canManage()) return;
      const response = await this.client.getPrivacySettings(create(GetPrivacySettingsRequestSchema));
      const settings = response.settings;
      this.settings = {
        controllerName: settings?.controllerName ?? '',
        privacyContact: settings?.privacyContact ?? '',
        noticeUrl: settings?.noticeUrl ?? '',
        noticeVersion: settings?.noticeVersion ?? '',
        effectiveAt: settings?.effectiveAt ? timestampDate(settings.effectiveAt).toISOString().slice(0, 16) : '',
        requestRetentionDays: settings?.requestRetentionDays ?? '',
      };
    } catch {
      this.errorMessage.set(this.message('loadError'));
    } finally {
      this.loading.set(false);
    }
  }

  private emptySettings() {
    return { controllerName: '', privacyContact: '', noticeUrl: '', noticeVersion: '', effectiveAt: '', requestRetentionDays: '' as number | '' };
  }

  private isEmpty(): boolean {
    return !this.settings.controllerName.trim() && !this.settings.privacyContact.trim()
      && !this.settings.noticeUrl.trim() && !this.settings.noticeVersion.trim()
      && !this.settings.effectiveAt && this.settings.requestRetentionDays === '';
  }

  protected disableMessage(): string { return getCatalogPrivacyDisableMessage(this.locale()); }
  protected rightsLinkLabel(): string { return getPrivacyRightsMessage(this.locale(), 'openCases'); }

  private readLocale(): string {
    if (typeof window === 'undefined') return 'pt-BR';
    return new URLSearchParams(window.location.search).get('locale') || window.localStorage.getItem('pure-erp.locale') || 'pt-BR';
  }
}
