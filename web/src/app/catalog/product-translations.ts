import { interfaceLocaleOptions } from '../locale-translations';

const keys = ['title','search','new','sku','name','description','category','allCategories','salePrice','lowStock','image','chooseImage','save','none','loading','loadError','saveError','imageHint','updatePrice'] as const;
type Key = (typeof keys)[number] | 'thresholdHint' | 'barcode' | 'publicVisible';

const publicVisibleLabels: Record<string, string> = {
  'pt-BR': 'Mostrar no catálogo público', 'bg-BG': 'Показване в публичния каталог', 'hr-HR': 'Prikaži u javnom katalogu',
  'cs-CZ': 'Zobrazit ve veřejném katalogu', 'da-DK': 'Vis i det offentlige katalog', 'nl-NL': 'Tonen in openbare catalogus',
  'en-GB': 'Show in public catalogue', 'et-EE': 'Näita avalikus kataloogis', 'fi-FI': 'Näytä julkisessa luettelossa',
  'fr-FR': 'Afficher dans le catalogue public', 'de-DE': 'Im öffentlichen Katalog anzeigen', 'el-GR': 'Εμφάνιση στον δημόσιο κατάλογο',
  'hu-HU': 'Megjelenítés a nyilvános katalógusban', 'ga-IE': 'Taispeáin sa chatalóg phoiblí', 'it-IT': 'Mostra nel catalogo pubblico',
  'lv-LV': 'Rādīt publiskajā katalogā', 'lt-LT': 'Rodyti viešajame kataloge', 'mt-MT': 'Uri fil-katalgu pubbliku',
  'pl-PL': 'Pokaż w katalogu publicznym', 'pt-PT': 'Mostrar no catálogo público', 'ro-RO': 'Afișează în catalogul public',
  'sk-SK': 'Zobraziť vo verejnom katalógu', 'sl-SI': 'Prikaži v javnem katalogu', 'es-ES': 'Mostrar en el catálogo público',
  'sv-SE': 'Visa i den offentliga katalogen',
};

const barcodeLabels: Record<string, string> = {
  'pt-BR': 'Código de barras (opcional)', 'bg-BG': 'Баркод (незадължителен)', 'hr-HR': 'Barkod (neobavezno)',
  'cs-CZ': 'Čárový kód (nepovinné)', 'da-DK': 'Stregkode (valgfri)', 'nl-NL': 'Barcode (optioneel)',
  'en-GB': 'Barcode (optional)', 'et-EE': 'Vöötkood (valikuline)', 'fi-FI': 'Viivakoodi (valinnainen)',
  'fr-FR': 'Code-barres (facultatif)', 'de-DE': 'Barcode (optional)', 'el-GR': 'Barcode (προαιρετικό)',
  'hu-HU': 'Vonalkód (nem kötelező)', 'ga-IE': 'Barrachód (roghnach)', 'it-IT': 'Codice a barre (facoltativo)',
  'lv-LV': 'Svītrkods (neobligāts)', 'lt-LT': 'Brūkšninis kodas (neprivalomas)', 'mt-MT': 'Barcode (mhux obbligatorju)',
  'pl-PL': 'Kod kreskowy (opcjonalnie)', 'pt-PT': 'Código de barras (opcional)', 'ro-RO': 'Cod de bare (opțional)',
  'sk-SK': 'Čiarový kód (voliteľný)', 'sl-SI': 'Črtna koda (izbirno)', 'es-ES': 'Código de barras (opcional)',
  'sv-SE': 'Streckkod (valfritt)',
};

const thresholdHints: Record<string, string> = {
  'pt-BR': 'Deixe em branco para desativar o alerta.',
  'bg-BG': 'Оставете празно, за да изключите известието.',
  'hr-HR': 'Ostavite prazno za isključivanje upozorenja.',
  'cs-CZ': 'Ponechte prázdné, chcete-li upozornění vypnout.',
  'da-DK': 'Lad feltet være tomt for at deaktivere advarslen.',
  'nl-NL': 'Laat leeg om de waarschuwing uit te schakelen.',
  'en-GB': 'Leave blank to disable the alert.',
  'et-EE': 'Hoiatuse väljalülitamiseks jätke väli tühjaks.',
  'fi-FI': 'Jätä tyhjäksi, jos haluat poistaa hälytyksen käytöstä.',
  'fr-FR': 'Laissez vide pour désactiver l’alerte.',
  'de-DE': 'Leer lassen, um den Hinweis zu deaktivieren.',
  'el-GR': 'Αφήστε το κενό για να απενεργοποιήσετε την ειδοποίηση.',
  'hu-HU': 'Hagyja üresen a riasztás kikapcsolásához.',
  'ga-IE': 'Fág folamh é chun an foláireamh a dhíchumasú.',
  'it-IT': 'Lascia vuoto per disattivare l’avviso.',
  'lv-LV': 'Atstājiet tukšu, lai izslēgtu brīdinājumu.',
  'lt-LT': 'Palikite tuščią, kad išjungtumėte įspėjimą.',
  'mt-MT': 'Ħallih vojt biex tiddiżattiva t-twissija.',
  'pl-PL': 'Pozostaw puste, aby wyłączyć alert.',
  'pt-PT': 'Deixe em branco para desativar o alerta.',
  'ro-RO': 'Lăsați necompletat pentru a dezactiva alerta.',
  'sk-SK': 'Ak chcete vypnúť upozornenie, nechajte pole prázdne.',
  'sl-SI': 'Pustite prazno, da izklopite opozorilo.',
  'es-ES': 'Déjalo en blanco para desactivar el aviso.',
  'sv-SE': 'Lämna tomt för att inaktivera varningen.',
};

const ptBR = ['Produtos','Buscar produtos','Novo produto','SKU','Nome','Descrição','Categoria','Todas as categorias','Preço de venda','Alerta de estoque baixo','Imagem do produto (opcional)','Escolher imagem','Salvar produto','Nenhum produto encontrado.','Carregando produtos…','Não foi possível carregar os produtos.','Não foi possível salvar o produto.','JPG, PNG ou WebP, até 5 MB','Alterar preço'];
const translations: Record<string, readonly string[]> = {
  'bg-BG': ['Продукти','Търсене на продукти','Нов продукт','SKU','Име','Описание','Категория','Всички категории','Продажна цена','Известие за ниска наличност','Изображение на продукта (по избор)','Изберете изображение','Запазване на продукта','Няма намерени продукти.','Зареждане на продукти…','Продуктите не могат да бъдат заредени.','Продуктът не може да бъде запазен.','JPG, PNG или WebP, до 5 MB','Промяна на цената'],
  'hr-HR': ['Proizvodi','Pretraži proizvode','Novi proizvod','SKU','Naziv','Opis','Kategorija','Sve kategorije','Prodajna cijena','Upozorenje za nisku zalihu','Slika proizvoda (neobavezno)','Odaberi sliku','Spremi proizvod','Nema pronađenih proizvoda.','Učitavanje proizvoda…','Nije moguće učitati proizvode.','Nije moguće spremiti proizvod.','JPG, PNG ili WebP, do 5 MB','Promijeni cijenu'],
  'cs-CZ': ['Produkty','Hledat produkty','Nový produkt','SKU','Název','Popis','Kategorie','Všechny kategorie','Prodejní cena','Upozornění na nízký stav','Obrázek produktu (volitelné)','Vybrat obrázek','Uložit produkt','Nebyly nalezeny žádné produkty.','Načítání produktů…','Produkty se nepodařilo načíst.','Produkt se nepodařilo uložit.','JPG, PNG nebo WebP, do 5 MB','Změnit cenu'],
  'da-DK': ['Produkter','Søg efter produkter','Nyt produkt','SKU','Navn','Beskrivelse','Kategori','Alle kategorier','Salgspris','Advarsel om lav lagerbeholdning','Produktbillede (valgfrit)','Vælg billede','Gem produkt','Ingen produkter fundet.','Indlæser produkter…','Produkterne kunne ikke indlæses.','Produktet kunne ikke gemmes.','JPG, PNG eller WebP, op til 5 MB','Skift pris'],
  'nl-NL': ['Producten','Producten zoeken','Nieuw product','SKU','Naam','Beschrijving','Categorie','Alle categorieën','Verkoopprijs','Waarschuwing lage voorraad','Productafbeelding (optioneel)','Afbeelding kiezen','Product opslaan','Geen producten gevonden.','Producten laden…','Producten konden niet worden geladen.','Product kon niet worden opgeslagen.','JPG, PNG of WebP, maximaal 5 MB','Prijs wijzigen'],
  'en-GB': ['Products','Search products','New product','SKU','Name','Description','Category','All categories','Sale price','Low stock alert','Product image (optional)','Choose image','Save product','No products found.','Loading products…','Could not load products.','Could not save the product.','JPG, PNG or WebP, up to 5 MB','Change price'],
  'et-EE': ['Tooted','Otsi tooteid','Uus toode','SKU','Nimi','Kirjeldus','Kategooria','Kõik kategooriad','Müügihind','Vähese laoseisu hoiatus','Tootepilt (valikuline)','Vali pilt','Salvesta toode','Tooteid ei leitud.','Toodete laadimine…','Tooteid ei õnnestunud laadida.','Toodet ei õnnestunud salvestada.','JPG, PNG või WebP, kuni 5 MB','Muuda hinda'],
  'fi-FI': ['Tuotteet','Hae tuotteita','Uusi tuote','SKU','Nimi','Kuvaus','Kategoria','Kaikki kategoriat','Myyntihinta','Vähäisen varaston hälytys','Tuotekuva (valinnainen)','Valitse kuva','Tallenna tuote','Tuotteita ei löytynyt.','Ladataan tuotteita…','Tuotteiden lataaminen epäonnistui.','Tuotteen tallentaminen epäonnistui.','JPG, PNG tai WebP, enintään 5 Mt','Muuta hintaa'],
  'fr-FR': ['Produits','Rechercher des produits','Nouveau produit','SKU','Nom','Description','Catégorie','Toutes les catégories','Prix de vente','Alerte de stock faible','Image du produit (facultative)','Choisir une image','Enregistrer le produit','Aucun produit trouvé.','Chargement des produits…','Impossible de charger les produits.','Impossible d’enregistrer le produit.','JPG, PNG ou WebP, jusqu’à 5 Mo','Modifier le prix'],
  'de-DE': ['Produkte','Produkte suchen','Neues Produkt','SKU','Name','Beschreibung','Kategorie','Alle Kategorien','Verkaufspreis','Warnung bei niedrigem Bestand','Produktbild (optional)','Bild auswählen','Produkt speichern','Keine Produkte gefunden.','Produkte werden geladen…','Produkte konnten nicht geladen werden.','Produkt konnte nicht gespeichert werden.','JPG, PNG oder WebP, bis zu 5 MB','Preis ändern'],
  'el-GR': ['Προϊόντα','Αναζήτηση προϊόντων','Νέο προϊόν','SKU','Όνομα','Περιγραφή','Κατηγορία','Όλες οι κατηγορίες','Τιμή πώλησης','Ειδοποίηση χαμηλού αποθέματος','Εικόνα προϊόντος (προαιρετική)','Επιλογή εικόνας','Αποθήκευση προϊόντος','Δεν βρέθηκαν προϊόντα.','Φόρτωση προϊόντων…','Δεν ήταν δυνατή η φόρτωση προϊόντων.','Δεν ήταν δυνατή η αποθήκευση του προϊόντος.','JPG, PNG ή WebP, έως 5 MB','Αλλαγή τιμής'],
  'hu-HU': ['Termékek','Termékek keresése','Új termék','SKU','Név','Leírás','Kategória','Minden kategória','Eladási ár','Alacsony készlet figyelmeztetés','Termékkép (nem kötelező)','Kép kiválasztása','Termék mentése','Nem található termék.','Termékek betöltése…','A termékek betöltése nem sikerült.','A termék mentése nem sikerült.','JPG, PNG vagy WebP, legfeljebb 5 MB','Ár módosítása'],
  'ga-IE': ['Táirgí','Cuardaigh táirgí','Táirge nua','SKU','Ainm','Cur síos','Catagóir','Gach catagóir','Praghas díola','Foláireamh faoi stoc íseal','Íomhá táirge (roghnach)','Roghnaigh íomhá','Sábháil táirge','Níor aimsíodh táirgí.','Táirgí á lódáil…','Níorbh fhéidir na táirgí a lódáil.','Níorbh fhéidir an táirge a shábháil.','JPG, PNG nó WebP, suas le 5 MB','Athraigh praghas'],
  'it-IT': ['Prodotti','Cerca prodotti','Nuovo prodotto','SKU','Nome','Descrizione','Categoria','Tutte le categorie','Prezzo di vendita','Avviso scorte basse','Immagine del prodotto (opzionale)','Scegli immagine','Salva prodotto','Nessun prodotto trovato.','Caricamento prodotti…','Impossibile caricare i prodotti.','Impossibile salvare il prodotto.','JPG, PNG o WebP, fino a 5 MB','Modifica prezzo'],
  'lv-LV': ['Produkti','Meklēt produktus','Jauns produkts','SKU','Nosaukums','Apraksts','Kategorija','Visas kategorijas','Pārdošanas cena','Brīdinājums par maziem krājumiem','Produkta attēls (neobligāts)','Izvēlēties attēlu','Saglabāt produktu','Produkti nav atrasti.','Ielādē produktus…','Neizdevās ielādēt produktus.','Neizdevās saglabāt produktu.','JPG, PNG vai WebP, līdz 5 MB','Mainīt cenu'],
  'lt-LT': ['Produktai','Ieškoti produktų','Naujas produktas','SKU','Pavadinimas','Aprašymas','Kategorija','Visos kategorijos','Pardavimo kaina','Mažų atsargų įspėjimas','Produkto vaizdas (nebūtinas)','Pasirinkti vaizdą','Išsaugoti produktą','Produktų nerasta.','Įkeliami produktai…','Nepavyko įkelti produktų.','Nepavyko išsaugoti produkto.','JPG, PNG arba WebP, iki 5 MB','Keisti kainą'],
  'mt-MT': ['Prodotti','Fittex prodotti','Prodott ġdid','SKU','Isem','Deskrizzjoni','Kategorija','Il-kategoriji kollha','Prezz tal-bejgħ','Twissija ta’ stokk baxx','Immaġni tal-prodott (mhux obbligatorja)','Agħżel immaġni','Issejvja l-prodott','Ma nstab l-ebda prodott.','Qed jitgħabbew il-prodotti…','Ma setgħux jitgħabbew il-prodotti.','Ma setax jiġi ssejvjat il-prodott.','JPG, PNG jew WebP, sa 5 MB','Ibdel il-prezz'],
  'pl-PL': ['Produkty','Szukaj produktów','Nowy produkt','SKU','Nazwa','Opis','Kategoria','Wszystkie kategorie','Cena sprzedaży','Alert o niskim stanie','Zdjęcie produktu (opcjonalne)','Wybierz zdjęcie','Zapisz produkt','Nie znaleziono produktów.','Ładowanie produktów…','Nie udało się załadować produktów.','Nie udało się zapisać produktu.','JPG, PNG lub WebP, do 5 MB','Zmień cenę'],
  'pt-PT': ['Produtos','Pesquisar produtos','Novo produto','SKU','Nome','Descrição','Categoria','Todas as categorias','Preço de venda','Alerta de stock baixo','Imagem do produto (opcional)','Escolher imagem','Guardar produto','Não foram encontrados produtos.','A carregar produtos…','Não foi possível carregar os produtos.','Não foi possível guardar o produto.','JPG, PNG ou WebP, até 5 MB','Alterar preço'],
  'ro-RO': ['Produse','Caută produse','Produs nou','SKU','Nume','Descriere','Categorie','Toate categoriile','Preț de vânzare','Alertă de stoc redus','Imagine produs (opțională)','Alege imaginea','Salvează produsul','Nu s-au găsit produse.','Se încarcă produsele…','Produsele nu au putut fi încărcate.','Produsul nu a putut fi salvat.','JPG, PNG sau WebP, până la 5 MB','Modifică prețul'],
  'sk-SK': ['Produkty','Hľadať produkty','Nový produkt','SKU','Názov','Popis','Kategória','Všetky kategórie','Predajná cena','Upozornenie na nízky stav','Obrázok produktu (voliteľný)','Vybrať obrázok','Uložiť produkt','Nenašli sa žiadne produkty.','Načítavajú sa produkty…','Produkty sa nepodarilo načítať.','Produkt sa nepodarilo uložiť.','JPG, PNG alebo WebP, do 5 MB','Zmeniť cenu'],
  'sl-SI': ['Izdelki','Išči izdelke','Nov izdelek','SKU','Ime','Opis','Kategorija','Vse kategorije','Prodajna cena','Opozorilo o nizki zalogi','Slika izdelka (neobvezno)','Izberi sliko','Shrani izdelek','Ni najdenih izdelkov.','Nalaganje izdelkov…','Izdelkov ni bilo mogoče naložiti.','Izdelka ni bilo mogoče shraniti.','JPG, PNG ali WebP, do 5 MB','Spremeni ceno'],
  'es-ES': ['Productos','Buscar productos','Producto nuevo','SKU','Nombre','Descripción','Categoría','Todas las categorías','Precio de venta','Aviso de existencias bajas','Imagen del producto (opcional)','Elegir imagen','Guardar producto','No se encontraron productos.','Cargando productos…','No se pudieron cargar los productos.','No se pudo guardar el producto.','JPG, PNG o WebP, hasta 5 MB','Cambiar precio'],
  'sv-SE': ['Produkter','Sök produkter','Ny produkt','SKU','Namn','Beskrivning','Kategori','Alla kategorier','Försäljningspris','Varning för lågt lagersaldo','Produktbild (valfri)','Välj bild','Spara produkt','Inga produkter hittades.','Laddar produkter…','Det gick inte att läsa in produkterna.','Det gick inte att spara produkten.','JPG, PNG eller WebP, upp till 5 MB','Ändra pris'],
};

export function getProductMessage(locale: string, key: Key): string {
  if (key === 'publicVisible') return publicVisibleLabels[locale] ?? publicVisibleLabels['pt-BR'];
  if (key === 'thresholdHint') return thresholdHints[locale] ?? thresholdHints['pt-BR'];
  if (key === 'barcode') return barcodeLabels[locale] ?? barcodeLabels['en-GB'];
  const index = keys.indexOf(key);
  if (locale === 'pt-BR') return ptBR[index];
  const row = translations[locale];
  return row?.length === keys.length ? row[index] : ptBR[index];
}

export function productTranslationLocales(): readonly string[] {
  return interfaceLocaleOptions().map(locale => locale.code).filter(locale => locale === 'pt-BR' || translations[locale]?.length === keys.length);
}

export const productTranslationKeys = [...keys, 'barcode', 'publicVisible'] as const;
export const productTranslationMessageCount = productTranslationKeys.length;
