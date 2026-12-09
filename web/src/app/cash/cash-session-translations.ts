import { interfaceLocaleOptions } from '../locale-translations';

const keys = ['title','openSession','openingFloat','expectedCash','countedCash','closeSession','supply','withdrawal','amount','noSession','sessionOpen','closed','error'] as const;
type Key = (typeof keys)[number];

const rows: Record<string, readonly string[]> = {
  'pt-BR': ['Caixa','Abrir sessão','Fundo inicial','Dinheiro esperado','Dinheiro contado','Fechar sessão','Suprimento','Retirada','Valor','Nenhuma sessão aberta neste terminal.','Sessão aberta','Diferença no fechamento','Não foi possível concluir a operação de caixa.'],
  'bg-BG': ['Каса','Отваряне на сесия','Начална наличност','Очаквана наличност','Преброена наличност','Затваряне на сесия','Внасяне','Теглене','Сума','Няма отворена сесия на този терминал.','Сесията е отворена','Разлика при затваряне','Операцията на касата не можа да бъде завършена.'],
  'hr-HR': ['Blagajna','Otvori sesiju','Početni polog','Očekivani iznos gotovine','Prebrojena gotovina','Zatvori sesiju','Uplata','Isplata','Iznos','Na ovom terminalu nema otvorene sesije.','Sesija je otvorena','Razlika pri zatvaranju','Nije moguće dovršiti blagajničku operaciju.'],
  'cs-CZ': ['Pokladna','Otevřít relaci','Počáteční hotovost','Očekávaná hotovost','Spočítaná hotovost','Uzavřít relaci','Vklad','Výběr','Částka','Na tomto terminálu není otevřená relace.','Relace je otevřená','Rozdíl při uzavření','Pokladní operaci se nepodařilo dokončit.'],
  'da-DK': ['Kasse','Åbn session','Startbeløb','Forventet kontantbeløb','Optalt kontantbeløb','Luk session','Indbetaling','Udbetaling','Beløb','Der er ingen åben session på denne terminal.','Sessionen er åben','Difference ved lukning','Kassehandlingen kunne ikke gennemføres.'],
  'nl-NL': ['Kassa','Sessie openen','Beginkas','Verwacht contant geld','Geteld contant geld','Sessie sluiten','Storting','Opname','Bedrag','Er is geen open sessie op deze terminal.','Sessie is geopend','Verschil bij afsluiten','De kassahandeling kon niet worden voltooid.'],
  'en-GB': ['Till','Open session','Opening float','Expected cash','Counted cash','Close session','Cash supply','Cash withdrawal','Amount','No session is open on this terminal.','Session is open','Closing difference','The till operation could not be completed.'],
  'et-EE': ['Kassa','Ava seanss','Algne sularaha','Eeldatav sularaha','Loetud sularaha','Sulge seanss','Sularaha lisamine','Sularaha väljavõtmine','Summa','Selles terminalis pole avatud seanssi.','Seanss on avatud','Sulgemise erinevus','Kassatoimingut ei saanud lõpule viia.'],
  'fi-FI': ['Kassa','Avaa istunto','Avauskassa','Odotettu käteinen','Laskettu käteinen','Sulje istunto','Käteisen lisäys','Käteisen nosto','Summa','Tässä päätteessä ei ole avointa istuntoa.','Istunto on avoinna','Sulkemisen erotus','Kassatoimintoa ei voitu suorittaa loppuun.'],
  'fr-FR': ['Caisse','Ouvrir une session','Fonds de caisse initial','Espèces attendues','Espèces comptées','Fermer la session','Approvisionnement','Retrait','Montant','Aucune session n’est ouverte sur ce terminal.','Session ouverte','Écart à la fermeture','L’opération de caisse n’a pas pu aboutir.'],
  'de-DE': ['Kasse','Sitzung öffnen','Anfangsbestand','Erwarteter Kassenbestand','Gezählter Kassenbestand','Sitzung schließen','Bareinlage','Bargeldentnahme','Betrag','An diesem Terminal ist keine Sitzung geöffnet.','Sitzung geöffnet','Differenz beim Abschluss','Der Kassiervorgang konnte nicht abgeschlossen werden.'],
  'el-GR': ['Ταμείο','Άνοιγμα συνεδρίας','Αρχικό ταμείο','Αναμενόμενα μετρητά','Καταμετρημένα μετρητά','Κλείσιμο συνεδρίας','Προσθήκη μετρητών','Ανάληψη μετρητών','Ποσό','Δεν υπάρχει ανοιχτή συνεδρία σε αυτό το τερματικό.','Η συνεδρία είναι ανοιχτή','Διαφορά κλεισίματος','Δεν ήταν δυνατή η ολοκλήρωση της λειτουργίας ταμείου.'],
  'hu-HU': ['Pénztár','Munkamenet megnyitása','Nyitó készpénz','Várható készpénz','Megszámolt készpénz','Munkamenet lezárása','Készpénzbefizetés','Készpénzfelvétel','Összeg','Ezen a terminálon nincs nyitott munkamenet.','A munkamenet nyitva van','Zárási eltérés','A pénztári műveletet nem sikerült végrehajtani.'],
  'ga-IE': ['Scipéad','Oscail seisiún','Snámh tosaigh','Airgead tirim ionchais','Airgead tirim comhairthe','Dún seisiún','Soláthar airgid','Aistarraingt airgid','Méid','Níl seisiún oscailte ar an gcríochfort seo.','Tá an seisiún oscailte','Difríocht dúnta','Níorbh fhéidir an oibríocht scipéid a chur i gcrích.'],
  'it-IT': ['Cassa','Apri sessione','Fondo iniziale','Contanti previsti','Contanti contati','Chiudi sessione','Versamento','Prelievo','Importo','Non ci sono sessioni aperte su questo terminale.','Sessione aperta','Differenza alla chiusura','Impossibile completare l’operazione di cassa.'],
  'lv-LV': ['Kase','Atvērt sesiju','Sākuma nauda','Paredzamā skaidrā nauda','Saskaitītā skaidrā nauda','Aizvērt sesiju','Naudas iemaksa','Naudas izņemšana','Summa','Šajā terminālī nav atvērtas sesijas.','Sesija ir atvērta','Starpība slēgšanas brīdī','Kases darbību neizdevās pabeigt.'],
  'lt-LT': ['Kasa','Atidaryti sesiją','Pradinis grynųjų likutis','Tikėtini grynieji pinigai','Suskaičiuoti grynieji pinigai','Uždaryti sesiją','Grynųjų įnešimas','Grynųjų išėmimas','Suma','Šiame terminale nėra atidarytos sesijos.','Sesija atidaryta','Uždarymo skirtumas','Nepavyko užbaigti kasos operacijos.'],
  'mt-MT': ['Kaxxiera','Iftaħ sessjoni','Flus tal-bidu','Flus mistennija','Flus magħduda','Agħlaq is-sessjoni','Żieda ta’ flus','Ġbid ta’ flus','Ammont','Ma hemm l-ebda sessjoni miftuħa fuq dan it-terminal.','Is-sessjoni hija miftuħa','Differenza fl-għeluq','L-operazzjoni tal-kaxxiera ma setgħetx titlesta.'],
  'pl-PL': ['Kasa','Otwórz sesję','Gotówka początkowa','Oczekiwana gotówka','Policzona gotówka','Zamknij sesję','Wpłata gotówki','Wypłata gotówki','Kwota','Na tym terminalu nie ma otwartej sesji.','Sesja jest otwarta','Różnica przy zamknięciu','Nie udało się zakończyć operacji kasowej.'],
  'pt-PT': ['Caixa','Abrir sessão','Fundo inicial','Dinheiro esperado','Dinheiro contado','Fechar sessão','Reforço de caixa','Levantamento','Valor','Não existe uma sessão aberta neste terminal.','Sessão aberta','Diferença no fecho','Não foi possível concluir a operação de caixa.'],
  'ro-RO': ['Casă','Deschideți sesiunea','Numerar inițial','Numerar așteptat','Numerar numărat','Închideți sesiunea','Alimentare cu numerar','Retragere de numerar','Sumă','Nu există o sesiune deschisă pe acest terminal.','Sesiunea este deschisă','Diferență la închidere','Operațiunea de casă nu a putut fi finalizată.'],
  'sk-SK': ['Pokladňa','Otvoriť reláciu','Počiatočná hotovosť','Očakávaná hotovosť','Spočítaná hotovosť','Zavrieť reláciu','Vklad hotovosti','Výber hotovosti','Suma','Na tomto termináli nie je otvorená relácia.','Relácia je otvorená','Rozdiel pri uzavretí','Pokladničnú operáciu sa nepodarilo dokončiť.'],
  'sl-SI': ['Blagajna','Odpri sejo','Začetno gotovinsko stanje','Pričakovana gotovina','Prešteta gotovina','Zapri sejo','Vplačilo','Dvig','Znesek','Na tem terminalu ni odprte seje.','Seja je odprta','Razlika ob zaprtju','Blagajniške operacije ni bilo mogoče dokončati.'],
  'es-ES': ['Caja','Abrir sesión','Fondo inicial','Efectivo esperado','Efectivo contado','Cerrar sesión','Entrada de efectivo','Retirada de efectivo','Importe','No hay ninguna sesión abierta en este terminal.','Sesión abierta','Diferencia al cerrar','No se pudo completar la operación de caja.'],
  'sv-SE': ['Kassa','Öppna session','Växelkassa','Förväntade kontanter','Räknade kontanter','Stäng session','Kontantinsättning','Kontantuttag','Belopp','Ingen session är öppen på den här terminalen.','Sessionen är öppen','Differens vid stängning','Kassahanteringen kunde inte slutföras.'],
};

export function getCashSessionMessage(locale: string, key: Key): string {
  return (rows[locale] ?? rows['en-GB'])[keys.indexOf(key)];
}

export function cashSessionLocales(): string[] { return interfaceLocaleOptions().map(locale => locale.code); }
export function hasCashSessionLocale(locale: string): boolean {
  const values = rows[locale];
  return values !== undefined && values.length === keys.length && values.every(value => value.length > 0);
}
