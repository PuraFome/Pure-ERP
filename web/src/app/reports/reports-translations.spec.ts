import { getReportsMessage, hasReportsTranslationsForAllLocales, reportsLocales } from './reports-translations';

describe('reports translations', () => {
  it('provides every report label for all 25 supported locales', () => {
    expect(reportsLocales()).toHaveLength(25);
    expect(hasReportsTranslationsForAllLocales()).toBe(true);
    for (const locale of reportsLocales()) {
      expect(getReportsMessage(locale, 'title')).toBeTruthy();
      expect(getReportsMessage(locale, 'exportError')).toBeTruthy();
    }
  });

  it('falls back to English for an unsupported locale', () => {
    expect(getReportsMessage('xx-XX', 'title')).toBe('Reports');
  });
});
