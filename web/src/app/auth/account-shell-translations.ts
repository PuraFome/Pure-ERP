import { supportedInterfaceLocales } from '../locale-translations';

type ShellKey = 'access' | 'forgotPassword' | 'skipToContent';
const keys: ShellKey[] = ['access', 'forgotPassword', 'skipToContent'];
const rows: Record<string, string[]> = {
  'pt-BR': ['Acessos', 'Esqueci minha senha', 'Pular para o conteúdo principal'],
  'bg-BG': ['Достъп', 'Забравена парола', 'Към основното съдържание'],
  'hr-HR': ['Pristup', 'Zaboravljena lozinka', 'Prijeđi na glavni sadržaj'],
  'cs-CZ': ['Přístupy', 'Zapomenuté heslo', 'Přejít na hlavní obsah'],
  'da-DK': ['Adgang', 'Glemt adgangskode', 'Gå til hovedindhold'],
  'nl-NL': ['Toegang', 'Wachtwoord vergeten', 'Ga naar hoofdinhoud'],
  'en-GB': ['Access', 'Forgot password', 'Skip to main content'],
  'et-EE': ['Juurdepääs', 'Unustasin parooli', 'Liigu põhisisu juurde'],
  'fi-FI': ['Käyttöoikeudet', 'Unohdin salasanan', 'Siirry pääsisältöön'],
  'fr-FR': ['Accès', 'Mot de passe oublié', 'Aller au contenu principal'],
  'de-DE': ['Zugriff', 'Passwort vergessen', 'Zum Hauptinhalt springen'],
  'el-GR': ['Πρόσβαση', 'Ξέχασα τον κωδικό', 'Μετάβαση στο κύριο περιεχόμενο'],
  'hu-HU': ['Hozzáférés', 'Elfelejtett jelszó', 'Ugrás a fő tartalomra'],
  'ga-IE': ['Rochtain', 'Pasfhocal dearmadta', 'Léim chuig an bpríomhábhar'],
  'it-IT': ['Accessi', 'Password dimenticata', 'Vai al contenuto principale'],
  'lv-LV': ['Piekļuve', 'Aizmirsu paroli', 'Pāriet uz galveno saturu'],
  'lt-LT': ['Prieiga', 'Pamiršau slaptažodį', 'Pereiti prie pagrindinio turinio'],
  'mt-MT': ['Aċċess', 'Insejt il-password', 'Aqbeż għall-kontenut ewlieni'],
  'pl-PL': ['Dostęp', 'Nie pamiętam hasła', 'Przejdź do głównej treści'],
  'pt-PT': ['Acessos', 'Esqueci-me da palavra-passe', 'Saltar para o conteúdo principal'],
  'ro-RO': ['Acces', 'Am uitat parola', 'Salt la conținutul principal'],
  'sk-SK': ['Prístupy', 'Zabudnuté heslo', 'Prejsť na hlavný obsah'],
  'sl-SI': ['Dostopi', 'Pozabljeno geslo', 'Preskoči na glavno vsebino'],
  'es-ES': ['Accesos', 'He olvidado la contraseña', 'Saltar al contenido principal'],
  'sv-SE': ['Åtkomst', 'Glömt lösenord', 'Hoppa till huvudinnehållet'],
};

export function getAccountShellMessage(locale: string, key: ShellKey): string {
  return (rows[locale] ?? rows['en-GB'])[keys.indexOf(key)];
}

export function hasAccountShellTranslationsForAllLocales(): boolean {
  return supportedInterfaceLocales.every((locale) => rows[locale]?.length === keys.length);
}
