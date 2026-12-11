import { describe, expect, it } from 'vitest';
import { create } from '@bufbuild/protobuf';
import { MoneySchema } from './gen/google/type/money_pb';
import { formatMinorUnits, moneyFieldsFromMinorUnits, moneyToMinorUnits, parseMinorUnits } from './money';

describe('money helpers', () => {
  it('parses and formats a locale amount without floating-point conversion', () => {
    const amount = parseMinorUnits('1.234,56', 'BRL', 'pt-BR');
    expect(amount).toBe(123456n);
    expect(formatMinorUnits(amount!, 'BRL', 'pt-BR')).toBe('R$ 1.234,56');
  });

  it('rejects excess fraction digits and negative or mismatched Money values', () => {
    expect(parseMinorUnits('10,501', 'BRL', 'pt-BR')).toBeUndefined();
    expect(moneyToMinorUnits(create(MoneySchema, { currencyCode: 'BRL', units: -1n }), 'BRL', 'pt-BR')).toBeUndefined();
    expect(moneyToMinorUnits(create(MoneySchema, { currencyCode: 'USD', units: 1n }), 'BRL', 'pt-BR')).toBeUndefined();
  });

  it('round-trips zero-scale currencies and exact protobuf nanos', () => {
    const fields = moneyFieldsFromMinorUnits(120n, 'JPY', 'ja-JP');
    expect(fields).toEqual({ currencyCode: 'JPY', units: 120n, nanos: 0 });
    expect(moneyToMinorUnits(create(MoneySchema, fields), 'JPY', 'ja-JP')).toBe(120n);
  });
});
