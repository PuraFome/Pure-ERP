import { inventoryTranslationKeys, inventoryTranslationLocales, getInventoryMessage } from './inventory-translations';
import { supportedInterfaceLocales } from '../locale-translations';

describe('inventory interface translations', () => {
  it('provides every inventory label for all 25 supported locales', () => {
    expect(inventoryTranslationLocales()).toEqual([...supportedInterfaceLocales]);
    for (const locale of supportedInterfaceLocales) {
      for (const key of inventoryTranslationKeys) {
        expect(getInventoryMessage(locale, key), `${locale}.${key}`).toBeTruthy();
      }
    }
  });
});
