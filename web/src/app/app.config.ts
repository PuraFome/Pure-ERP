import { ApplicationConfig, LOCALE_ID, provideBrowserGlobalErrorListeners } from '@angular/core';
import { provideRouter } from '@angular/router';
import { routes } from './app.routes';

export const appConfig: ApplicationConfig = {
  providers: [
    { provide: LOCALE_ID, useFactory: () => new URLSearchParams(window.location.search).get('locale') ?? window.localStorage.getItem('pure-erp.locale') ?? 'pt-BR' },
    provideBrowserGlobalErrorListeners(),
    provideRouter(routes)
  ]
};
