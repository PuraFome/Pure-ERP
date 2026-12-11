import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { create } from '@bufbuild/protobuf';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { IDENTITY_CLIENT } from '../app';
import { RequestPasswordResetRequestSchema, ResetPasswordRequestSchema } from '../gen/stock/v1/health_pb';
import { getAccountMessage, type AccountKey } from './account-translations';

@Component({
  selector: 'app-recovery-page',
  standalone: true,
  imports: [FormsModule, MatButtonModule, MatFormFieldModule, MatInputModule, RouterLink],
  templateUrl: './recovery.page.html',
  styleUrl: './account-link.page.scss',
})
export class RecoveryPage {
  private readonly identityClient = inject(IDENTITY_CLIENT);
  protected readonly token = new URLSearchParams(window.location.search).get('token') ?? '';
  protected readonly busy = signal(false);
  protected readonly sent = signal(false);
  protected readonly done = signal(false);
  protected readonly failed = signal(false);
  protected readonly locale = this.readLocale();
  protected email = '';
  protected password = '';

  protected message(key: AccountKey): string {
    return getAccountMessage(this.locale, key);
  }

  protected async requestLink(): Promise<void> {
    this.busy.set(true);
    this.failed.set(false);
    try {
      await this.identityClient.requestPasswordReset(create(RequestPasswordResetRequestSchema, { email: this.email }));
      this.sent.set(true);
    } catch {
      this.failed.set(true);
    } finally {
      this.busy.set(false);
    }
  }

  protected async resetPassword(): Promise<void> {
    this.busy.set(true);
    this.failed.set(false);
    try {
      await this.identityClient.resetPassword(create(ResetPasswordRequestSchema, { token: this.token, password: this.password }));
      this.done.set(true);
      this.password = '';
    } catch {
      this.failed.set(true);
    } finally {
      this.busy.set(false);
    }
  }

  private readLocale(): string {
    return new URLSearchParams(window.location.search).get('locale')
      ?? window.localStorage.getItem('pure-erp.locale')
      ?? 'pt-BR';
  }
}
