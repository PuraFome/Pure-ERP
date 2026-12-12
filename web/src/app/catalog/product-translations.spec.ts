import { interfaceLocaleOptions } from '../locale-translations';
import { getProductMessage, productTranslationKeys } from './product-translations';

describe('product interface translations', () => {
  it('has every product label in all 25 supported locales', () => {
    for (const locale of interfaceLocaleOptions()) {
      for (const key of productTranslationKeys) {
        expect(getProductMessage(locale.code, key), `${locale.code}.${key}`).toBeTruthy();
      }
    }
  });

  it('explains the optional low-stock threshold in all supported locales', () => {
    for (const locale of interfaceLocaleOptions()) {
      expect(getProductMessage(locale.code, 'thresholdHint'), `${locale.code}.thresholdHint`).toBeTruthy();
    }
  });

  it('labels opt-in public publication in every supported locale', () => {
    for (const locale of interfaceLocaleOptions()) {
      expect(getProductMessage(locale.code, 'publicVisible'), `${locale.code}.publicVisible`).toBeTruthy();
    }
  });

  it('labels PIS and COFINS tax status codes in every supported locale', () => {
    for (const locale of interfaceLocaleOptions()) {
      const pis = getProductMessage(locale.code, 'pisCst');
      const cofins = getProductMessage(locale.code, 'cofinsCst');
      expect(pis, `${locale.code}.pisCst`).toBeTruthy();
      expect(cofins, `${locale.code}.cofinsCst`).toBeTruthy();
      expect(pis).not.toBe(cofins);
    }
  });
});
