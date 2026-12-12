import { Routes } from '@angular/router';
import { CategoriesPage } from './catalog/categories.page';
import { ProductsPage } from './catalog/products.page';
import { InventoryPage } from './inventory/inventory.page';
import { CashRegistersPage } from './cash/cash-registers.page';
import { CashSessionPage } from './cash/cash-session.page';
import { SalesPage } from './sales/sales.page';
import { ReportsPage } from './reports/reports.page';
import { PublicCatalogPage } from './public-catalog/public-catalog.page';
import { FiscalProfilePage } from './settings/fiscal-profile.page';
import { PrivacyPage } from './settings/privacy.page';
import { PrivacyRightsPage } from './settings/privacy-rights.page';
import { CatalogRequestsPage } from './catalog/catalog-requests.page';
import { FiscalDemoPage } from './fiscal-demo/fiscal-demo.page';

export const routes: Routes = [
  { path: '', pathMatch: 'full', children: [] },
  { path: 'catalog/categories', component: CategoriesPage },
  { path: 'catalog/products', component: ProductsPage },
  { path: 'catalog/requests', component: CatalogRequestsPage },
  { path: 'inventory', component: InventoryPage },
  { path: 'settings/cash-registers', component: CashRegistersPage },
  { path: 'settings/fiscal-profile', component: FiscalProfilePage },
  { path: 'settings/privacy', component: PrivacyPage },
  { path: 'settings/privacy/rights', component: PrivacyRightsPage },
  { path: 'cash', component: CashSessionPage },
  { path: 'sales', component: SalesPage },
  { path: 'fiscal-demo', component: FiscalDemoPage },
  { path: 'reports', component: ReportsPage },
  { path: 'settings/access', loadComponent: () => import('./auth/access.page').then(m => m.AccessPage) },
  { path: 'invite/:tenantId', loadComponent: () => import('./auth/invite.page').then(m => m.InvitePage) },
  { path: 'reset-password', loadComponent: () => import('./auth/recovery.page').then(m => m.RecoveryPage) },
  { path: 'store/:slug', component: PublicCatalogPage },
  { path: '**', redirectTo: '/' },
];
