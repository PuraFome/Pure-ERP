import { InjectionToken } from '@angular/core';
import { createClient, type Client } from '@connectrpc/connect';
import { CatalogService } from '../gen/stock/v1/catalog_pb';
import { API_TRANSPORT } from '../app';

export const CATALOG_REQUESTS_CLIENT = new InjectionToken<Client<typeof CatalogService>>('CATALOG_REQUESTS_CLIENT', {
  providedIn: 'root',
  factory: () => createClient(CatalogService, API_TRANSPORT),
});
