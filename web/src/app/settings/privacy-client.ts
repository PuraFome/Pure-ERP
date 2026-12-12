import { InjectionToken } from '@angular/core';
import { createClient, type Client } from '@connectrpc/connect';
import { PrivacyService } from '../gen/stock/v1/privacy_pb';
import { API_TRANSPORT } from '../app';

export const PRIVACY_CLIENT = new InjectionToken<Client<typeof PrivacyService>>('PRIVACY_CLIENT', {
  providedIn: 'root',
  factory: () => createClient(PrivacyService, API_TRANSPORT),
});
