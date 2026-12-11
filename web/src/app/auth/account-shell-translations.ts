import { supportedInterfaceLocales } from '../locale-translations';

type ShellKey = 'access' | 'forgotPassword';
const keys: ShellKey[] = ['access', 'forgotPassword'];
const rows: Record<string, string[]> = {
  'pt-BR': ['Acessos', 'Esqueci minha senha'],
  'bg-BG': ['Достъп', 'Забравена парола'],
  'hr-HR': ['Pristup', 'Zaboravljena lozinka'],
  'cs-CZ': ['Přístupy', 'Zapomenuté heslo'],
  'da-DK': ['Adgang', 'Glemt adgangskode'],
  'nl-NL': ['Toegang', 'Wachtwoord vergeten'],
  'en-GB': ['Access', 'Forgot password'],
  'et-EE': ['Juurdepääs', 'Unustasin parooli'],
  'fi-FI': ['Käyttöoikeudet', 'Unohdin salasanan'],
  'fr-FR': ['Accès', 'Mot de passe oublié'],
  'de-DE': ['Zugriff', 'Passwort vergessen'],
  'el-GR': ['Πρόσβαση', 'Ξέχασα τον κωδικό'],
  'hu-HU': ['Hozzáférés', 'Elfelejtett jelszó'],
  'ga-IE': ['Rochtain', 'Pasfhocal dearmadta'],
  'it-IT': ['Accessi', 'Password dimenticata'],
  'lv-LV': ['Piekļuve', 'Aizmirsu paroli'],
  'lt-LT': ['Prieiga', 'Pamiršau slaptažodį'],
  'mt-MT': ['Aċċess', 'Insejt il-password'],
  'pl-PL': ['Dostęp', 'Nie pamiętam hasła'],
  'pt-PT': ['Acessos', 'Esqueci-me da palavra-passe'],
  'ro-RO': ['Acces', 'Am uitat parola'],
  'sk-SK': ['Prístupy', 'Zabudnuté heslo'],
  'sl-SI': ['Dostopi', 'Pozabljeno geslo'],
  'es-ES': ['Accesos', 'He olvidado la contraseña'],
  'sv-SE': ['Åtkomst', 'Glömt lösenord'],
};

export function getAccountShellMessage(locale: string, key: ShellKey): string {
  return (rows[locale] ?? rows['en-GB'])[keys.indexOf(key)];
}

export function hasAccountShellTranslationsForAllLocales(): boolean {
  return supportedInterfaceLocales.every(locale => rows[locale]?.length === keys.length);
}
