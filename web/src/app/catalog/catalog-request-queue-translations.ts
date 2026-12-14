export const catalogRequestQueueLocales = [
  'pt-BR', 'bg-BG', 'hr-HR', 'cs-CZ', 'da-DK', 'nl-NL', 'en-GB', 'et-EE', 'fi-FI', 'fr-FR',
  'de-DE', 'el-GR', 'hu-HU', 'ga-IE', 'it-IT', 'lv-LV', 'lt-LT', 'mt-MT', 'pl-PL', 'pt-PT',
  'ro-RO', 'sk-SK', 'sl-SI', 'es-ES', 'sv-SE',
] as const;

export const catalogRequestQueueKeys = [
  'filters', 'statusFilter', 'allStatuses', 'productFilter', 'dateStart', 'dateEnd', 'applyFilters', 'clearFilters',
  'noForecast', 'internalNote', 'saveNote', 'noteSaved', 'invalidDateRange',
] as const;

export type CatalogRequestQueueKey = (typeof catalogRequestQueueKeys)[number];

const rows: Record<(typeof catalogRequestQueueLocales)[number], readonly string[]> = {
  'pt-BR': ['Filtros', 'Estado', 'Todos', 'Produto (nome ou SKU)', 'Recebido a partir de', 'Recebido antes de', 'Filtrar', 'Limpar filtros', 'Sem previsão', 'Nota interna de atendimento', 'Salvar nota', 'Nota salva.', 'Informe uma data final posterior à data inicial.'],
  'bg-BG': ['Филтри', 'Състояние', 'Всички', 'Продукт (име или SKU)', 'Получено от', 'Получено преди', 'Филтриране', 'Изчистване на филтрите', 'Без прогноза', 'Вътрешна бележка за обработка', 'Запазване на бележката', 'Бележката е запазена.', 'Въведете крайна дата след началната.'],
  'hr-HR': ['Filtri', 'Status', 'Sve', 'Proizvod (naziv ili SKU)', 'Primljeno od', 'Primljeno prije', 'Filtriraj', 'Izbriši filtre', 'Nema predviđanja', 'Interna bilješka o obradi', 'Spremi bilješku', 'Bilješka je spremljena.', 'Unesite završni datum nakon početnog.'],
  'cs-CZ': ['Filtry', 'Stav', 'Vše', 'Produkt (název nebo SKU)', 'Přijato od', 'Přijato před', 'Filtrovat', 'Vymazat filtry', 'Bez předpokladu', 'Interní poznámka k vyřízení', 'Uložit poznámku', 'Poznámka byla uložena.', 'Koncové datum musí být pozdější než počáteční.'],
  'da-DK': ['Filtre', 'Status', 'Alle', 'Produkt (navn eller SKU)', 'Modtaget fra', 'Modtaget før', 'Filtrér', 'Ryd filtre', 'Ingen prognose', 'Intern behandlingsnote', 'Gem note', 'Noten er gemt.', 'Slutdatoen skal være efter startdatoen.'],
  'nl-NL': ['Filters', 'Status', 'Alle', 'Product (naam of SKU)', 'Ontvangen vanaf', 'Ontvangen vóór', 'Filteren', 'Filters wissen', 'Geen prognose', 'Interne afhandelingsnotitie', 'Notitie opslaan', 'Notitie opgeslagen.', 'De einddatum moet na de begindatum liggen.'],
  'en-GB': ['Filters', 'Status', 'All', 'Product (name or SKU)', 'Received from', 'Received before', 'Apply filters', 'Clear filters', 'No forecast', 'Internal handling note', 'Save note', 'Note saved.', 'Choose an end date after the start date.'],
  'et-EE': ['Filtrid', 'Olek', 'Kõik', 'Toode (nimi või SKU)', 'Saadud alates', 'Saadud enne', 'Filtreeri', 'Tühjenda filtrid', 'Prognoos puudub', 'Sisemine menetlusmärkus', 'Salvesta märkus', 'Märkus salvestati.', 'Lõppkuupäev peab olema alguskuupäevast hilisem.'],
  'fi-FI': ['Suodattimet', 'Tila', 'Kaikki', 'Tuote (nimi tai SKU)', 'Vastaanotettu alkaen', 'Vastaanotettu ennen', 'Suodata', 'Tyhjennä suodattimet', 'Ei ennustetta', 'Sisäinen käsittelymuistiinpano', 'Tallenna muistiinpano', 'Muistiinpano tallennettu.', 'Loppupäivän on oltava alkupäivän jälkeen.'],
  'fr-FR': ['Filtres', 'État', 'Tous', 'Produit (nom ou SKU)', 'Reçu à partir du', 'Reçu avant le', 'Filtrer', 'Effacer les filtres', 'Sans prévision', 'Note interne de traitement', 'Enregistrer la note', 'Note enregistrée.', 'La date de fin doit être postérieure à la date de début.'],
  'de-DE': ['Filter', 'Status', 'Alle', 'Produkt (Name oder SKU)', 'Eingegangen ab', 'Eingegangen vor', 'Filtern', 'Filter zurücksetzen', 'Keine Prognose', 'Interne Bearbeitungsnotiz', 'Notiz speichern', 'Notiz gespeichert.', 'Das Enddatum muss nach dem Startdatum liegen.'],
  'el-GR': ['Φίλτρα', 'Κατάσταση', 'Όλα', 'Προϊόν (όνομα ή SKU)', 'Παραλήφθηκε από', 'Παραλήφθηκε πριν από', 'Φιλτράρισμα', 'Εκκαθάριση φίλτρων', 'Χωρίς πρόβλεψη', 'Εσωτερική σημείωση χειρισμού', 'Αποθήκευση σημείωσης', 'Η σημείωση αποθηκεύτηκε.', 'Η ημερομηνία λήξης πρέπει να είναι μετά την ημερομηνία έναρξης.'],
  'hu-HU': ['Szűrők', 'Állapot', 'Összes', 'Termék (név vagy SKU)', 'Beérkezett ettől', 'Beérkezett ez előtt', 'Szűrés', 'Szűrők törlése', 'Nincs előrejelzés', 'Belső ügyintézési megjegyzés', 'Megjegyzés mentése', 'A megjegyzés mentve.', 'A záró dátumnak a kezdő dátum után kell lennie.'],
  'ga-IE': ['Scagairí', 'Stádas', 'Gach ceann', 'Táirge (ainm nó SKU)', 'Faighte ó', 'Faighte roimh', 'Scag', 'Glan na scagairí', 'Gan réamhaisnéis', 'Nóta inmheánach láimhseála', 'Sábháil an nóta', 'Sábháladh an nóta.', 'Roghnaigh dáta deiridh tar éis an dáta tosaigh.'],
  'it-IT': ['Filtri', 'Stato', 'Tutti', 'Prodotto (nome o SKU)', 'Ricevuto dal', 'Ricevuto prima del', 'Filtra', 'Cancella filtri', 'Nessuna previsione', 'Nota interna di gestione', 'Salva nota', 'Nota salvata.', 'La data finale deve essere successiva a quella iniziale.'],
  'lv-LV': ['Filtri', 'Statuss', 'Visi', 'Produkts (nosaukums vai SKU)', 'Saņemts no', 'Saņemts pirms', 'Filtrēt', 'Notīrīt filtrus', 'Prognozes nav', 'Iekšēja apstrādes piezīme', 'Saglabāt piezīmi', 'Piezīme saglabāta.', 'Beigu datumam jābūt pēc sākuma datuma.'],
  'lt-LT': ['Filtrai', 'Būsena', 'Visi', 'Produktas (pavadinimas arba SKU)', 'Gauta nuo', 'Gauta iki', 'Filtruoti', 'Išvalyti filtrus', 'Prognozės nėra', 'Vidinė tvarkymo pastaba', 'Išsaugoti pastabą', 'Pastaba išsaugota.', 'Pabaigos data turi būti vėlesnė už pradžios datą.'],
  'mt-MT': ['Filtri', 'Status', 'Kollha', 'Prodott (isem jew SKU)', 'Wasal minn', 'Wasal qabel', 'Iffiltra', 'Neħħi l-filtri', 'Ebda tbassir', 'Nota interna dwar it-trattament', 'Issejvja n-nota', 'In-nota ġiet issejvjata.', 'Id-data tat-tmiem trid tkun wara d-data tal-bidu.'],
  'pl-PL': ['Filtry', 'Status', 'Wszystkie', 'Produkt (nazwa lub SKU)', 'Otrzymano od', 'Otrzymano przed', 'Filtruj', 'Wyczyść filtry', 'Brak prognozy', 'Wewnętrzna notatka obsługi', 'Zapisz notatkę', 'Notatka została zapisana.', 'Data końcowa musi być późniejsza niż początkowa.'],
  'pt-PT': ['Filtros', 'Estado', 'Todos', 'Produto (nome ou SKU)', 'Recebido desde', 'Recebido antes de', 'Filtrar', 'Limpar filtros', 'Sem previsão', 'Nota interna de tratamento', 'Guardar nota', 'Nota guardada.', 'A data final tem de ser posterior à data inicial.'],
  'ro-RO': ['Filtre', 'Stare', 'Toate', 'Produs (nume sau SKU)', 'Primită de la', 'Primită înainte de', 'Filtrează', 'Șterge filtrele', 'Fără estimare', 'Notă internă de gestionare', 'Salvează nota', 'Nota a fost salvată.', 'Data de sfârșit trebuie să fie după data de început.'],
  'sk-SK': ['Filtre', 'Stav', 'Všetky', 'Produkt (názov alebo SKU)', 'Prijaté od', 'Prijaté pred', 'Filtrovať', 'Vymazať filtre', 'Bez predpokladu', 'Interná poznámka k vybaveniu', 'Uložiť poznámku', 'Poznámka bola uložená.', 'Dátum ukončenia musí byť po dátume začiatku.'],
  'sl-SI': ['Filtri', 'Stanje', 'Vse', 'Izdelek (ime ali SKU)', 'Prejeto od', 'Prejeto pred', 'Filtriraj', 'Počisti filtre', 'Brez napovedi', 'Notranja opomba o obravnavi', 'Shrani opombo', 'Opomba je shranjena.', 'Končni datum mora biti poznejši od začetnega.'],
  'es-ES': ['Filtros', 'Estado', 'Todos', 'Producto (nombre o SKU)', 'Recibida desde', 'Recibida antes de', 'Filtrar', 'Borrar filtros', 'Sin previsión', 'Nota interna de gestión', 'Guardar nota', 'Nota guardada.', 'La fecha final debe ser posterior a la inicial.'],
  'sv-SE': ['Filter', 'Status', 'Alla', 'Produkt (namn eller SKU)', 'Mottagen från', 'Mottagen före', 'Filtrera', 'Rensa filter', 'Ingen prognos', 'Intern hanteringsanteckning', 'Spara anteckning', 'Anteckningen har sparats.', 'Slutdatumet måste vara efter startdatumet.'],
};

export function getCatalogRequestQueueMessage(locale: string, key: CatalogRequestQueueKey): string {
  const index = catalogRequestQueueKeys.indexOf(key);
  return rows[locale as keyof typeof rows]?.[index] ?? rows['en-GB'][index];
}

export function hasCatalogRequestQueueLocale(locale: string): boolean {
  const values = rows[locale as keyof typeof rows];
  return values?.length === catalogRequestQueueKeys.length && values.every(value => value.length > 0);
}
