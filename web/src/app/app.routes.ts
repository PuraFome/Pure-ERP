import { Routes } from '@angular/router';
import { CategoriesPage } from './catalog/categories.page';
import { ProductsPage } from './catalog/products.page';
import { InventoryPage } from './inventory/inventory.page';
import { CashRegistersPage } from './cash/cash-registers.page';

export const routes: Routes = [
  { path: '', pathMatch: 'full', children: [] },
  { path: 'catalog/categories', component: CategoriesPage },
  { path: 'catalog/products', component: ProductsPage },
  { path: 'inventory', component: InventoryPage },
  { path: 'settings/cash-registers', component: CashRegistersPage },
  { path: '**', redirectTo: '/' },
];
