---
title: Pure ERP — dokumentacja MVP
layout: default
lang: pl-PL
---

{% include docs-controls.html locale="pl-PL" language_label="Język" theme_label="Motyw" system_label="Systemowy" light_label="Jasny" dark_label="Ciemny" %}

# Pure ERP

Dokumentacja opisuje dostępne już funkcje, powiązane miejsca w kodzie i zadania pozostałe do MVP. Zrzuty ekranu przedstawiają aplikację z przykładowymi danymi.

## Aktualny stan

- **Podstawa i dostęp:** Go, Connect, Protocol Buffers, Angular Material oraz CockroachDB z TLS. Logowanie, wybór sklepu po weryfikacji hasła, ponowna weryfikacja członkostwa, obowiązkowe TOTP dla administratorów i uprawnienia sprawdzane przez API. Nowe hasła muszą mieć co najmniej 12 znaków. Zaproszenia i odzyskiwanie hasła nie są jeszcze gotowe; SMTP będzie konfigurowalne.
- **Kategorie i produkty:** tworzenie i edycja kategorii; wyszukiwanie, edycja, aktywowanie i dezaktywowanie produktów. Cena sprzedaży jest wymagana, także zerowa. Obrazy JPG, PNG i WebP do 5 MB. Zmiany są audytowane.
- **Magazyn:** stan początkowy, przyjęcia, korekty na podstawie inwentaryzacji, niezmienny rejestr ruchów, historia i uzgadnianie. Zmniejszenie stanu wymaga administratora; ujemny stan jest odrzucany. Zapisy chronią klucze idempotencji.
- **Kasy:** administrator rejestruje fizyczne terminale w Ustawieniach. Administratorzy i sprzedawcy widzą aktywne terminale i mogą otworzyć lub zamknąć sesję; na terminal przypada najwyżej jedna otwarta sesja. Bezpośrednie wpłaty i wypłaty księguje wyłącznie administrator. Sprzedawca może złożyć wniosek o wpłatę lub wypłatę, a administrator go zatwierdza albo odrzuca. Oczekujący wniosek blokuje zamknięcie kasy.
- **Interfejs:** ścieżki `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` i `/cash`. Aplikacja obsługuje 25 lokalizacji: 24 języki urzędowe UE i portugalski brazylijski. Domyślnie motyw podąża za systemem; można wybrać i zapisać jasny albo ciemny.

**Odnośniki do kodu:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Ekrany

{% include docs-screenshot.html locale="pl-PL" screen="categories" alt="Kategorie" light_label="Jasny" dark_label="Ciemny" %}

{% include docs-screenshot.html locale="pl-PL" screen="products" alt="Produkty" light_label="Jasny" dark_label="Ciemny" %}

{% include docs-screenshot.html locale="pl-PL" screen="inventory" alt="Magazyn" light_label="Jasny" dark_label="Ciemny" %}

{% include docs-screenshot.html locale="pl-PL" screen="cash-registers" alt="Terminale kasowe" light_label="Jasny" dark_label="Ciemny" %}

{% include docs-screenshot.html locale="pl-PL" screen="cash-session" alt="Otwarta sesja kasowa" light_label="Jasny" dark_label="Ciemny" %}

{% include docs-screenshot.html locale="pl-PL" screen="sales" alt="Ekran sprzedaży" light_label="Jasny" dark_label="Ciemny" %}

Zwrot może być częściowy lub całkowity. Do zapasów wracają tylko towary dopuszczone do ponownej sprzedaży; zwrot pieniędzy nie przekracza otrzymanych płatności i wymaga zatwierdzenia administratora.

Sprzedaż jest rejestrowana w otwartej sesji kasy. Płatności można podzielić; paragon nie jest dokumentem fiskalnym.

## Testy i ograniczenia

CI uruchamia testy Go, testy jednostkowe Angular i Playwright. Testy przeglądarkowe używają imitowanego API; nie dowodzą transakcji CockroachDB ani prawdziwej akceptacji urzędu skarbowego. Pozostają testy równoległej sprzedaży, prób obejścia izolacji tenantów i odtworzenia kopii zapasowej. Brakuje też automatycznego pomiaru kontrastu WCAG 2.2 AA.

Sprzedaż nie zmienia jeszcze salda kasy. Usługa blokuje zamknięcie, gdy licznik nierozstrzygniętych dokumentów fiskalnych przekracza zero, ale przyszły przepływ sprzedaży i dokumentów jeszcze go nie aktualizuje. Brazylijskie NFC-e i komunikat dla innych krajów są zaplanowane, lecz niezaimplementowane.

## Aktualny plan MVP

1. Powiązać sprzedaż i statusy fiskalne ze stanem oraz zamknięciem kasy; wnioski i zatwierdzanie już działają.
2. Zbudować sprzedaż wewnętrzną z koszykiem, ceną obliczaną po stronie serwera, płatnościami dzielonymi, idempotencją i atomowym zmniejszeniem stanu.
3. Zwroty są dostępne w API i na stronie `/sales`: zapisywany jest powód oraz ilości do ponownej sprzedaży lub utylizacji; zwrot do wysokości otrzymanych płatności zatwierdza administrator.
4. Zrealizować brazylijskie NFC-e model 65: dane podatkowe zatwierdzone przez księgowego, chroniony certyfikat i CSC, generowanie i podpis XML, homologacja w São Paulo, odpowiedzi i odrzucenia SEFAZ, przechowywanie XML/protokołu, DANFE z QR, anulowanie i awaryjny tryb dozwolony przez stan.
5. W innych krajach informować, że wystawianie dokumentów fiskalnych jest w trakcie prac, i wyłączyć tę funkcję; integracje krajowe ocenić po MVP.
6. Utworzyć responsywny katalog publiczny i wewnętrzną kolejkę próśb o uzupełnienie zapasów.
7. Dodać pulpit, raporty sprzedaży/kas/magazynu, import i eksport CSV, zaproszenia i odzyskiwanie hasła przez konfigurowalne SMTP.
8. Przed premierą sprawdzić współbieżność i izolację, przejrzeć tłumaczenia i dostępność, potwierdzić kopie i odtwarzanie oraz zweryfikować prywatność i brazylijskie procedury podatkowe.

[Języki urzędowe UE](https://european-union.europa.eu/principles-countries-history/languages_en) · [Kod źródłowy](https://github.com/PuraFome/Pure-ERP) · [Główna dokumentacja po portugalsku brazylijskim]({{ '/' | relative_url }})


