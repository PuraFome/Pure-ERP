import { hasAccountTranslationsForAllLocales } from './account-translations';
import { hasAccountShellTranslationsForAllLocales } from './account-shell-translations';

describe('account access translations', () => {
  it('provides the account invitation and recovery messages in every supported locale', () => {
    expect(hasAccountTranslationsForAllLocales()).toBe(true);
    expect(hasAccountShellTranslationsForAllLocales()).toBe(true);
  });
});
