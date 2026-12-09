import { describe, expect, it } from 'vitest';
import { cashSessionLocales, getCashSessionMessage, hasCashSessionLocale } from './cash-session-translations';

describe('cash session translations', () => {
  it('covers every supported locale with every visible message', () => {
    expect(cashSessionLocales()).toHaveLength(25);
    for (const locale of cashSessionLocales()) {
      expect(hasCashSessionLocale(locale)).toBe(true);
      expect(getCashSessionMessage(locale, 'title').trim()).not.toBe('');
      expect(getCashSessionMessage(locale, 'error').trim()).not.toBe('');
    }
  });

  it('falls back to English for an unknown locale', () => {
    expect(getCashSessionMessage('xx-XX', 'openSession')).toBe('Open session');
  });
});
