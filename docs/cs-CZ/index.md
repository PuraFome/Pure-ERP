---
title: Pure ERP — dokumentace MVP
layout: default
lang: cs-CZ
---

{% include docs-controls.html locale="cs-CZ" language_label="Jazyk" theme_label="Motiv" system_label="Systém" light_label="Světlý" dark_label="Tmavý" %}

# Pure ERP

Tato stránka popisuje, co ERP již umí, kde je příslušný kód a co zbývá dokončit pro MVP. Snímky obrazovek zachycují rozhraní s ukázkovými daty; odkazy vedou přímo do zdrojového kódu.

## Aktuální stav

- **Základ a přístup:** Go, Connect, Protocol Buffers, Angular Material a CockroachDB s TLS. Přihlášení, výběr prodejny po ověření hesla, opětovná kontrola členství, povinné TOTP pro správce a oprávnění ověřovaná na API. Nová hesla musí mít alespoň 12 znaků. Pozvánky a obnova hesla zatím chybí; SMTP bude možné nakonfigurovat.
- **Kategorie a produkty:** vytváření a úpravy kategorií; vyhledávání, úpravy, aktivace a deaktivace produktů. Prodejní cena je povinná, včetně nulové. Nahrávat lze JPG, PNG a WebP do 5 MB. Změny se zapisují do auditní stopy.
- **Zásoby:** počáteční stav, ruční příjem, úprava podle fyzické inventury, neměnná účetní kniha pohybů, historie a kontrolní porovnání. Snížení stavu vyžaduje správce; záporný stav není povolen. Zápisy chrání idempotentní klíče.
- **Pokladní terminály a směny:** správce registruje fyzické pokladny v Nastavení. Správce i prodavač vidí aktivní terminály a mohou směnu otevřít nebo uzavřít. Na terminálu smí být otevřená jen jedna směna. Přímé zadání vkladu či výběru smí provést pouze správce. Prodavač může požádat o vklad nebo výběr a správce žádost schválí či zamítne. Nevyřízená žádost brání uzavření směny.
- **Rozhraní:** dostupné trasy jsou `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` a `/cash`. Aplikace nabízí 25 lokalizací: 24 úředních jazyků EU a brazilskou portugalštinu. Motiv lze nastavit podle systému, na světlý nebo tmavý a volba se ukládá.

**Odkazy na kód:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Obrazovky

{% include docs-screenshot.html locale="cs-CZ" screen="categories" alt="Kategorie" light_label="Světlý" dark_label="Tmavý" %}

{% include docs-screenshot.html locale="cs-CZ" screen="products" alt="Produkty" light_label="Světlý" dark_label="Tmavý" %}

{% include docs-screenshot.html locale="cs-CZ" screen="inventory" alt="Zásoby" light_label="Světlý" dark_label="Tmavý" %}

{% include docs-screenshot.html locale="cs-CZ" screen="cash-registers" alt="Fyzické pokladní terminály" light_label="Světlý" dark_label="Tmavý" %}

{% include docs-screenshot.html locale="cs-CZ" screen="cash-session" alt="Otevřená pokladní směna" light_label="Světlý" dark_label="Tmavý" %}

{% include docs-screenshot.html locale="cs-CZ" screen="sales" alt="Obrazovka prodeje" light_label="Světlý" dark_label="Tmavý" %}

Vrácení může být částečné nebo úplné. Na sklad se vracejí jen schválené kusy k dalšímu prodeji; vrácení peněz je omezeno na přijaté platby a vyžaduje schválení správce.

Prodej se zaznamenává v otevřené pokladní relaci. Platby lze rozdělit; účtenka není daňovým dokladem.

## Testy a omezení

CI spouští testy Go, unit testy Angularu a Playwright. Testy v prohlížeči používají simulované API; neověřují transakce v CockroachDB ani skutečné vystavení daňového dokladu. Zbývají testy souběžného prodeje, bezpečnostní testy izolace tenantů a obnova zálohy. Automatické měření kontrastu podle WCAG 2.2 AA také čeká na doplnění.

Prodeje zatím nemění stav pokladny. Služba odmítne uzavření, pokud je čítač nevyřešených daňových dokladů vyšší než nula, budoucí tok prodeje a dokladů jej ale zatím neaktualizuje. NFC-e pro Brazílii a upozornění pro ostatní země jsou plánované, nikoli dokončené.

## Aktuální plán MVP

1. Propojit prodeje a daňové stavy se zůstatkem a uzavřením pokladny; žádosti a schvalování už fungují.
2. Dokončit interní prodej: košík, přepočet cen na serveru, rozdělené platby, idempotence a atomické snížení zásob.
3. Vrácení je implementováno v API a na `/sales`: zaznamenává důvod a množství k dalšímu prodeji nebo likvidaci; vrácení peněz do výše přijatých plateb schvaluje pouze správce.
4. Implementovat NFC-e model 65 pro Brazílii: účetním ověřené daňové údaje, zabezpečený certifikát a CSC, tvorbu a podpis XML, první testy v São Paulu, odpovědi a odmítnutí SEFAZ, uložení XML/protokolu, DANFE s QR kódem, storno a povolený nouzový režim.
5. V ostatních zemích zobrazit upozornění, že je fiskální funkce ve vývoji, a ponechat ji vypnutou; integrace řešit až po MVP.
6. Připravit responzivní veřejný katalog a interní seznam požadavků na nedostupné zboží.
7. Doplnit přehled, reporty prodeje/pokladny/zásob, CSV import/export, pozvánky a obnovu hesla přes konfigurovatelné SMTP.
8. Před vydáním otestovat souběh a izolaci, zkontrolovat překlady a přístupnost, zálohování a obnovu, ochranu soukromí i daňový postup.

[Oficiální seznam jazyků EU](https://european-union.europa.eu/principles-countries-history/languages_en) · [Zdrojový kód](https://github.com/PuraFome/Pure-ERP) · [Hlavní dokumentace v brazilské portugalštině]({{ '/' | relative_url }})


