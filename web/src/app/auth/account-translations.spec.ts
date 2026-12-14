import { hasAccountTranslationsForAllLocales } from './account-translations';
import {
  getAccountShellMessage,
  hasAccountShellTranslationsForAllLocales,
} from './account-shell-translations';

describe('account access translations', () => {
  it('provides the account invitation and recovery messages in every supported locale', () => {
    expect(hasAccountTranslationsForAllLocales()).toBe(true);
    expect(hasAccountShellTranslationsForAllLocales()).toBe(true);
    expect(getAccountShellMessage('pt-BR', 'skipToContent')).toBe(
      'Pular para o conteúdo principal',
    );
    expect(getAccountShellMessage('en-GB', 'skipToContent')).toBe('Skip to main content');
  });
});
