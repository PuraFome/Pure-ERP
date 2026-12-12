import { supportedInterfaceLocales } from '../locale-translations';
import {
  getTermsAcceptanceMessage,
  hasTermsAcceptanceLocale,
  termsAcceptanceLocales,
  termsAcceptanceTranslationKeys,
} from './terms-acceptance-translations';

describe('terms acceptance translations', () => {
  it('provides every UX message for all 25 supported locales', () => {
    expect([...termsAcceptanceLocales()].sort()).toEqual([...supportedInterfaceLocales].sort());
    for (const locale of supportedInterfaceLocales) {
      expect(hasTermsAcceptanceLocale(locale), locale).toBe(true);
      for (const key of termsAcceptanceTranslationKeys) {
        expect(getTermsAcceptanceMessage(locale, key), `${locale}.${key}`).toBeTruthy();
      }
    }
  });

  it('falls back to English for an unsupported locale code', () => {
    expect(getTermsAcceptanceMessage('xx-XX', 'title')).toBe(getTermsAcceptanceMessage('en-GB', 'title'));
  });
});
