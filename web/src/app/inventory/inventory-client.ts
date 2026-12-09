import { InjectionToken } from '@angular/core';
import { createClient, type Client } from '@connectrpc/connect';
import { API_TRANSPORT } from '../app';
import { InventoryService } from '../gen/stock/v1/inventory_pb';

export const INVENTORY_CLIENT = new InjectionToken<Client<typeof InventoryService>>('INVENTORY_CLIENT', {
  providedIn: 'root',
  factory: () => createClient(InventoryService, API_TRANSPORT),
});
