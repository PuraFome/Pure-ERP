import { supportedInterfaceLocales } from './locale-translations';

const messages: Record<string, string> = {
  'pt-BR': 'Há alterações não salvas neste formulário. Deseja continuar e descartá-las?',
  'bg-BG': 'Има незапазени промени във формуляра. Искате ли да продължите и да ги отхвърлите?',
  'hr-HR': 'U ovom obrascu postoje nespremljene promjene. Želite li nastaviti i odbaciti ih?',
  'cs-CZ': 'Tento formulář obsahuje neuložené změny. Chcete pokračovat a zahodit je?',
  'da-DK': 'Der er ændringer i formularen, som ikke er gemt. Vil du fortsætte og kassere dem?',
  'nl-NL': 'Dit formulier bevat niet-opgeslagen wijzigingen. Wil je doorgaan en deze wijzigingen verwijderen?',
  'en-GB': 'This form has unsaved changes. Do you want to continue and discard them?',
  'et-EE': 'Vormil on salvestamata muudatusi. Kas soovite jätkata ja need hüljata?',
  'fi-FI': 'Lomakkeessa on tallentamattomia muutoksia. Haluatko jatkaa ja hylätä ne?',
  'fr-FR': 'Ce formulaire contient des modifications non enregistrées. Voulez-vous continuer et les abandonner ?',
  'de-DE': 'Dieses Formular enthält ungespeicherte Änderungen. Möchten Sie fortfahren und sie verwerfen?',
  'el-GR': 'Η φόρμα περιέχει μη αποθηκευμένες αλλαγές. Θέλετε να συνεχίσετε και να τις απορρίψετε;',
  'hu-HU': 'Az űrlap nem mentett módosításokat tartalmaz. Szeretné folytatni és elvetni őket?',
  'ga-IE': 'Tá athruithe nár sábháladh san fhoirm seo. Ar mhaith leat leanúint ar aghaidh agus iad a chaitheamh uait?',
  'it-IT': 'Questo modulo contiene modifiche non salvate. Vuoi continuare e annullarle?',
  'lv-LV': 'Veidlapā ir nesaglabātas izmaiņas. Vai vēlaties turpināt un tās atmest?',
  'lt-LT': 'Formoje yra neišsaugotų pakeitimų. Ar norite tęsti ir juos atmesti?',
  'mt-MT': 'Din il-formola fiha bidliet mhux salvati. Trid tkompli u tarmihom?',
  'pl-PL': 'Ten formularz zawiera niezapisane zmiany. Czy chcesz kontynuować i je odrzucić?',
  'pt-PT': 'Este formulário contém alterações não guardadas. Pretende continuar e descartá-las?',
  'ro-RO': 'Acest formular conține modificări nesalvate. Doriți să continuați și să le eliminați?',
  'sk-SK': 'Tento formulár obsahuje neuložené zmeny. Chcete pokračovať a zahodiť ich?',
  'sl-SI': 'Obrazec vsebuje neshranjene spremembe. Želite nadaljevati in jih zavreči?',
  'es-ES': 'Este formulario contiene cambios sin guardar. ¿Quieres continuar y descartarlos?',
  'sv-SE': 'Formuläret innehåller osparade ändringar. Vill du fortsätta och ta bort dem?',
};

export function getUnsavedChangesMessage(locale: string): string {
  return messages[locale] ?? messages['en-GB'];
}

export function hasUnsavedChangesTranslationsForAllLocales(): boolean {
  return supportedInterfaceLocales.every(locale => Boolean(messages[locale]?.trim()));
}
