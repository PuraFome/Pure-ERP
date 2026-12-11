import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { create } from '@bufbuild/protobuf';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { IDENTITY_CLIENT } from '../app';
import { CreateInvitationRequestSchema, GetCurrentIdentityRequestSchema } from '../gen/stock/v1/health_pb';
import { getAccountMessage, type AccountKey } from './account-translations';

@Component({
  selector: 'app-access-page',
  standalone: true,
  imports: [FormsModule, MatButtonModule, MatFormFieldModule, MatInputModule, MatSelectModule],
  templateUrl: './access.page.html',
  styleUrl: './access.page.scss',
})
export class AccessPage {
  private readonly identityClient = inject(IDENTITY_CLIENT);
  protected readonly loading = signal(true);
  protected readonly canInvite = signal(false);
  protected readonly busy = signal(false);
  protected readonly success = signal(false);
  protected readonly failed = signal(false);
  protected readonly locale = this.readLocale();
  protected email = '';
  protected roleCode = 'sales';

  constructor() {
    void this.loadIdentity();
  }

  protected message(key: AccountKey): string {
    return getAccountMessage(this.locale, key);
  }

  protected async sendInvitation(): Promise<void> {
    this.busy.set(true);
    this.success.set(false);
    this.failed.set(false);
    try {
      await this.identityClient.createInvitation(create(CreateInvitationRequestSchema, { email: this.email, roleCode: this.roleCode }));
      this.email = '';
      this.success.set(true);
    } catch {
      this.failed.set(true);
    } finally {
      this.busy.set(false);
    }
  }

  private async loadIdentity(): Promise<void> {
    try {
      const response = await this.identityClient.getCurrentIdentity(create(GetCurrentIdentityRequestSchema));
      this.canInvite.set(response.roleCodes.includes('admin'));
    } catch {
      this.canInvite.set(false);
    } finally {
      this.loading.set(false);
    }
  }

  private readLocale(): string {
    return new URLSearchParams(window.location.search).get('locale')
      ?? window.localStorage.getItem('pure-erp.locale')
      ?? 'pt-BR';
  }
}
