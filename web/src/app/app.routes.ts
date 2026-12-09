import { Routes } from '@angular/router';
import { CategoriesPage } from './catalog/categories.page';
import { ProductsPage } from './catalog/products.page';

export const routes: Routes = [
  { path: 'catalog/categories', component: CategoriesPage },
  { path: 'catalog/products', component: ProductsPage },
  { path: '**', redirectTo: '/' },
];
