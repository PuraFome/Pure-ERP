import { supportedInterfaceLocales } from '../locale-translations';

const labels: Record<string, string> = {
  'pt-BR': 'Novas solicitações do catálogo',
  'bg-BG': 'Нови заявки от каталога',
  'hr-HR': 'Novi zahtjevi iz kataloga',
  'cs-CZ': 'Nové požadavky z katalogu',
  'da-DK': 'Nye katalogforespørgsler',
  'nl-NL': 'Nieuwe catalogusaanvragen',
  'en-GB': 'New catalogue requests',
  'et-EE': 'Uued kataloogipäringud',
  'fi-FI': 'Uudet katalogipyynnöt',
  'fr-FR': 'Nouvelles demandes du catalogue',
  'de-DE': 'Neue Kataloganfragen',
  'el-GR': 'Νέα αιτήματα καταλόγου',
  'hu-HU': 'Új katalóguskérések',
  'it-IT': 'Nuove richieste dal catalogo',
  'ja-JP': '新しいカタログリクエスト',
  'ko-KR': '새 카탈로그 요청',
  'lv-LV': 'Jauni kataloga pieprasījumi',
  'lt-LT': 'Naujos katalogo užklausos',
  'nb-NO': 'Nye katalogforespørsler',
  'pl-PL': 'Nowe zapytania z katalogu',
  'ro-RO': 'Solicitări noi din catalog',
  'ru-RU': 'Новые запросы из каталога',
  'sk-SK': 'Nové požiadavky z katalógu',
  'es-ES': 'Nuevas solicitudes del catálogo',
  'sv-SE': 'Nya katalogförfrågningar',
  'tr-TR': 'Yeni katalog talepleri',
  'uk-UA': 'Нові запити з каталогу',
  'zh-CN': '新的目录请求',
};

export function getNewCatalogRequestsLabel(locale: string): string {
  return labels[locale] ?? labels['en-GB'];
}

export function hasNewCatalogRequestsLabelsForAllLocales(): boolean {
  return supportedInterfaceLocales.every(locale => Boolean(labels[locale]));
}
