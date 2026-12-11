import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { create } from '@bufbuild/protobuf';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { IDENTITY_CLIENT } from '../app';
import { AcceptInvitationRequestSchema } from '../gen/stock/v1/health_pb';
import { getAccountMessage, type AccountKey } from './account-translations';

@Component({
  selector: 'app-invite-page',
  standalone: true,
  imports: [FormsModule, MatButtonModule, MatFormFieldModule, MatInputModule, RouterLink],
  templateUrl: './invite.page.html',
  styleUrl: './account-link.page.scss',
})
export class InvitePage {
  private readonly identityClient = inject(IDENTITY_CLIENT);
  private readonly tenantId = inject(ActivatedRoute).snapshot.paramMap.get('tenantId') ?? '';
  protected readonly token = new URLSearchParams(window.location.search).get('token') ?? '';
  protected readonly busy = signal(false);
  protected readonly done = signal(false);
  protected readonly existing = signal(false);
  protected readonly failed = signal(!this.token || !this.tenantId);
  protected readonly locale = this.readLocale();
  protected name = '';
  protected password = '';

  protected message(key: AccountKey): string {
    return getAccountMessage(this.locale, key);
  }

  protected async accept(): Promise<void> {
    this.busy.set(true);
    this.failed.set(false);
    try {
      const response = await this.identityClient.acceptInvitation(create(AcceptInvitationRequestSchema, {
        tenantId: this.tenantId,
        token: this.token,
        name: this.name,
        password: this.password,
      }));
      this.existing.set(response.accountExists);
      this.done.set(true);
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
