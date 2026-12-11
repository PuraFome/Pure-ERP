import type { Money } from './gen/google/type/money_pb';

export function currencyScale(currency: string, locale = 'en-GB'): number {
  return new Intl.NumberFormat(locale, { style: 'currency', currency }).resolvedOptions().maximumFractionDigits ?? 2;
}

export function formatMinorUnits(minor: bigint, currency: string, locale: string): string {
  const scale = currencyScale(currency, locale);
  const unit = 10n ** BigInt(scale);
  const absolute = minor < 0n ? -minor : minor;
  const whole = absolute / unit;
  const fraction = (absolute % unit).toString().padStart(scale, '0');
  const template = new Intl.NumberFormat(locale, {
    style: 'currency', currency, minimumFractionDigits: scale, maximumFractionDigits: scale,
  }).formatToParts(minor < 0n ? -1 : 0);
  const grouped = new Intl.NumberFormat(locale, { useGrouping: true, maximumFractionDigits: 0 }).format(whole);
  return template.map(part => {
    if (part.type === 'integer') return grouped;
    if (part.type === 'group') return '';
    if (part.type === 'fraction') return fraction;
    return part.value;
  }).join('');
}

export function parseMinorUnits(value: string, currency: string, locale: string): bigint | undefined {
  const raw = value.trim();
  if (!raw) return undefined;
  const parts = new Intl.NumberFormat(locale, { style: 'currency', currency }).formatToParts(12345.6);
  const decimal = parts.find(part => part.type === 'decimal')?.value ?? ',';
  const group = parts.find(part => part.type === 'group')?.value;
  let normalized = raw.replace(/[\s\u00a0\u202f]/g, '');
  if (group) normalized = normalized.split(group).join('');
  if (decimal !== '.') normalized = normalized.replace(decimal, '.');
  const scale = currencyScale(currency, locale);
  const fractionPattern = scale > 0 ? `(?:\\.\\d{1,${scale}})?` : '';
  if (!new RegExp(`^\\d+${fractionPattern}$`).test(normalized)) return undefined;
  const [whole, fraction = ''] = normalized.split('.');
  return BigInt(whole) * (10n ** BigInt(scale)) + BigInt((fraction + '0'.repeat(scale)).slice(0, scale) || '0');
}

export function moneyToMinorUnits(value: Money | undefined, currency: string, locale: string): bigint | undefined {
  if (!value || value.currencyCode !== currency || value.units < 0n || value.nanos < 0 || value.nanos >= 1_000_000_000) return undefined;
  const scale = currencyScale(currency, locale);
  const nanosPerMinorUnit = 10 ** (9 - scale);
  if (value.nanos % nanosPerMinorUnit !== 0) return undefined;
  return value.units * (10n ** BigInt(scale)) + BigInt(value.nanos / nanosPerMinorUnit);
}

export function moneyFieldsFromMinorUnits(minor: bigint, currency: string, locale: string): Pick<Money, 'currencyCode' | 'units' | 'nanos'> {
  if (minor < 0n) throw new RangeError('money amount cannot be negative');
  const scale = currencyScale(currency, locale);
  const unit = 10n ** BigInt(scale);
  const units = minor / unit;
  const fraction = minor % unit;
  const nanos = Number(fraction * (10n ** BigInt(9 - scale)));
  return { currencyCode: currency, units, nanos };
}
