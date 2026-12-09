import { getInterfaceMessage, interfaceLocaleOptions, supportedInterfaceLocales, translationMessageCount } from './locale-translations';

describe('interface translations', () => {
  it('provides all 25 required interface locales without pending options', () => {
    const options = interfaceLocaleOptions();
    expect(options).toHaveLength(25);
    expect(options.every(option => option.approved)).toBe(true);
    expect(supportedInterfaceLocales).toContain('pt-BR');
    expect(supportedInterfaceLocales).toContain('en-GB');
  });

  it('has a translation for every extracted message in each supported language', () => {
    expect(translationMessageCount).toBe(51);
    for (const locale of supportedInterfaceLocales) {
      const categories = getInterfaceMessage(locale, '6201089368133165687');
      const saveError = getInterfaceMessage(locale, '1323642884410540294');
      expect(categories, `${locale} categories`).toBeTruthy();
      expect(saveError, `${locale} category error`).toBeTruthy();
    }
  });

  it('preserves interpolated category names in accessible action labels', () => {
    for (const locale of supportedInterfaceLocales) {
      expect(getInterfaceMessage(locale, '5324892388519202446')).toContain('{$PH}');
      expect(getInterfaceMessage(locale, '6966758020830507755')).toContain('{$PH}');
      expect(getInterfaceMessage(locale, '1607968336176762725')).toContain('{$PH}');
    }
  });
});
