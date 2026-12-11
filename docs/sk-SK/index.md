---
title: Pure ERP — dokumentácia MVP
layout: default
lang: sk-SK
---

{% include docs-controls.html locale="sk-SK" language_label="Jazyk" theme_label="Vzhľad" system_label="Systémový" light_label="Svetlý" dark_label="Tmavý" %}

# Pure ERP

Dokumentácia opisuje už dostupné funkcie, súvisiace odkazy na kód a zostávajúcu prácu pre MVP. Snímky obrazovky zobrazujú aplikáciu so skúšobnými údajmi.

## Aktuálna implementácia

- **Základ a prístup:** Go, Connect, Protocol Buffers, Angular Material a CockroachDB s TLS. Prihlásenie, výber predajne po overení hesla, opätovné overenie členstva, povinné TOTP pre správcov a oprávnenia kontrolované API. Nové heslá musia mať aspoň 12 znakov. Pozvánky a obnova hesla ešte nie sú hotové; SMTP bude konfigurovateľné.
- **Kategórie a produkty:** vytváranie a úprava kategórií; vyhľadávanie, úprava, aktivácia a deaktivácia produktov. Predajná cena je povinná, aj keď je nulová. Obrázky JPG, PNG a WebP do 5 MB. Zmeny sa zaznamenávajú v audite.
- **Zásoby:** počiatočný stav, príjem, úpravy podľa fyzickej inventúry, nemenný denník pohybov, história a zosúladenie. Zníženie vyžaduje správcu; záporný stav sa odmietne. Zápisy chránia idempotentné kľúče.
- **Pokladnice:** správca registruje fyzické terminály v Nastaveniach. Správcovia a predajcovia vidia aktívne terminály a môžu otvoriť alebo zavrieť reláciu; na termináli môže byť otvorená iba jedna relácia. Priamy vklad alebo výber zaznamenáva iba správca. Predajca môže požiadať o vklad alebo výber a správca žiadosť schváli či zamietne. Nevybavená žiadosť bráni uzavretiu pokladnice.
- **Rozhranie:** trasy `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` a `/cash`. Aplikácia podporuje 25 lokalizácií: 24 úradných jazykov EÚ a brazílsku portugalčinu. Téma sa predvolene riadi systémom; možno vybrať a uložiť aj svetlú alebo tmavú.

**Odkazy na kód:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Obrazovky

{% include docs-screenshot.html locale="sk-SK" screen="categories" alt="Kategórie" light_label="Svetlý" dark_label="Tmavý" %}

{% include docs-screenshot.html locale="sk-SK" screen="products" alt="Produkty" light_label="Svetlý" dark_label="Tmavý" %}

{% include docs-screenshot.html locale="sk-SK" screen="inventory" alt="Zásoby" light_label="Svetlý" dark_label="Tmavý" %}

{% include docs-screenshot.html locale="sk-SK" screen="cash-registers" alt="Pokladničné terminály" light_label="Svetlý" dark_label="Tmavý" %}

{% include docs-screenshot.html locale="sk-SK" screen="cash-session" alt="Otvorená pokladničná relácia" light_label="Svetlý" dark_label="Tmavý" %}

{% include docs-screenshot.html locale="sk-SK" screen="sales" alt="Obrazovka predaja" light_label="Svetlý" dark_label="Tmavý" %}

Vrátenie môže byť čiastočné alebo úplné. Na sklad sa vrátia iba položky schválené na ďalší predaj; refundácia je obmedzená na prijaté platby a vyžaduje schválenie správcu.

Predaj sa zaznamenáva v otvorenej pokladničnej relácii. Platby možno rozdeliť; účtenka nie je daňový doklad.

## Testy a obmedzenia

CI spúšťa Go testy, Angular jednotkové testy a Playwright. Testy v prehliadači používajú simulované API; nedokazujú transakcie CockroachDB ani skutočné schválenie daňovým úradom. Chýbajú testy súbežného predaja, adversariálne kontroly izolácie tenantov a skúška obnovy zálohy. Nedokončené je aj automatické meranie kontrastu WCAG 2.2 AA.

Predaj zatiaľ nemení zostatok pokladnice. Služba blokuje zatvorenie, keď je počet nevyriešených daňových dokladov vyšší ako nula, budúci tok predaja a dokladov však tento počítadlo ešte neaktualizuje. Brazílske NFC-e a upozornenie pre ostatné krajiny sú plánované, nie implementované.

## Aktuálny plán MVP

1. Prepojiť predaj a daňové stavy so zostatkom a zatvorením pokladnice; žiadosti a schvaľovanie už fungujú.
2. Vybudovať interný predaj s košíkom, cenou prepočítanou na serveri, rozdelenými platbami, idempotenciou a atómovým odpočítaním zásob.
3. Vrátenie je implementované v API aj na stránke `/sales`: zaznamená sa dôvod a množstvo na ďalší predaj alebo likvidáciu; refundáciu do výšky prijatých platieb schvaľuje iba správca.
4. Implementovať brazílske NFC-e model 65: daňové údaje overené účtovníkom, chránený certifikát a CSC, vytvorenie a podpis XML, homologácia v São Paule, odpovede a zamietnutia SEFAZ, uchovanie XML/protokolu, DANFE s QR kódom, zrušenie a štátom povolený núdzový postup.
5. V ostatných krajinách zobraziť informáciu, že daňové vystavovanie sa pripravuje, a funkciu vypnúť; národné integrácie posúdiť po MVP.
6. Vytvoriť responzívny verejný katalóg a interný rad požiadaviek na doplnenie zásob.
7. Pridať prehľadový panel, reporty predaja/pokladnice/zásob, import/export CSV, pozvánky a obnovu hesla cez konfigurovateľné SMTP.
8. Pred spustením otestovať súbežnosť a izoláciu, preveriť preklady a prístupnosť, preukázať zálohovanie/obnovu a overiť súkromie aj brazílske daňové postupy.

[Úradné jazyky EÚ](https://european-union.europa.eu/principles-countries-history/languages_en) · [Zdrojový kód](https://github.com/PuraFome/Pure-ERP) · [Hlavná dokumentácia v brazílskej portugalčine]({{ '/' | relative_url }})


