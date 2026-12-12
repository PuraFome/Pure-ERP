import { describe, expect, it } from 'vitest';
import { supportedInterfaceLocales } from '../locale-translations';
import { getSalesMessage, hasSalesLocale, salesLocales } from './sales-translations';

describe('sales translations', () => {
  it('provides non-empty messages for every supported interface locale', () => {
    expect(salesLocales()).toEqual(supportedInterfaceLocales);
    for (const locale of salesLocales()) {
      expect(hasSalesLocale(locale)).toBe(true);
      expect(getSalesMessage(locale, 'title').length).toBeGreaterThan(0);
      expect(getSalesMessage(locale, 'confirmPrice').length).toBeGreaterThan(0);
      expect(getSalesMessage(locale, 'searchHint').length).toBeGreaterThan(0);
      expect(getSalesMessage(locale, 'fiscalMarketNotice').length).toBeGreaterThan(0);
      expect(getSalesMessage(locale, 'fiscalError').length).toBeGreaterThan(0);
    }
    expect(getSalesMessage('pt-BR', 'searchHint')).toBe('Nome, SKU ou código de barras');
    expect(getSalesMessage('en-GB', 'searchHint')).toBe('Name, SKU or barcode');
  });
});
