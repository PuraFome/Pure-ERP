import { catalogRequestFormLocales, getCatalogRequestFormMessage, hasCatalogRequestFormLocale } from './catalog-request-translations';

describe('public catalogue request copy', () => {
  it('provides every request message in each supported locale', () => {
    expect(catalogRequestFormLocales()).toHaveLength(25);
    for (const locale of catalogRequestFormLocales()) {
      expect(hasCatalogRequestFormLocale(locale), locale).toBe(true);
      for (const key of ['requestButton','requestTitle','customerName','contact','quantity','send','sending','received','disclaimer','error'] as const) {
        expect(getCatalogRequestFormMessage(locale, key), `${locale}.${key}`).toBeTruthy();
      }
    }
  });
});
