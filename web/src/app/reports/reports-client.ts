import { InjectionToken } from '@angular/core';
import { createClient, type Client } from '@connectrpc/connect';
import { API_TRANSPORT } from '../app';
import { ReportsService } from '../gen/stock/v1/reports_pb';

export const REPORTS_CLIENT = new InjectionToken<Client<typeof ReportsService>>('REPORTS_CLIENT', {
  providedIn: 'root',
  factory: () => createClient(ReportsService, API_TRANSPORT),
});
