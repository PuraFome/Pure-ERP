import { supportedInterfaceLocales } from './locale-translations';
import { getUnsavedChangesMessage, hasUnsavedChangesTranslationsForAllLocales } from './unsaved-changes-translations';

describe('unsaved changes translations', () => {
  it('provides a non-empty warning for every supported locale', () => {
    expect(supportedInterfaceLocales).toHaveLength(25);
    expect(hasUnsavedChangesTranslationsForAllLocales()).toBe(true);
    for (const locale of supportedInterfaceLocales) {
      expect(getUnsavedChangesMessage(locale), locale).toMatch(/\S/);
    }
  });

  it('falls back to English for an unknown locale', () => {
    expect(getUnsavedChangesMessage('xx-XX')).toBe(getUnsavedChangesMessage('en-GB'));
  });
});
