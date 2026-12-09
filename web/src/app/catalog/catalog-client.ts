import { InjectionToken } from '@angular/core';
import { createClient, type Client } from '@connectrpc/connect';
import { CatalogService } from '../gen/stock/v1/catalog_pb';
import { API_TRANSPORT } from '../app';

export const CATALOG_CLIENT = new InjectionToken<Client<typeof CatalogService>>('CATALOG_CLIENT', {
  providedIn: 'root',
  factory: () => createClient(CatalogService, API_TRANSPORT),
});

export const PRODUCT_IMAGE_UPLOADER = new InjectionToken<(file: File) => Promise<string>>('PRODUCT_IMAGE_UPLOADER', {
  providedIn: 'root',
  factory: () => uploadProductImage,
});

export async function uploadProductImage(file: File): Promise<string> {
  await fetch('/api/csrf', { credentials: 'same-origin' });
  const token = document.cookie.split('; ')
    .find(cookie => cookie.startsWith('__Host-pure-erp-csrf='))
    ?.split('=').slice(1).join('=');
  const headers = new Headers();
  if (token) headers.set('X-CSRF-Token', decodeURIComponent(token));
  const body = new FormData();
  body.set('image', file);
  const response = await fetch('/api/uploads/product-images', {
    method: 'POST', credentials: 'same-origin', headers, body,
  });
  if (!response.ok) throw new Error('image upload failed');
  const result = await response.json() as { imageUrl?: string };
  if (!result.imageUrl) throw new Error('image upload response was invalid');
  return result.imageUrl;
}
