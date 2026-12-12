import { catalogRequestAdminLocales, getCatalogPrivacyDisableMessage, getCatalogRequestAdminMessage, hasCatalogRequestAdminLocale } from './catalog-request-admin-translations';

describe('catalog request administration copy', () => {
  it('provides privacy and queue messages in every supported locale', () => {
    expect(catalogRequestAdminLocales()).toHaveLength(25);
    for (const locale of catalogRequestAdminLocales()) {
      expect(hasCatalogRequestAdminLocale(locale), locale).toBe(true);
      expect(getCatalogPrivacyDisableMessage(locale), `${locale}.disableRequests`).toBeTruthy();
      for (const key of [
        'title','intro','loading','noAccess','controller','contact','noticeUrl','noticeVersion','effectiveAt','retentionDays','retentionHelp','warning','save','saving','saved','loadError','saveError',
        'queueTitle','queueIntro','queueLoading','queueNoAccess','queueEmpty','product','quantity','customer','contactValue','noticeVersionValue','createdAt','retentionUntil','expired','new','inProgress','closed','canceled','update','updated','queueLoadError','updateError',
      ] as const) {
        expect(getCatalogRequestAdminMessage(locale, key), `${locale}.${key}`).toBeTruthy();
      }
    }
  });
});
