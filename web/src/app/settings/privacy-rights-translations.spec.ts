import { supportedInterfaceLocales } from '../locale-translations';
import {
  getPrivacyRightsMessage,
  hasPrivacyRightsLocale,
  privacyRightsLocales,
  privacyRightsTranslationKeys,
} from './privacy-rights-translations';

describe('privacy rights translations', () => {
  it('provides every privacy rights label in all 25 supported locales', () => {
    expect([...privacyRightsLocales()].sort()).toEqual([...supportedInterfaceLocales].sort());
    for (const locale of supportedInterfaceLocales) {
      expect(hasPrivacyRightsLocale(locale), locale).toBe(true);
      for (const key of privacyRightsTranslationKeys) {
        expect(getPrivacyRightsMessage(locale, key), `${locale}.${key}`).toBeTruthy();
      }
    }
  });

  it('falls back to English for unknown locale codes', () => {
    expect(getPrivacyRightsMessage('xx-XX', 'title')).toBe(getPrivacyRightsMessage('en-GB', 'title'));
  });
});
