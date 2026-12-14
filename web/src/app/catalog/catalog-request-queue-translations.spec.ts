import { describe, expect, it } from 'vitest';
import { catalogRequestQueueLocales, catalogRequestQueueKeys, getCatalogRequestQueueMessage, hasCatalogRequestQueueLocale } from './catalog-request-queue-translations';

describe('catalog request queue translations', () => {
  it('provides every queue message in all supported locales', () => {
    expect(catalogRequestQueueLocales).toHaveLength(25);
    for (const locale of catalogRequestQueueLocales) {
      expect(hasCatalogRequestQueueLocale(locale), locale).toBe(true);
      for (const key of catalogRequestQueueKeys) {
        expect(getCatalogRequestQueueMessage(locale, key), `${locale}.${key}`).not.toBe('');
      }
    }
  });

  it('falls back to English for unsupported locales', () => {
    expect(getCatalogRequestQueueMessage('xx-XX', 'noForecast')).toBe('No forecast');
  });
});
