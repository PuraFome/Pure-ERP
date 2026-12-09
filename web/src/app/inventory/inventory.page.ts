import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { create } from '@bufbuild/protobuf';
import { RouterLink } from '@angular/router';
import { GetCurrentIdentityRequestSchema } from '../gen/stock/v1/health_pb';
import { IDENTITY_CLIENT } from '../app';
import {
  ListMovementsRequestSchema,
  ListStockRequestSchema,
  MovementKind,
  ReconcileStockRequestSchema,
  RecordMovementRequestSchema,
  type StockItem,
  type StockDiscrepancy,
  type StockMovement,
} from '../gen/stock/v1/inventory_pb';
import { getInterfaceMessage } from '../locale-translations';
import { getProductMessage } from '../catalog/product-translations';
import { INVENTORY_CLIENT } from './inventory-client';
import { getInventoryMessage } from './inventory-translations';

type MovementForm = {
  productId: string;
  kind: MovementKind;
  quantity: string;
  countedQuantity: string;
  reason: string;
  sourceReference: string;
};

@Component({
  selector: 'app-inventory-page',
  standalone: true,
  imports: [FormsModule, RouterLink],
  templateUrl: './inventory.page.html',
  styleUrl: './inventory.page.scss',
})
export class InventoryPage {
  private readonly inventory = inject(INVENTORY_CLIENT);
  private readonly identityClient = inject(IDENTITY_CLIENT);
  protected readonly items = signal<StockItem[]>([]);
  protected readonly movements = signal<StockMovement[]>([]);
  protected readonly discrepancies = signal<StockDiscrepancy[]>([]);
  protected readonly reconciled = signal(false);
  protected readonly loading = signal(true);
  protected readonly busy = signal(false);
  protected readonly checking = signal(false);
  protected readonly errorMessage = signal('');
  protected readonly canRecord = signal(false);
  protected readonly isAdmin = signal(false);
  protected readonly locale = signal(this.readLocale());
  protected searchQuery = '';
  protected lowStockOnly = false;
  protected form: MovementForm = this.emptyForm();
  protected readonly movementKinds = MovementKind;

  constructor() {
    void this.initialize();
  }

  protected message(key: Parameters<typeof getInventoryMessage>[1]): string {
    return getInventoryMessage(this.locale(), key);
  }

  protected common(key: Parameters<typeof getProductMessage>[1]): string {
    return getProductMessage(this.locale(), key);
  }

  protected backLabel(): string {
    return getInterfaceMessage(this.locale(), '1515214639919547148') ?? '';
  }

  protected activeLabel(active: boolean): string {
    return active ? this.message('active') : getInterfaceMessage(this.locale(), '914991782064799311') ?? '';
  }

  protected selectedItem(): StockItem | undefined {
    return this.items().find(item => item.product?.id === this.form.productId);
  }

  protected movementLabel(kind: MovementKind): string {
    switch (kind) {
      case MovementKind.OPENING_BALANCE: return this.message('opening');
      case MovementKind.MANUAL_RECEIPT: return this.message('receipt');
      case MovementKind.ADJUSTMENT: return this.message('adjustment');
      default: return '';
    }
  }

  protected formatDelta(value: bigint): string {
    return value > 0n ? `+${value}` : value.toString();
  }

  protected movementDate(movement: StockMovement): Date | null {
    if (!movement.createdAt) return null;
    return new Date(Number(movement.createdAt.seconds) * 1000 + movement.createdAt.nanos / 1_000_000);
  }

  protected async selectProduct(productId: string): Promise<void> {
    this.form.productId = productId;
    await this.loadMovements();
  }

  protected async search(): Promise<void> {
    await this.loadStock();
    await this.loadMovements();
  }

  protected async reconcile(): Promise<void> {
    if (!this.canRecord() || this.checking()) return;
    this.checking.set(true);
    this.reconciled.set(false);
    this.errorMessage.set('');
    try {
      const response = await this.inventory.reconcileStock(create(ReconcileStockRequestSchema));
      this.discrepancies.set(response.discrepancies);
      this.reconciled.set(true);
    } catch {
      this.errorMessage.set(this.common('loadError'));
    } finally {
      this.checking.set(false);
    }
  }

  protected async saveMovement(): Promise<void> {
    if (!this.canRecord() || this.busy()) return;
    const reason = this.form.reason.trim();
    if (!this.form.productId || reason.length < 3) {
      this.errorMessage.set(this.common('saveError'));
      return;
    }
    let quantity = 0n;
    let countedQuantity: bigint | undefined;
    try {
      if (this.form.kind === MovementKind.ADJUSTMENT) {
        if (!/^\d+$/.test(this.form.countedQuantity)) throw new Error('invalid count');
        countedQuantity = BigInt(this.form.countedQuantity);
      } else {
        if (!/^[1-9]\d*$/.test(this.form.quantity)) throw new Error('invalid quantity');
        quantity = BigInt(this.form.quantity);
      }
    } catch {
      this.errorMessage.set(this.common('saveError'));
      return;
    }
    const selected = this.selectedItem();
    if (this.form.kind === MovementKind.ADJUSTMENT && selected
      && countedQuantity! < selected.physicalBalance && !this.isAdmin()) {
      this.errorMessage.set(this.message('adminApproval'));
      return;
    }
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      await this.inventory.recordMovement(create(RecordMovementRequestSchema, {
        productId: this.form.productId,
        kind: this.form.kind,
        quantity,
        ...(countedQuantity === undefined ? {} : { countedQuantity }),
        reason,
        sourceReference: this.form.sourceReference.trim(),
        idempotencyKey: crypto.randomUUID(),
      }));
      this.form = { ...this.form, quantity: '', countedQuantity: '', reason: '', sourceReference: '' };
      await this.loadStock();
      await this.loadMovements();
    } catch {
      this.errorMessage.set(this.common('saveError'));
    } finally {
      this.busy.set(false);
    }
  }

  private async initialize(): Promise<void> {
    try {
      const identity = await this.identityClient.getCurrentIdentity(create(GetCurrentIdentityRequestSchema));
      this.isAdmin.set(identity.roleCodes.includes('admin'));
      this.canRecord.set(identity.roleCodes.includes('admin') || identity.roleCodes.includes('stock'));
      this.locale.set(this.readLocale());
      await this.loadStock();
      await this.loadMovements();
    } catch {
      this.errorMessage.set(this.common('loadError'));
      this.loading.set(false);
    }
  }

  private async loadStock(): Promise<void> {
    this.loading.set(true);
    this.errorMessage.set('');
    try {
      const response = await this.inventory.listStock(create(ListStockRequestSchema, {
        searchQuery: this.searchQuery.trim(), lowStockOnly: this.lowStockOnly, limit: 50, offset: 0,
      }));
      this.items.set(response.items);
      if (!response.items.some(item => item.product?.id === this.form.productId)) {
        this.form.productId = response.items[0]?.product?.id ?? '';
      }
    } catch {
      this.errorMessage.set(this.common('loadError'));
    } finally {
      this.loading.set(false);
    }
  }

  private async loadMovements(): Promise<void> {
    if (!this.form.productId) {
      this.movements.set([]);
      return;
    }
    try {
      const response = await this.inventory.listMovements(create(ListMovementsRequestSchema, {
        productId: this.form.productId, limit: 50, offset: 0,
      }));
      this.movements.set(response.movements);
    } catch {
      this.errorMessage.set(this.common('loadError'));
    }
  }

  private emptyForm(): MovementForm {
    return {
      productId: '', kind: MovementKind.MANUAL_RECEIPT,
      quantity: '', countedQuantity: '', reason: '', sourceReference: '',
    };
  }

  private readLocale(): string {
    if (typeof window === 'undefined') return 'pt-BR';
    return new URLSearchParams(window.location.search).get('locale')
      || window.localStorage.getItem('pure-erp.locale')
      || 'pt-BR';
  }
}
