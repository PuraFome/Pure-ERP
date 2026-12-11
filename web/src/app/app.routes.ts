import { Routes } from '@angular/router';
import { CategoriesPage } from './catalog/categories.page';
import { ProductsPage } from './catalog/products.page';
import { InventoryPage } from './inventory/inventory.page';
import { CashRegistersPage } from './cash/cash-registers.page';
import { CashSessionPage } from './cash/cash-session.page';
import { SalesPage } from './sales/sales.page';
import { ReportsPage } from './reports/reports.page';
import { PublicCatalogPage } from './public-catalog/public-catalog.page';

export const routes: Routes = [
  { path: '', pathMatch: 'full', children: [] },
  { path: 'catalog/categories', component: CategoriesPage },
  { path: 'catalog/products', component: ProductsPage },
  { path: 'inventory', component: InventoryPage },
  { path: 'settings/cash-registers', component: CashRegistersPage },
  { path: 'cash', component: CashSessionPage },
  { path: 'sales', component: SalesPage },
  { path: 'reports', component: ReportsPage },
  { path: 'store/:slug', component: PublicCatalogPage },
  { path: '**', redirectTo: '/' },
];
