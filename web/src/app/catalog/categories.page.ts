import { Component, inject, signal } from '@angular/core';
import type { LocalizeFn } from '@angular/localize/init';
import { FormsModule } from '@angular/forms';
import { create } from '@bufbuild/protobuf';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { RouterLink } from '@angular/router';
import { IDENTITY_CLIENT } from '../app';
import {
  CreateCategoryRequestSchema,
  ListCategoriesRequestSchema,
  UpdateCategoryRequestSchema,
  type Category,
} from '../gen/stock/v1/catalog_pb';
import { GetCurrentIdentityRequestSchema } from '../gen/stock/v1/health_pb';
import { CATALOG_CLIENT } from './catalog-client';

declare const $localize: LocalizeFn;

@Component({
  selector: 'app-categories-page',
  standalone: true,
  imports: [FormsModule, MatButtonModule, MatFormFieldModule, MatInputModule, RouterLink],
  templateUrl: './categories.page.html',
  styleUrl: './categories.page.scss',
})
export class CategoriesPage {
  private readonly catalog = inject(CATALOG_CLIENT);
  private readonly identityClient = inject(IDENTITY_CLIENT);
  protected readonly categories = signal<Category[]>([]);
  protected readonly canManage = signal(false);
  protected readonly loading = signal(true);
  protected readonly busy = signal(false);
  protected readonly errorMessage = signal('');
  protected categoryName = '';
  protected editing: Category | null = null;
  protected get inactiveLabel(): string { return $localize`Inativar`; }
  protected get activeLabel(): string { return $localize`Ativar`; }
  protected editAriaLabel(name: string): string { return $localize`Editar ${name}`; }
  protected toggleAriaLabel(category: Category): string {
    return category.active ? $localize`Inativar ${category.name}` : $localize`Ativar ${category.name}`;
  }

  constructor() {
    void this.initialize();
  }

  protected async saveCategory(): Promise<void> {
    const name = this.categoryName.trim();
    if (!name || !this.canManage()) return;
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      if (this.editing) {
        await this.catalog.updateCategory(create(UpdateCategoryRequestSchema, {
          id: this.editing.id,
          name,
          active: this.editing.active,
        }));
      } else {
        await this.catalog.createCategory(create(CreateCategoryRequestSchema, { name }));
      }
      this.categoryName = '';
      this.editing = null;
      await this.loadCategories();
    } catch {
      this.errorMessage.set($localize`Não foi possível salvar a categoria. Confira o nome e tente novamente.`);
    } finally {
      this.busy.set(false);
    }
  }

  protected editCategory(category: Category): void {
    if (!this.canManage()) return;
    this.editing = category;
    this.categoryName = category.name;
    this.errorMessage.set('');
  }

  protected cancelEdit(): void {
    this.editing = null;
    this.categoryName = '';
    this.errorMessage.set('');
  }

  protected async toggleCategory(category: Category): Promise<void> {
    if (!this.canManage()) return;
    this.busy.set(true);
    this.errorMessage.set('');
    try {
      await this.catalog.updateCategory(create(UpdateCategoryRequestSchema, {
        id: category.id,
        name: category.name,
        active: !category.active,
      }));
      await this.loadCategories();
    } catch {
      this.errorMessage.set($localize`Não foi possível alterar o estado da categoria.`);
    } finally {
      this.busy.set(false);
    }
  }

  private async initialize(): Promise<void> {
    try {
      const identity = await this.identityClient.getCurrentIdentity(create(GetCurrentIdentityRequestSchema));
      this.canManage.set(identity.roleCodes.includes('admin') || identity.roleCodes.includes('stock'));
      await this.loadCategories();
    } catch {
      this.errorMessage.set($localize`Não foi possível carregar as categorias.`);
      this.loading.set(false);
    }
  }

  private async loadCategories(): Promise<void> {
    this.loading.set(true);
    try {
      const response = await this.catalog.listCategories(create(ListCategoriesRequestSchema, {
        includeInactive: this.canManage(),
      }));
      this.categories.set(response.categories);
    } catch {
      this.errorMessage.set($localize`Não foi possível carregar as categorias.`);
    } finally {
      this.loading.set(false);
    }
  }
}
