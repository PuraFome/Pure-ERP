import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { create } from '@bufbuild/protobuf';
import { MatButtonModule } from '@angular/material/button';
import { RouterLink } from '@angular/router';
import { IDENTITY_CLIENT } from '../app';
import { GetCurrentIdentityRequestSchema } from '../gen/stock/v1/health_pb';
import { GetFiscalProfileRequestSchema, UpdateFiscalProfileRequestSchema } from '../gen/stock/v1/fiscal_profile_pb';
import { getInterfaceMessage } from '../locale-translations';
import { FISCAL_PROFILE_CLIENT } from './fiscal-profile-client';
import { getFiscalProfileMessage } from './fiscal-profile-translations';
import { isValidCnpj, normalizeCnpj } from './cnpj';

@Component({
  selector: 'app-fiscal-profile-page',
  standalone: true,
  imports: [FormsModule, MatButtonModule, RouterLink],
  templateUrl: './fiscal-profile.page.html',
  styleUrl: './fiscal-profile.page.scss',
})
export class FiscalProfilePage {
  private readonly client = inject(FISCAL_PROFILE_CLIENT);
  private readonly identityClient = inject(IDENTITY_CLIENT);
  protected readonly loading = signal(true);
  protected readonly busy = signal(false);
  protected readonly canManage = signal(false);
  protected readonly errorMessage = signal('');
  protected readonly successMessage = signal('');
  protected readonly taxIdTouched = signal(false);
  protected readonly locale = signal(this.readLocale());
  protected profile = this.emptyProfile();

  constructor() { void this.initialize(); }

  protected message(key: Parameters<typeof getFiscalProfileMessage>[1]): string {
    return getFiscalProfileMessage(this.locale(), key);
  }

  protected interfaceMessage(id: string): string {
    return getInterfaceMessage(this.locale(), id) ?? '';
  }

  protected hasInvalidTaxId(): boolean {
    const taxId = normalizeCnpj(this.profile.taxId);
    return taxId !== '' && !isValidCnpj(taxId);
  }

  protected async save(): Promise<void> {
    if (!this.canManage()) return;
    this.taxIdTouched.set(true);
    const taxId = normalizeCnpj(this.profile.taxId);
    if (taxId !== '' && !isValidCnpj(taxId)) {
      this.errorMessage.set('');
      this.successMessage.set('');
      return;
    }
    this.busy.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');
    try {
      await this.client.updateFiscalProfile(create(UpdateFiscalProfileRequestSchema, {
        profile: { ...this.profile, taxId, nfceEnvironment: this.profile.nfceEnvironment === '' ? undefined : Number(this.profile.nfceEnvironment) },
      }));
      this.successMessage.set(this.message('saved'));
    } catch {
      this.errorMessage.set(this.message('saveError'));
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
      const response = await this.client.getFiscalProfile(create(GetFiscalProfileRequestSchema));
      const loaded = response.profile;
      this.profile = {
        companyName: loaded?.companyName ?? '', taxId: loaded?.taxId ?? '', stateRegistration: loaded?.stateRegistration ?? '',
        taxRegime: loaded?.taxRegime ?? '', addressStreet: loaded?.addressStreet ?? '', addressNumber: loaded?.addressNumber ?? '',
        addressComplement: loaded?.addressComplement ?? '', addressDistrict: loaded?.addressDistrict ?? '', addressCity: loaded?.addressCity ?? '',
        municipalityCode: loaded?.municipalityCode ?? '', postalCode: loaded?.postalCode ?? '', state: loaded?.state ?? '',
        nfceSeries: loaded?.nfceSeries ?? '', nfceEnvironment: loaded?.nfceEnvironment ?? '',
      };
    } catch {
      this.errorMessage.set(this.message('loadError'));
    } finally {
      this.loading.set(false);
    }
  }

  private emptyProfile() {
    return {
      companyName: '', taxId: '', stateRegistration: '', taxRegime: '', addressStreet: '', addressNumber: '',
      addressComplement: '', addressDistrict: '', addressCity: '', municipalityCode: '', postalCode: '', state: '',
      nfceSeries: '', nfceEnvironment: '' as number | '',
    };
  }

  private readLocale(): string {
    if (typeof window === 'undefined') return 'pt-BR';
    return new URLSearchParams(window.location.search).get('locale')
      || window.localStorage.getItem('pure-erp.locale')
      || 'pt-BR';
  }
}
