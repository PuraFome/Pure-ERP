import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { create } from '@bufbuild/protobuf';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { RouterLink } from '@angular/router';
import { IDENTITY_CLIENT } from '../app';
import { GetCurrentIdentityRequestSchema } from '../gen/stock/v1/health_pb';
import { getInterfaceMessage } from '../locale-translations';
import {
  CreateCashRegisterRequestSchema,
  ListCashRegistersRequestSchema,
  UpdateCashRegisterRequestSchema,
  type CashRegister,
} from '../gen/stock/v1/cash_register_pb';
import { CASH_REGISTER_CLIENT } from './cash-register-client';
import { getCashRegisterMessage } from './cash-register-translations';

@Component({
  selector: 'app-cash-registers-page',
  standalone: true,
  imports: [FormsModule, MatButtonModule, MatFormFieldModule, MatInputModule, RouterLink],
  templateUrl: './cash-registers.page.html',
  styleUrl: './cash-registers.page.scss',
})
export class CashRegistersPage {
  private readonly client = inject(CASH_REGISTER_CLIENT);
  private readonly identityClient = inject(IDENTITY_CLIENT);
  protected readonly registers = signal<CashRegister[]>([]);
  protected readonly canRead = signal(false);
  protected readonly canManage = signal(false);
  protected readonly loading = signal(true);
  protected readonly busy = signal(false);
  protected readonly errorMessage = signal('');
  protected readonly locale = signal(this.readLocale());
  protected form = { code: '', name: '' };
  protected editing: CashRegister | null = null;

  constructor() { void this.initialize(); }

  protected message(key: Parameters<typeof getCashRegisterMessage>[1]): string {
    return getCashRegisterMessage(this.locale(), key);
  }

  protected interfaceMessage(id: string): string {
    return getInterfaceMessage(this.locale(), id) ?? '';
  }

  protected actionLabel(register: CashRegister): string {
    const messageId = register.active ? '6966758020830507755' : '1607968336176762725';
    return (getInterfaceMessage(this.locale(), messageId) ?? '').replace('{$PH}', register.name);
  }

  protected actionText(active: boolean): string {
    return getInterfaceMessage(this.locale(), active ? '4010614574335330718' : '5821009506812011726') ?? '';
  }

  protected editLabel(name: string): string {
    return (getInterfaceMessage(this.locale(), '5324892388519202446') ?? '').replace('{$PH}', name);
  }

  protected async save(): Promise<void> {
    if (!this.canManage()) return;
    const name = this.form.name.trim();
    const code = this.form.code.trim();
    if (!name || (!this.editing && !code)) return;
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      if (this.editing) {
        await this.client.updateCashRegister(create(UpdateCashRegisterRequestSchema, {
          id: this.editing.id,
          name,
          active: this.editing.active,
        }));
      } else {
        await this.client.createCashRegister(create(CreateCashRegisterRequestSchema, { code, name }));
      }
      this.form = { code: '', name: '' };
      this.editing = null;
      await this.load();
    } catch {
      this.errorMessage.set(this.message('saveError'));
    } finally {
      this.busy.set(false);
    }
  }

  protected rename(register: CashRegister): void {
    if (!this.canManage()) return;
    this.editing = register;
    this.form = { code: register.code, name: register.name };
    this.errorMessage.set('');
  }

  protected cancelEdit(): void {
    this.editing = null;
    this.form = { code: '', name: '' };
    this.errorMessage.set('');
  }

  protected async toggle(register: CashRegister): Promise<void> {
    if (!this.canManage()) return;
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      await this.client.updateCashRegister(create(UpdateCashRegisterRequestSchema, {
        id: register.id,
        name: register.name,
        active: !register.active,
      }));
      await this.load();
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
      this.canRead.set(identity.roleCodes.includes('admin') || identity.roleCodes.includes('sales'));
      if (this.canRead()) await this.load();
      else this.loading.set(false);
    } catch {
      this.errorMessage.set(this.message('loadError'));
      this.loading.set(false);
    }
  }

  private async load(): Promise<void> {
    this.loading.set(true);
    try {
      const response = await this.client.listCashRegisters(create(ListCashRegistersRequestSchema, {
        includeInactive: this.canManage(),
      }));
      this.registers.set(response.registers);
    } catch {
      this.errorMessage.set(this.message('loadError'));
    } finally {
      this.loading.set(false);
    }
  }

  private readLocale(): string {
    if (typeof window === 'undefined') return 'pt-BR';
    return new URLSearchParams(window.location.search).get('locale')
      || window.localStorage.getItem('pure-erp.locale')
      || 'pt-BR';
  }
}
