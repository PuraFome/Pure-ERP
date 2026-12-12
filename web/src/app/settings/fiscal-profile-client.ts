import { InjectionToken } from '@angular/core';
import { createClient, type Client } from '@connectrpc/connect';
import { API_TRANSPORT } from '../app';
import { FiscalProfileService } from '../gen/stock/v1/fiscal_profile_pb';

export const FISCAL_PROFILE_CLIENT = new InjectionToken<Client<typeof FiscalProfileService>>('FISCAL_PROFILE_CLIENT', {
  providedIn: 'root',
  factory: () => createClient(FiscalProfileService, API_TRANSPORT),
});
