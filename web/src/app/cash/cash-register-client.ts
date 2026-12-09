import { InjectionToken } from '@angular/core';
import { createClient, type Client } from '@connectrpc/connect';
import { API_TRANSPORT } from '../app';
import { CashRegisterService } from '../gen/stock/v1/cash_register_pb';

export const CASH_REGISTER_CLIENT = new InjectionToken<Client<typeof CashRegisterService>>('CASH_REGISTER_CLIENT', {
  providedIn: 'root',
  factory: () => createClient(CashRegisterService, API_TRANSPORT),
});
