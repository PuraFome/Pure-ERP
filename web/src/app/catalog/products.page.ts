import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { create } from '@bufbuild/protobuf';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { RouterLink } from '@angular/router';
import { MoneySchema } from '../gen/google/type/money_pb';
import { GetCurrentIdentityRequestSchema } from '../gen/stock/v1/health_pb';
import { IDENTITY_CLIENT } from '../app';
import { getInterfaceMessage } from '../locale-translations';
import {
  CreateProductRequestSchema,
  DeactivateProductRequestSchema,
  ListCategoriesRequestSchema,
  ListProductsRequestSchema,
  SetProductPriceRequestSchema,
  UpdateProductRequestSchema,
  type Category,
  type Product,
} from '../gen/stock/v1/catalog_pb';
import { CATALOG_CLIENT, PRODUCT_IMAGE_UPLOADER } from './catalog-client';
import { getProductMessage } from './product-translations';

type ProductForm = {
  sku: string;
  barcode: string;
  name: string;
  description: string;
  contentLocale: string;
  categoryId: string;
  salePrice: string;
  lowStockThreshold: string | number;
  publicVisible: boolean;
};

@Component({
  selector: 'app-products-page',
  standalone: true,
  imports: [FormsModule, MatButtonModule, MatFormFieldModule, MatInputModule, MatSelectModule, RouterLink],
  templateUrl: './products.page.html',
  styleUrl: './products.page.scss',
})
export class ProductsPage {
  private readonly catalog = inject(CATALOG_CLIENT);
  private readonly identityClient = inject(IDENTITY_CLIENT);
  private readonly imageUploader = inject(PRODUCT_IMAGE_UPLOADER);
  protected readonly products = signal<Product[]>([]);
  protected readonly categories = signal<Category[]>([]);
  protected readonly loading = signal(true);
  protected readonly busy = signal(false);
  protected readonly errorMessage = signal('');
  protected readonly canManage = signal(false);
  protected readonly canChangePrice = signal(false);
  protected readonly locale = signal(this.readInterfaceLocale());
  protected readonly contentLocale = signal('pt-BR');
  protected readonly currency = signal('BRL');
  protected searchQuery = '';
  protected categoryFilter = '';
  protected editing: Product | null = null;
  protected priceTarget: Product | null = null;
  protected selectedImage: File | null = null;
  protected imageError = '';
  protected priceValue = '';
  protected productForm: ProductForm = this.emptyForm();

  constructor() {
    void this.initialize();
  }

  protected message(key: Parameters<typeof getProductMessage>[1]): string {
    return getProductMessage(this.locale(), key);
  }

  protected backLabel(): string { return this.generalMessage('1515214639919547148'); }
  protected saveChangesLabel(): string { return this.generalMessage('3342869446480915530'); }
  protected cancelLabel(): string { return this.generalMessage('6402951927316857780'); }
  protected inactiveLabel(): string { return this.generalMessage('914991782064799311'); }
  protected editActionLabel(): string { return this.generalMessage('5324892388519202446').replace(' {$PH}', ''); }
  protected deactivateActionLabel(): string { return this.generalMessage('4010614574335330718'); }
  protected editLabel(name: string): string { return this.generalMessage('5324892388519202446').replace('{$PH}', name); }
  protected deactivateLabel(name: string): string { return this.generalMessage('6966758020830507755').replace('{$PH}', name); }
  protected activateLabel(name: string): string { return this.generalMessage('1607968336176762725').replace('{$PH}', name); }
  protected activateActionLabel(): string { return this.generalMessage('5821009506812011726'); }

  protected async search(): Promise<void> {
    await this.loadProducts();
  }

  protected async filterCategory(): Promise<void> {
    await this.loadProducts();
  }

  protected editProduct(product: Product): void {
    if (!this.canManage()) return;
    this.editing = product;
    this.selectedImage = null;
    this.imageError = '';
    this.productForm = {
      sku: product.sku,
      barcode: product.barcode,
      name: product.name,
      description: product.description,
      contentLocale: product.contentLocale,
      categoryId: product.categoryId,
      salePrice: this.moneyInput(product.salePrice),
      lowStockThreshold: product.lowStockThreshold?.toString() ?? '',
      publicVisible: product.publicVisible,
    };
  }

  protected cancelEdit(): void {
    this.editing = null;
    this.selectedImage = null;
    this.productForm = this.emptyForm();
    this.errorMessage.set('');
    this.imageError = '';
  }

  protected onImageSelected(event: Event): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0] ?? null;
    this.imageError = '';
    this.selectedImage = null;
    if (!file) return;
    const allowed = ['image/jpeg', 'image/png', 'image/webp'].includes(file.type);
    if (!allowed || file.size > 5 * 1024 * 1024) {
      this.imageError = this.message('imageHint');
      input.value = '';
      return;
    }
    this.selectedImage = file;
  }

  protected async saveProduct(): Promise<void> {
    if (!this.canManage()) return;
    this.errorMessage.set('');
    let salePrice;
    try {
      salePrice = this.parseMoney(this.productForm.salePrice);
    } catch {
      this.errorMessage.set(this.message('saveError'));
      return;
    }
    this.busy.set(true);
    try {
      let imageUrl = this.editing?.imageUrl ?? '';
      if (this.selectedImage) imageUrl = await this.imageUploader(this.selectedImage);
      if (this.editing) {
        await this.catalog.updateProduct(create(UpdateProductRequestSchema, {
          id: this.editing.id,
          sku: this.productForm.sku,
          barcode: this.productForm.barcode,
          name: this.productForm.name,
          description: this.productForm.description,
          contentLocale: this.productForm.contentLocale || this.contentLocale(),
          categoryId: this.productForm.categoryId,
          ...this.stockThresholdField(),
          imageUrl,
          active: this.editing.active,
          publicVisible: this.productForm.publicVisible,
        }));
        if (this.canChangePrice() && this.moneyInput(this.editing.salePrice) !== this.productForm.salePrice) {
          await this.catalog.setProductPrice(create(SetProductPriceRequestSchema, { id: this.editing.id, salePrice }));
        }
      } else {
        await this.catalog.createProduct(create(CreateProductRequestSchema, {
          sku: this.productForm.sku,
          barcode: this.productForm.barcode,
          name: this.productForm.name,
          description: this.productForm.description,
          contentLocale: this.productForm.contentLocale || this.contentLocale(),
          categoryId: this.productForm.categoryId,
          ...this.stockThresholdField(),
          imageUrl,
          salePrice,
          publicVisible: this.productForm.publicVisible,
        }));
      }
      this.cancelEdit();
      await this.loadProducts();
    } catch {
      this.errorMessage.set(this.message('saveError'));
    } finally {
      this.busy.set(false);
    }
  }

  protected startPriceChange(product: Product): void {
    if (!this.canChangePrice()) return;
    this.priceTarget = product;
    this.priceValue = this.moneyInput(product.salePrice);
    this.errorMessage.set('');
  }

  protected async savePrice(): Promise<void> {
    if (!this.canChangePrice() || !this.priceTarget) return;
    let salePrice;
    try {
      salePrice = this.parseMoney(this.priceValue);
    } catch {
      this.errorMessage.set(this.message('saveError'));
      return;
    }
    this.busy.set(true);
    try {
      await this.catalog.setProductPrice(create(SetProductPriceRequestSchema, { id: this.priceTarget.id, salePrice }));
      this.priceTarget = null;
      await this.loadProducts();
    } catch {
      this.errorMessage.set(this.message('saveError'));
    } finally {
      this.busy.set(false);
    }
  }

  protected async deactivate(product: Product): Promise<void> {
    if (!this.canManage()) return;
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      await this.catalog.deactivateProduct(create(DeactivateProductRequestSchema, { id: product.id }));
      await this.loadProducts();
    } catch {
      this.errorMessage.set(this.message('saveError'));
    } finally {
      this.busy.set(false);
    }
  }

  protected async activate(product: Product): Promise<void> {
    if (!this.canManage() || product.active) return;
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      await this.catalog.updateProduct(create(UpdateProductRequestSchema, {
        id: product.id,
        sku: product.sku,
        barcode: product.barcode,
        name: product.name,
        description: product.description,
        contentLocale: product.contentLocale,
        categoryId: product.categoryId,
        ...(product.lowStockThreshold === undefined ? {} : { lowStockThreshold: product.lowStockThreshold }),
        imageUrl: product.imageUrl,
        active: true,
      }));
      await this.loadProducts();
    } catch {
      this.errorMessage.set(this.message('saveError'));
    } finally {
      this.busy.set(false);
    }
  }

  protected displayPrice(product: Product): string {
    const amount = Number(product.salePrice?.units ?? 0) + Number(product.salePrice?.nanos ?? 0) / 1_000_000_000;
    try {
      return new Intl.NumberFormat(this.locale(), { style: 'currency', currency: this.currency() }).format(amount);
    } catch {
      return `${this.currency()} ${amount.toFixed(2)}`;
    }
  }

  protected displayThreshold(product: Product): string {
    return product.lowStockThreshold?.toString() ?? '—';
  }

  private stockThresholdField(): { lowStockThreshold?: bigint } {
    const value = String(this.productForm.lowStockThreshold ?? '').trim();
    return value === '' ? {} : { lowStockThreshold: BigInt(value) };
  }

  private async initialize(): Promise<void> {
    try {
      const identity = await this.identityClient.getCurrentIdentity(create(GetCurrentIdentityRequestSchema));
      this.canManage.set(identity.roleCodes.includes('admin') || identity.roleCodes.includes('stock'));
      this.canChangePrice.set(identity.roleCodes.includes('admin'));
      this.contentLocale.set(identity.defaultLocale || 'pt-BR');
      this.currency.set(identity.currencyCode || 'BRL');
      const [categoryResponse] = await Promise.all([
        this.catalog.listCategories(create(ListCategoriesRequestSchema, { includeInactive: false })),
        this.loadProducts(),
      ]);
      this.categories.set(categoryResponse.categories);
    } catch {
      this.errorMessage.set(this.message('loadError'));
      this.loading.set(false);
    }
  }

  private async loadProducts(): Promise<void> {
    this.loading.set(true);
    try {
      const response = await this.catalog.listProducts(create(ListProductsRequestSchema, {
        includeInactive: this.canManage(),
        limit: 50,
        offset: 0,
        searchQuery: this.searchQuery.trim(),
        categoryId: this.categoryFilter,
      }));
      this.products.set(response.products);
    } catch {
      this.errorMessage.set(this.message('loadError'));
    } finally {
      this.loading.set(false);
    }
  }

  private parseMoney(value: string) {
    const match = /^\s*(\d+)(?:[.,](\d+))?\s*$/.exec(value);
    if (!match) throw new Error('invalid money');
    const scale = new Intl.NumberFormat(this.locale(), { style: 'currency', currency: this.currency() }).resolvedOptions().maximumFractionDigits;
    const fraction = match[2] ?? '';
    if (fraction.length > (scale ?? 2)) throw new Error('too many decimals');
    return create(MoneySchema, {
      currencyCode: this.currency(),
      units: BigInt(match[1]),
      nanos: Number(fraction.padEnd(9, '0')),
    });
  }

  private moneyInput(value?: Product['salePrice']): string {
    const units = value?.units?.toString() ?? '0';
    const nanos = (value?.nanos ?? 0).toString().padStart(9, '0');
    const scale = new Intl.NumberFormat(this.locale(), { style: 'currency', currency: this.currency() }).resolvedOptions().maximumFractionDigits;
    const fraction = nanos.slice(0, scale ?? 2).replace(/0+$/, '');
    return fraction ? `${units}.${fraction}` : units;
  }

  private emptyForm(): ProductForm {
    return { sku: '', barcode: '', name: '', description: '', contentLocale: '', categoryId: '', salePrice: '', lowStockThreshold: '', publicVisible: false };
  }

  private generalMessage(id: string): string {
    return getInterfaceMessage(this.locale(), id) ?? '';
  }

  private readInterfaceLocale(): string {
    if (typeof window === 'undefined') return 'pt-BR';
    return new URLSearchParams(window.location.search).get('locale')
      || window.localStorage.getItem('pure-erp.locale')
      || 'pt-BR';
  }
}
