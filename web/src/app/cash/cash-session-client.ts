import { InjectionToken } from '@angular/core';
import { createClient, type Client } from '@connectrpc/connect';
import { API_TRANSPORT } from '../app';
import { CashSessionService } from '../gen/stock/v1/cash_session_pb';

export const CASH_SESSION_CLIENT = new InjectionToken<Client<typeof CashSessionService>>('CASH_SESSION_CLIENT', {
  providedIn: 'root',
  factory: () => createClient(CashSessionService, API_TRANSPORT),
});
