type Copy = { title: string; loading: string; empty: string; unavailable: string; available: string; outOfStock: string };

const copy: Record<string, Copy> = {
  'pt-BR': { title: 'Catálogo', loading: 'Carregando produtos…', empty: 'Nenhum produto está publicado neste catálogo.', unavailable: 'Não foi possível carregar este catálogo.', available: 'Em estoque', outOfStock: 'Indisponível' },
  'bg-BG': { title: 'Каталог', loading: 'Продуктите се зареждат…', empty: 'В този каталог няма публикувани продукти.', unavailable: 'Каталогът не може да бъде зареден.', available: 'В наличност', outOfStock: 'Няма наличност' },
  'hr-HR': { title: 'Katalog', loading: 'Učitavanje proizvoda…', empty: 'U ovom katalogu nema objavljenih proizvoda.', unavailable: 'Katalog se ne može učitati.', available: 'Na zalihi', outOfStock: 'Nedostupno' },
  'cs-CZ': { title: 'Katalog', loading: 'Načítání produktů…', empty: 'V tomto katalogu nejsou zveřejněné žádné produkty.', unavailable: 'Katalog se nepodařilo načíst.', available: 'Skladem', outOfStock: 'Nedostupné' },
  'da-DK': { title: 'Katalog', loading: 'Indlæser produkter…', empty: 'Der er ingen offentliggjorte produkter i kataloget.', unavailable: 'Kataloget kunne ikke indlæses.', available: 'På lager', outOfStock: 'Ikke tilgængelig' },
  'nl-NL': { title: 'Catalogus', loading: 'Producten laden…', empty: 'Er zijn geen producten gepubliceerd in deze catalogus.', unavailable: 'Deze catalogus kon niet worden geladen.', available: 'Op voorraad', outOfStock: 'Niet beschikbaar' },
  'en-GB': { title: 'Catalogue', loading: 'Loading products…', empty: 'No products are published in this catalogue.', unavailable: 'This catalogue could not be loaded.', available: 'In stock', outOfStock: 'Unavailable' },
  'et-EE': { title: 'Kataloog', loading: 'Tooteid laaditakse…', empty: 'Selles kataloogis pole avaldatud tooteid.', unavailable: 'Kataloogi ei saanud laadida.', available: 'Laos', outOfStock: 'Pole saadaval' },
  'fi-FI': { title: 'Luettelo', loading: 'Ladataan tuotteita…', empty: 'Tässä luettelossa ei ole julkaistuja tuotteita.', unavailable: 'Luettelon lataaminen epäonnistui.', available: 'Varastossa', outOfStock: 'Ei saatavilla' },
  'fr-FR': { title: 'Catalogue', loading: 'Chargement des produits…', empty: 'Aucun produit n’est publié dans ce catalogue.', unavailable: 'Impossible de charger ce catalogue.', available: 'En stock', outOfStock: 'Indisponible' },
  'de-DE': { title: 'Katalog', loading: 'Produkte werden geladen…', empty: 'In diesem Katalog sind keine Produkte veröffentlicht.', unavailable: 'Dieser Katalog konnte nicht geladen werden.', available: 'Auf Lager', outOfStock: 'Nicht verfügbar' },
  'el-GR': { title: 'Κατάλογος', loading: 'Φόρτωση προϊόντων…', empty: 'Δεν υπάρχουν δημοσιευμένα προϊόντα σε αυτόν τον κατάλογο.', unavailable: 'Δεν ήταν δυνατή η φόρτωση του καταλόγου.', available: 'Σε απόθεμα', outOfStock: 'Μη διαθέσιμο' },
  'hu-HU': { title: 'Katalógus', loading: 'Termékek betöltése…', empty: 'Ebben a katalógusban nincs közzétett termék.', unavailable: 'A katalógus nem tölthető be.', available: 'Raktáron', outOfStock: 'Nem érhető el' },
  'ga-IE': { title: 'Catalóg', loading: 'Táirgí á lódáil…', empty: 'Níl aon táirge foilsithe sa chatalóg seo.', unavailable: 'Níorbh fhéidir an catalóg a lódáil.', available: 'Ar fáil i stoc', outOfStock: 'Níl sé ar fáil' },
  'it-IT': { title: 'Catalogo', loading: 'Caricamento prodotti…', empty: 'Non ci sono prodotti pubblicati in questo catalogo.', unavailable: 'Impossibile caricare questo catalogo.', available: 'Disponibile', outOfStock: 'Non disponibile' },
  'lv-LV': { title: 'Katalogs', loading: 'Ielādē produktus…', empty: 'Šajā katalogā nav publicētu produktu.', unavailable: 'Neizdevās ielādēt katalogu.', available: 'Ir noliktavā', outOfStock: 'Nav pieejams' },
  'lt-LT': { title: 'Katalogas', loading: 'Įkeliami produktai…', empty: 'Šiame kataloge nėra paskelbtų produktų.', unavailable: 'Nepavyko įkelti katalogo.', available: 'Yra sandėlyje', outOfStock: 'Nepasiekiama' },
  'mt-MT': { title: 'Katalgu', loading: 'Qed jitgħabbew il-prodotti…', empty: 'Ma hemm l-ebda prodott ippubblikat f’dan il-katalgu.', unavailable: 'Ma setax jitgħabba dan il-katalgu.', available: 'Fl-istokk', outOfStock: 'Mhux disponibbli' },
  'pl-PL': { title: 'Katalog', loading: 'Ładowanie produktów…', empty: 'W tym katalogu nie ma opublikowanych produktów.', unavailable: 'Nie udało się wczytać katalogu.', available: 'Dostępny w magazynie', outOfStock: 'Niedostępny' },
  'pt-PT': { title: 'Catálogo', loading: 'A carregar produtos…', empty: 'Não existem produtos publicados neste catálogo.', unavailable: 'Não foi possível carregar este catálogo.', available: 'Em stock', outOfStock: 'Indisponível' },
  'ro-RO': { title: 'Catalog', loading: 'Se încarcă produsele…', empty: 'Nu există produse publicate în acest catalog.', unavailable: 'Catalogul nu a putut fi încărcat.', available: 'În stoc', outOfStock: 'Indisponibil' },
  'sk-SK': { title: 'Katalóg', loading: 'Načítavajú sa produkty…', empty: 'V tomto katalógu nie sú zverejnené žiadne produkty.', unavailable: 'Katalóg sa nepodarilo načítať.', available: 'Na sklade', outOfStock: 'Nedostupné' },
  'sl-SI': { title: 'Katalog', loading: 'Nalaganje izdelkov…', empty: 'V tem katalogu ni objavljenih izdelkov.', unavailable: 'Kataloga ni bilo mogoče naložiti.', available: 'Na zalogi', outOfStock: 'Ni na voljo' },
  'es-ES': { title: 'Catálogo', loading: 'Cargando productos…', empty: 'No hay productos publicados en este catálogo.', unavailable: 'No se pudo cargar este catálogo.', available: 'En existencias', outOfStock: 'No disponible' },
  'sv-SE': { title: 'Katalog', loading: 'Laddar produkter…', empty: 'Inga produkter har publicerats i den här katalogen.', unavailable: 'Katalogen kunde inte läsas in.', available: 'I lager', outOfStock: 'Inte tillgänglig' },
};

export function getPublicCatalogCopy(locale: string): Copy {
  return copy[locale] ?? copy['pt-BR'];
}

export function publicCatalogLocales(): readonly string[] {
  return Object.keys(copy);
}
