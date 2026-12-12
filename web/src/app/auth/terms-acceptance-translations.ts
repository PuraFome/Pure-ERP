const keys = [
  'title','intro','loading','unavailableLocale','reviewDocument','version','locale','documentHash',
  'acceptConfirmation','acceptButton','accepting','accepted','loadError','retry','acceptError','acceptedVersion','changedDocument',
] as const;

export type TermsAcceptanceKey = (typeof keys)[number];

const baseRows: Record<string, readonly string[]> = {
  'pt-BR': [
    'Revisar termos','Leia o documento publicado para esta loja e este idioma antes de continuar.','Carregando documento…','Não há documento publicado para o idioma selecionado. Entre em contato com o administrador da loja.','Documento publicado','Versão','Idioma','Identificação do documento','Confirmo que li e aceito este documento.','Aceitar e continuar','Registrando aceite…','Aceite registrado.','Não foi possível carregar o documento. Tente novamente.','Não foi possível registrar o aceite. Atualize o documento e tente novamente.','Versão aceita','Há uma nova versão do documento. Revise e aceite para continuar.',
  ],
  'bg-BG': [
    'Преглед на условията','Прочетете публикувания документ за този магазин и език, преди да продължите.','Документът се зарежда…','Няма публикуван документ за избрания език. Свържете се с администратора на магазина.','Публикуван документ','Версия','Език','Идентификатор на документа','Потвърждавам, че прочетох и приемам този документ.','Приемам и продължавам','Приемането се записва…','Приемането е записано.','Документът не може да бъде зареден. Опитайте отново.','Приемането не може да бъде записано. Заредете документа отново и опитайте.','Приета версия','Има нова версия на документа. Прегледайте я и я приемете, за да продължите.',
  ],
  'hr-HR': [
    'Pregled uvjeta','Prije nastavka pročitajte objavljeni dokument za ovu trgovinu i jezik.','Učitavanje dokumenta…','Za odabrani jezik nije objavljen dokument. Obratite se administratoru trgovine.','Objavljeni dokument','Verzija','Jezik','Identifikator dokumenta','Potvrđujem da sam pročitao/la i prihvaćam ovaj dokument.','Prihvati i nastavi','Bilježenje prihvaćanja…','Prihvaćanje je zabilježeno.','Dokument nije moguće učitati. Pokušajte ponovno.','Prihvaćanje nije moguće zabilježiti. Ponovno učitajte dokument i pokušajte.','Prihvaćena verzija','Dostupna je nova verzija dokumenta. Pregledajte je i prihvatite za nastavak.',
  ],
  'cs-CZ': [
    'Kontrola podmínek','Než budete pokračovat, přečtěte si zveřejněný dokument pro tento obchod a jazyk.','Načítání dokumentu…','Pro vybraný jazyk není zveřejněn žádný dokument. Obraťte se na správce obchodu.','Zveřejněný dokument','Verze','Jazyk','Identifikátor dokumentu','Potvrzuji, že jsem si dokument přečetl/a a přijímám jej.','Přijmout a pokračovat','Zaznamenávání přijetí…','Přijetí bylo zaznamenáno.','Dokument se nepodařilo načíst. Zkuste to znovu.','Přijetí se nepodařilo zaznamenat. Načtěte dokument znovu a zkuste to.','Přijatá verze','Je k dispozici nová verze dokumentu. Přečtěte si ji a přijměte ji, abyste mohli pokračovat.',
  ],
  'da-DK': [
    'Gennemgå vilkår','Læs det offentliggjorte dokument for denne butik og dette sprog, før du fortsætter.','Indlæser dokument…','Der er ikke offentliggjort et dokument på det valgte sprog. Kontakt butikkens administrator.','Offentliggjort dokument','Version','Sprog','Dokument-id','Jeg bekræfter, at jeg har læst og accepterer dette dokument.','Acceptér og fortsæt','Registrerer accept…','Accepten er registreret.','Dokumentet kunne ikke indlæses. Prøv igen.','Accepten kunne ikke registreres. Indlæs dokumentet igen, og prøv igen.','Accepteret version','Der findes en ny version af dokumentet. Gennemgå og acceptér den for at fortsætte.',
  ],
  'nl-NL': [
    'Voorwaarden bekijken','Lees het gepubliceerde document voor deze winkel en taal voordat u verdergaat.','Document laden…','Er is geen document gepubliceerd voor de geselecteerde taal. Neem contact op met de winkelbeheerder.','Gepubliceerd document','Versie','Taal','Document-ID','Ik bevestig dat ik dit document heb gelezen en accepteer.','Accepteren en doorgaan','Acceptatie wordt vastgelegd…','Acceptatie vastgelegd.','Het document kon niet worden geladen. Probeer het opnieuw.','De acceptatie kon niet worden vastgelegd. Laad het document opnieuw en probeer het opnieuw.','Geaccepteerde versie','Er is een nieuwe versie van het document. Bekijk en accepteer deze om door te gaan.',
  ],
  'en-GB': [
    'Review terms','Read the published document for this shop and language before continuing.','Loading document…','No document is published for the selected language. Contact your shop administrator.','Published document','Version','Language','Document identifier','I confirm that I have read and accept this document.','Accept and continue','Recording acceptance…','Acceptance recorded.','Could not load the document. Please try again.','Could not record acceptance. Reload the document and try again.','Accepted version','A new version of the document is available. Review and accept it to continue.',
  ],
  'et-EE': [
    'Tingimuste ülevaatamine','Enne jätkamist lugege selle poe ja keele jaoks avaldatud dokument läbi.','Dokumendi laadimine…','Valitud keele jaoks pole dokumenti avaldatud. Võtke ühendust poe administraatoriga.','Avaldatud dokument','Versioon','Keel','Dokumendi tunnus','Kinnitan, et olen dokumenti lugenud ja nõustun sellega.','Nõustu ja jätka','Nõustumist salvestatakse…','Nõustumine salvestati.','Dokumenti ei saanud laadida. Proovige uuesti.','Nõustumist ei saanud salvestada. Laadige dokument uuesti ja proovige.','Nõustutud versioon','Saadaval on dokumendi uus versioon. Jätkamiseks vaadake see üle ja nõustuge sellega.',
  ],
  'fi-FI': [
    'Ehtoihin tutustuminen','Lue tälle kaupalle ja kielelle julkaistu asiakirja ennen jatkamista.','Ladataan asiakirjaa…','Valitulla kielellä ei ole julkaistu asiakirjaa. Ota yhteyttä kaupan ylläpitäjään.','Julkaistu asiakirja','Versio','Kieli','Asiakirjan tunniste','Vahvistan lukeneeni ja hyväksyväni tämän asiakirjan.','Hyväksy ja jatka','Hyväksyntää tallennetaan…','Hyväksyntä tallennettu.','Asiakirjaa ei voitu ladata. Yritä uudelleen.','Hyväksyntää ei voitu tallentaa. Lataa asiakirja uudelleen ja yritä uudelleen.','Hyväksytty versio','Asiakirjasta on saatavilla uusi versio. Tutustu siihen ja hyväksy se jatkaaksesi.',
  ],
  'fr-FR': [
    'Consulter les conditions','Lisez le document publié pour cette boutique et cette langue avant de continuer.','Chargement du document…','Aucun document n’est publié dans la langue sélectionnée. Contactez l’administrateur de la boutique.','Document publié','Version','Langue','Identifiant du document','Je confirme avoir lu et accepter ce document.','Accepter et continuer','Enregistrement de l’acceptation…','Acceptation enregistrée.','Impossible de charger le document. Réessayez.','Impossible d’enregistrer l’acceptation. Rechargez le document et réessayez.','Version acceptée','Une nouvelle version du document est disponible. Consultez-la et acceptez-la pour continuer.',
  ],
  'de-DE': [
    'Bedingungen prüfen','Lesen Sie vor dem Fortfahren das für diesen Laden und diese Sprache veröffentlichte Dokument.','Dokument wird geladen…','Für die ausgewählte Sprache ist kein Dokument veröffentlicht. Wenden Sie sich an die Ladenverwaltung.','Veröffentlichtes Dokument','Version','Sprache','Dokumentkennung','Ich bestätige, dass ich dieses Dokument gelesen habe und akzeptiere.','Akzeptieren und fortfahren','Zustimmung wird gespeichert…','Zustimmung gespeichert.','Das Dokument konnte nicht geladen werden. Bitte erneut versuchen.','Die Zustimmung konnte nicht gespeichert werden. Laden Sie das Dokument neu und versuchen Sie es erneut.','Akzeptierte Version','Eine neue Version des Dokuments ist verfügbar. Prüfen und akzeptieren Sie sie, um fortzufahren.',
  ],
  'el-GR': [
    'Επισκόπηση όρων','Διαβάστε το δημοσιευμένο έγγραφο για αυτό το κατάστημα και τη γλώσσα πριν συνεχίσετε.','Φόρτωση εγγράφου…','Δεν υπάρχει δημοσιευμένο έγγραφο για την επιλεγμένη γλώσσα. Επικοινωνήστε με τον διαχειριστή του καταστήματος.','Δημοσιευμένο έγγραφο','Έκδοση','Γλώσσα','Αναγνωριστικό εγγράφου','Επιβεβαιώνω ότι διάβασα και αποδέχομαι αυτό το έγγραφο.','Αποδοχή και συνέχεια','Καταγραφή αποδοχής…','Η αποδοχή καταγράφηκε.','Δεν ήταν δυνατή η φόρτωση του εγγράφου. Δοκιμάστε ξανά.','Δεν ήταν δυνατή η καταγραφή της αποδοχής. Φορτώστε ξανά το έγγραφο και δοκιμάστε.','Αποδεκτή έκδοση','Υπάρχει νέα έκδοση του εγγράφου. Ελέγξτε και αποδεχτείτε την για να συνεχίσετε.',
  ],
  'hu-HU': [
    'Feltételek áttekintése','Folytatás előtt olvassa el az ehhez az üzlethez és nyelvhez közzétett dokumentumot.','Dokumentum betöltése…','A kiválasztott nyelven nincs közzétett dokumentum. Forduljon az üzlet rendszergazdájához.','Közzétett dokumentum','Verzió','Nyelv','Dokumentumazonosító','Megerősítem, hogy elolvastam és elfogadom ezt a dokumentumot.','Elfogadás és folytatás','Elfogadás rögzítése…','Az elfogadás rögzítve.','A dokumentum nem tölthető be. Próbálja újra.','Az elfogadás nem rögzíthető. Töltse be újra a dokumentumot, majd próbálja meg ismét.','Elfogadott verzió','A dokumentum új verziója érhető el. A folytatáshoz tekintse át és fogadja el.',
  ],
  'ga-IE': [
    'Athbhreithniú ar na téarmaí','Léigh an doiciméad foilsithe don siopa agus don teanga seo sula leanann tú ar aghaidh.','Ag lódáil an doiciméid…','Níl doiciméad foilsithe sa teanga roghnaithe. Déan teagmháil le riarthóir an tsiopa.','Doiciméad foilsithe','Leagan','Teanga','Aitheantóir an doiciméid','Deimhním gur léigh mé agus go nglacaim leis an doiciméad seo.','Glac leis agus lean ar aghaidh','Ag taifeadadh an ghlactha…','Glacadh taifeadta.','Níorbh fhéidir an doiciméad a lódáil. Bain triail eile as.','Níorbh fhéidir glacadh a thaifeadadh. Athlódáil an doiciméad agus bain triail eile as.','Leagan glactha','Tá leagan nua den doiciméad ar fáil. Déan athbhreithniú air agus glac leis chun leanúint ar aghaidh.',
  ],
  'it-IT': [
    'Esamina le condizioni','Leggi il documento pubblicato per questo negozio e questa lingua prima di continuare.','Caricamento del documento…','Non è stato pubblicato un documento nella lingua selezionata. Contatta l’amministratore del negozio.','Documento pubblicato','Versione','Lingua','Identificativo del documento','Confermo di aver letto e accetto questo documento.','Accetta e continua','Registrazione dell’accettazione…','Accettazione registrata.','Impossibile caricare il documento. Riprova.','Impossibile registrare l’accettazione. Ricarica il documento e riprova.','Versione accettata','È disponibile una nuova versione del documento. Esaminala e accettala per continuare.',
  ],
  'lv-LV': [
    'Noteikumu pārskatīšana','Pirms turpināšanas izlasiet šim veikalam un valodai publicēto dokumentu.','Ielādē dokumentu…','Izvēlētajā valodā nav publicēta dokumenta. Sazinieties ar veikala administratoru.','Publicēts dokuments','Versija','Valoda','Dokumenta identifikators','Apstiprinu, ka esmu izlasījis(-usi) un pieņemu šo dokumentu.','Pieņemt un turpināt','Reģistrē piekrišanu…','Piekrišana reģistrēta.','Dokumentu neizdevās ielādēt. Mēģiniet vēlreiz.','Piekrišanu neizdevās reģistrēt. Ielādējiet dokumentu vēlreiz un mēģiniet vēlreiz.','Pieņemtā versija','Ir pieejama jauna dokumenta versija. Lai turpinātu, pārskatiet un pieņemiet to.',
  ],
  'lt-LT': [
    'Sąlygų peržiūra','Prieš tęsdami perskaitykite šiai parduotuvei ir kalbai paskelbtą dokumentą.','Įkeliamas dokumentas…','Pasirinkta kalba dokumentas nepaskelbtas. Susisiekite su parduotuvės administratoriumi.','Paskelbtas dokumentas','Versija','Kalba','Dokumento identifikatorius','Patvirtinu, kad perskaičiau ir sutinku su šiuo dokumentu.','Sutikti ir tęsti','Įrašomas sutikimas…','Sutikimas įrašytas.','Nepavyko įkelti dokumento. Bandykite dar kartą.','Nepavyko įrašyti sutikimo. Iš naujo įkelkite dokumentą ir bandykite dar kartą.','Priimta versija','Paskelbta nauja dokumento versija. Norėdami tęsti, peržiūrėkite ją ir sutikite.',
  ],
  'mt-MT': [
    'Irrevedi t-termini','Aqra d-dokument ippubblikat għal dan il-ħanut u din il-lingwa qabel tkompli.','Qed jitgħabba d-dokument…','Ma hemmx dokument ippubblikat fil-lingwa magħżula. Ikkuntattja lill-amministratur tal-ħanut.','Dokument ippubblikat','Verżjoni','Lingwa','Identifikatur tad-dokument','Nikkonferma li qrajt u naċċetta dan id-dokument.','Aċċetta u kompli','Qed jiġi rreġistrat l-aċċett…','L-aċċettazzjoni ġiet irreġistrata.','Ma setax jitgħabba d-dokument. Erġa’ pprova.','Ma setgħetx tiġi rreġistrata l-aċċettazzjoni. Erġa’ niżżel id-dokument u pprova.','Verżjoni aċċettata','Hemm verżjoni ġdida tad-dokument. Irrevediha u aċċettaha biex tkompli.',
  ],
  'pl-PL': [
    'Przegląd warunków','Przed kontynuowaniem przeczytaj dokument opublikowany dla tego sklepu i języka.','Wczytywanie dokumentu…','Dokument nie został opublikowany w wybranym języku. Skontaktuj się z administratorem sklepu.','Opublikowany dokument','Wersja','Język','Identyfikator dokumentu','Potwierdzam, że przeczytałem(-am) i akceptuję ten dokument.','Akceptuję i kontynuuję','Zapisywanie akceptacji…','Akceptacja została zapisana.','Nie udało się wczytać dokumentu. Spróbuj ponownie.','Nie udało się zapisać akceptacji. Wczytaj dokument ponownie i spróbuj.','Zaakceptowana wersja','Dostępna jest nowa wersja dokumentu. Zapoznaj się z nią i zaakceptuj ją, aby kontynuować.',
  ],
  'pt-PT': [
    'Rever os termos','Leia o documento publicado para esta loja e este idioma antes de continuar.','A carregar o documento…','Não existe um documento publicado no idioma selecionado. Contacte o administrador da loja.','Documento publicado','Versão','Idioma','Identificador do documento','Confirmo que li e aceito este documento.','Aceitar e continuar','A registar a aceitação…','Aceitação registada.','Não foi possível carregar o documento. Tente novamente.','Não foi possível registar a aceitação. Volte a carregar o documento e tente novamente.','Versão aceite','Está disponível uma nova versão do documento. Reveja-a e aceite-a para continuar.',
  ],
  'ro-RO': [
    'Revizuirea condițiilor','Citiți documentul publicat pentru acest magazin și această limbă înainte de a continua.','Se încarcă documentul…','Nu există un document publicat în limba selectată. Contactați administratorul magazinului.','Document publicat','Versiune','Limbă','Identificatorul documentului','Confirm că am citit și accept acest document.','Acceptă și continuă','Se înregistrează acceptarea…','Acceptarea a fost înregistrată.','Documentul nu a putut fi încărcat. Încercați din nou.','Acceptarea nu a putut fi înregistrată. Reîncărcați documentul și încercați din nou.','Versiune acceptată','Este disponibilă o versiune nouă a documentului. Examinați-o și acceptați-o pentru a continua.',
  ],
  'sk-SK': [
    'Kontrola podmienok','Pred pokračovaním si prečítajte zverejnený dokument pre tento obchod a jazyk.','Načítava sa dokument…','Pre vybraný jazyk nie je zverejnený dokument. Obráťte sa na správcu obchodu.','Zverejnený dokument','Verzia','Jazyk','Identifikátor dokumentu','Potvrdzujem, že som si dokument prečítal/-a a prijímam ho.','Prijať a pokračovať','Zaznamenáva sa prijatie…','Prijatie bolo zaznamenané.','Dokument sa nepodarilo načítať. Skúste to znova.','Prijatie sa nepodarilo zaznamenať. Načítajte dokument znova a skúste to.','Prijatá verzia','Je dostupná nová verzia dokumentu. Pred pokračovaním si ju prezrite a prijmite.',
  ],
  'sl-SI': [
    'Pregled pogojev','Pred nadaljevanjem preberite objavljeni dokument za to trgovino in jezik.','Nalaganje dokumenta…','Za izbrani jezik ni objavljenega dokumenta. Obrnite se na skrbnika trgovine.','Objavljeni dokument','Različica','Jezik','Identifikator dokumenta','Potrjujem, da sem prebral/-a in sprejemam ta dokument.','Sprejmi in nadaljuj','Zapisovanje sprejema…','Sprejem je zabeležen.','Dokumenta ni bilo mogoče naložiti. Poskusite znova.','Sprejema ni bilo mogoče zabeležiti. Znova naložite dokument in poskusite.','Sprejeta različica','Na voljo je nova različica dokumenta. Pred nadaljevanjem jo preglejte in sprejmite.',
  ],
  'es-ES': [
    'Revisar las condiciones','Lee el documento publicado para esta tienda y este idioma antes de continuar.','Cargando documento…','No hay ningún documento publicado en el idioma seleccionado. Contacta con el administrador de la tienda.','Documento publicado','Versión','Idioma','Identificador del documento','Confirmo que he leído y acepto este documento.','Aceptar y continuar','Registrando la aceptación…','Aceptación registrada.','No se pudo cargar el documento. Inténtalo de nuevo.','No se pudo registrar la aceptación. Vuelve a cargar el documento e inténtalo de nuevo.','Versión aceptada','Hay una nueva versión del documento. Revísala y acéptala para continuar.',
  ],
  'sv-SE': [
    'Granska villkoren','Läs det publicerade dokumentet för den här butiken och det här språket innan du fortsätter.','Läser in dokumentet…','Det finns inget publicerat dokument på det valda språket. Kontakta butikens administratör.','Publicerat dokument','Version','Språk','Dokumentidentifierare','Jag bekräftar att jag har läst och godkänner det här dokumentet.','Godkänn och fortsätt','Registrerar godkännande…','Godkännandet har registrerats.','Det gick inte att läsa in dokumentet. Försök igen.','Det gick inte att registrera godkännandet. Läs in dokumentet igen och försök.','Godkänd version','En ny version av dokumentet finns tillgänglig. Granska och godkänn den för att fortsätta.',
  ],
};

const retryRows: Record<string, string> = {
  'pt-BR': 'Recarregar documento', 'bg-BG': 'Презареждане на документа',
  'hr-HR': 'Ponovno učitaj dokument', 'cs-CZ': 'Znovu načíst dokument',
  'da-DK': 'Indlæs dokument igen', 'nl-NL': 'Document opnieuw laden',
  'en-GB': 'Reload document', 'et-EE': 'Laadi dokument uuesti',
  'fi-FI': 'Lataa asiakirja uudelleen', 'fr-FR': 'Recharger le document',
  'de-DE': 'Dokument neu laden', 'el-GR': 'Επαναφόρτωση εγγράφου',
  'hu-HU': 'Dokumentum újratöltése', 'ga-IE': 'Athlódáil an doiciméad',
  'it-IT': 'Ricarica documento', 'lv-LV': 'Atkārtoti ielādēt dokumentu',
  'lt-LT': 'Iš naujo įkelti dokumentą', 'mt-MT': 'Erġa’ tella’ d-dokument',
  'pl-PL': 'Wczytaj dokument ponownie', 'pt-PT': 'Voltar a carregar o documento',
  'ro-RO': 'Reîncarcă documentul', 'sk-SK': 'Znova načítať dokument',
  'sl-SI': 'Znova naloži dokument', 'es-ES': 'Volver a cargar el documento',
  'sv-SE': 'Läs in dokumentet igen',
};

const rows: Record<string, readonly string[]> = Object.fromEntries(
  Object.entries(baseRows).map(([locale, values]) => [locale, [
    ...values.slice(0, 13), retryRows[locale], ...values.slice(13),
  ]]),
);

export const termsAcceptanceTranslationKeys = keys;

export function getTermsAcceptanceMessage(locale: string, key: TermsAcceptanceKey): string {
  const index = keys.indexOf(key);
  return rows[locale]?.[index] ?? rows['en-GB'][index];
}

export function hasTermsAcceptanceLocale(locale: string): boolean {
  return rows[locale]?.length === keys.length && rows[locale].every(value => value.length > 0);
}

export function termsAcceptanceLocales(): readonly string[] { return Object.keys(rows); }
