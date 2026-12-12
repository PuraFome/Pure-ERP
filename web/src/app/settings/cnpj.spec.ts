import { isValidCnpj, normalizeCnpj } from './cnpj';

describe('CNPJ alphanumeric check digits', () => {
  it.each([
    '12ABC34501DE35',
    '11222333000181',
  ])('accepts valid CNPJ %s', value => {
    expect(isValidCnpj(value)).toBe(true);
  });

  it.each([
    '12ABC34501DE34',
    '12ABC34501DE3A',
    '12ABC34501DE3',
    'AAAAAAAAAAAA00',
    '12abc34501de34',
  ])('rejects invalid CNPJ %s', value => {
    expect(isValidCnpj(value)).toBe(false);
  });

  it('normalizes surrounding whitespace and letters to uppercase', () => {
    expect(normalizeCnpj('  12abc34501de35  ')).toBe('12ABC34501DE35');
    expect(isValidCnpj('  12abc34501de35  ')).toBe(true);
  });
});
