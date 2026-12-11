import { InjectionToken } from '@angular/core';
import { createClient, type Client } from '@connectrpc/connect';
import { API_TRANSPORT } from '../app';
import { SalesService } from '../gen/stock/v1/sales_pb';

export const SALES_CLIENT = new InjectionToken<Client<typeof SalesService>>('SALES_CLIENT', {
  providedIn: 'root',
  factory: () => createClient(SalesService, API_TRANSPORT),
});
