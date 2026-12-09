import { bootstrapApplication } from '@angular/platform-browser';
import { appConfig } from './app/app.config';
import { App } from './app/app';
import { loadInterfaceLocale, supportedInterfaceLocales } from './app/locale-translations';

const requestedLocale = new URLSearchParams(window.location.search).get('locale')
  ?? window.localStorage.getItem('pure-erp.locale')
  ?? 'pt-BR';
const locale = (supportedInterfaceLocales as readonly string[]).includes(requestedLocale) ? requestedLocale : 'pt-BR';
window.localStorage.setItem('pure-erp.locale', locale);
loadInterfaceLocale(locale);

bootstrapApplication(App, appConfig)
  .catch((err) => console.error(err));
