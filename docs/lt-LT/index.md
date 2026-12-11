---
title: Pure ERP — MVP dokumentacija
layout: default
lang: lt-LT
---

{% include docs-controls.html locale="lt-LT" language_label="Kalba" theme_label="Tema" system_label="Sistema" light_label="Šviesi" dark_label="Tamsi" %}

# Pure ERP

Šioje dokumentacijoje aprašytos jau veikiančios funkcijos, susijusios kodo nuorodos ir MVP dar likę darbai. Ekrano kopijose pateikta programa su bandomaisiais duomenimis.

## Dabartinė įgyvendinimo būklė

- **Pagrindas ir prieiga:** Go, Connect, Protocol Buffers, Angular Material ir CockroachDB su TLS. Prisijungimas, parduotuvės pasirinkimas patikrinus slaptažodį, narystės pakartotinis tikrinimas, privalomas TOTP administratoriams ir API tikrinamos teisės. Naują slaptažodį turi sudaryti bent 12 simbolių. Kvietimai ir slaptažodžio atkūrimas dar neįgyvendinti; SMTP bus konfigūruojamas.
- **Kategorijos ir produktai:** kategorijų kūrimas ir keitimas; produktų paieška, redagavimas, aktyvinimas ir išjungimas. Pardavimo kaina privaloma, įskaitant nulį. JPG, PNG ir WebP vaizdai iki 5 MB. Pakeitimai audituojami.
- **Atsargos:** pradinis likutis, gavimai, inventorizacijos koregavimai, nekintamas judėjimų žurnalas, istorija ir sutikrinimas. Likučiui mažinti reikia administratoriaus; neigiamas likutis atmetamas. Įrašus apsaugo idempotentiškumo raktai.
- **Kasos:** administratorius nustatymuose registruoja fizinius terminalus. Administratoriai ir pardavėjai mato aktyvius terminalus ir gali atidaryti arba uždaryti seansą; viename terminale vienu metu leidžiamas tik vienas atviras seansas. Tiesioginį įnešimą ar išėmimą registruoja tik administratorius. Pardavėjas gali prašyti įnešimo arba išėmimo, o administratorius prašymą patvirtina arba atmeta. Laukiantis prašymas neleidžia uždaryti kasos.
- **Sąsaja:** maršrutai `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` ir `/cash`. Programa palaiko 25 lokalizacijas: 24 oficialias ES kalbas ir Brazilijos portugalų kalbą. Tema pagal numatytuosius nustatymus seka sistemos nuostatą; galima pasirinkti ir išsaugoti šviesią arba tamsią temą.

**Kodo nuorodos:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Ekranai

{% include docs-screenshot.html locale="lt-LT" screen="categories" alt="Kategorijos" light_label="Šviesi" dark_label="Tamsi" %}

{% include docs-screenshot.html locale="lt-LT" screen="products" alt="Produktai" light_label="Šviesi" dark_label="Tamsi" %}

{% include docs-screenshot.html locale="lt-LT" screen="inventory" alt="Atsargos" light_label="Šviesi" dark_label="Tamsi" %}

{% include docs-screenshot.html locale="lt-LT" screen="cash-registers" alt="Kasos terminalai" light_label="Šviesi" dark_label="Tamsi" %}

{% include docs-screenshot.html locale="lt-LT" screen="cash-session" alt="Atviras kasos seansas" light_label="Šviesi" dark_label="Tamsi" %}

{% include docs-screenshot.html locale="lt-LT" screen="sales" alt="Pardavimo ekranas" light_label="Šviesi" dark_label="Tamsi" %}

Grąžinimas gali būti dalinis arba visas. Į atsargas grąžinamos tik perparduoti patvirtintos prekės; grąžinama suma negali viršyti gautų mokėjimų ir ją turi patvirtinti administratorius.

Pardavimas registruojamas atviroje kasos sesijoje. Mokėjimus galima padalyti; kvitas nėra fiskalinis dokumentas.

## Testai ir apribojimai

CI vykdo Go, Angular vienetų ir Playwright testus. Naršyklės testuose naudojama imituota API; jie neįrodo CockroachDB operacijų ar realaus mokesčių institucijos leidimo. Dar reikia lygiagrečių pardavimų, tenantų izoliacijos saugumo ir atsarginės kopijos atkūrimo testų. Taip pat dar nėra automatinio WCAG 2.2 AA kontrasto matavimo.

Pardavimai dar nekeičia kasos likučio. Paslauga neleidžia uždaryti kasos, kai neišspręstų fiskalinių dokumentų skaitiklis didesnis už nulį, tačiau būsimas pardavimo ir dokumentų srautas šio skaitiklio dar neatnaujina. Brazilijos NFC-e ir pranešimas kitoms šalims suplanuoti, bet neįgyvendinti.

## Dabartinis MVP planas

1. Susieti pardavimus ir fiskalines būsenas su kasos likučiu bei uždarymu; prašymai ir patvirtinimai jau veikia.
2. Sukurti vidinį pardavimą su krepšeliu, serverio kainos skaičiavimu, daliniais mokėjimais, idempotentiškumu ir atominiu atsargų sumažinimu.
3. Grąžinimai įgyvendinti API ir `/sales`: įrašoma priežastis ir perparduodamas arba nurašomas kiekis; grąžinimą iki gautų mokėjimų sumos tvirtina tik administratorius.
4. Įgyvendinti Brazilijos NFC-e 65 modelį: buhalterio patvirtinti mokesčių duomenys, apsaugotas sertifikatas ir CSC, XML generavimas bei pasirašymas, homologacija San Paule, SEFAZ atsakymai ir atmetimai, XML/protokolo saugojimas, DANFE su QR, atšaukimas ir valstijos leidžiama veiklos tęstinumo procedūra.
5. Kitose šalyse rodyti, kad fiskalinis išrašymas kuriamas, ir funkciją išjungti; nacionalines integracijas vertinti po MVP.
6. Sukurti adaptyvų viešą katalogą ir vidinę atsargų papildymo prašymų eilę.
7. Pridėti skydelį, pardavimų/kasos/atsargų ataskaitas, CSV importą ir eksportą, kvietimus bei slaptažodžio atkūrimą per konfigūruojamą SMTP.
8. Prieš paleidimą išbandyti lygiagretumą ir izoliaciją, peržiūrėti vertimus ir prieinamumą, įrodyti atsarginės kopijos atkūrimą bei patvirtinti privatumo ir Brazilijos mokesčių procedūras.

[Oficialios ES kalbos](https://european-union.europa.eu/principles-countries-history/languages_en) · [Šaltinio kodas](https://github.com/PuraFome/Pure-ERP) · [Pagrindinė dokumentacija Brazilijos portugalų kalba]({{ '/' | relative_url }})



