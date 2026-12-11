---
title: Pure ERP — MVP dokumentācija
layout: default
lang: lv-LV
---

{% include docs-controls.html locale="lv-LV" language_label="Valoda" theme_label="Tēma" system_label="Sistēma" light_label="Gaišs" dark_label="Tumšs" %}

# Pure ERP

Šajā dokumentācijā apkopotas jau pieejamās funkcijas, to koda atsauces un MVP vēl veicamie darbi. Ekrānattēlos redzama lietotne ar demonstrācijas datiem.

## Pašreizējā ieviešana

- **Pamats un piekļuve:** Go, Connect, Protocol Buffers, Angular Material un CockroachDB ar TLS. Pieteikšanās, veikala izvēle pēc paroles pārbaudes, dalības atkārtota pārbaude, obligāts TOTP administratoriem un API pārbaudītas atļaujas. Jaunām parolēm vajadzīgas vismaz 12 rakstzīmes. Uzaicinājumi un paroles atjaunošana vēl nav izveidoti; SMTP būs konfigurējams.
- **Kategorijas un produkti:** kategoriju izveide un rediģēšana; produktu meklēšana, rediģēšana, aktivizēšana un deaktivizēšana. Pārdošanas cena ir obligāta, arī nulle. JPG, PNG un WebP attēli līdz 5 MB. Izmaiņas tiek auditētas.
- **Krājumi:** sākuma atlikums, saņemšana, fiziskās inventarizācijas korekcijas, nemaināms kustību žurnāls, vēsture un salīdzināšana. Atlikuma samazināšanai vajadzīgs administrators; negatīvs atlikums tiek noraidīts. Rakstīšanu aizsargā idempotences atslēgas.
- **Kases:** administrators sadaļā Iestatījumi reģistrē fiziskos termināļus. Administratori un pārdevēji redz aktīvos termināļus un var atvērt vai aizvērt sesiju; katram terminālim vienlaikus pieļaujama viena atvērta sesija. Tieši iemaksu vai izmaksu reģistrē tikai administrators. Pārdevējs var pieprasīt iemaksu vai izmaksu, un administrators to apstiprina vai noraida. Neizskatīts pieprasījums neļauj aizvērt kasi.
- **Saskarne:** maršruti `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` un `/cash`. Lietotnei ir 25 lokalizācijas: 24 ES oficiālās valodas un Brazīlijas portugāļu valoda. Motīvs pēc noklusējuma seko sistēmai; var izvēlēties un saglabāt arī gaišu vai tumšu motīvu.

**Atsauces uz kodu:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Ekrāni

{% include docs-screenshot.html locale="lv-LV" screen="categories" alt="Kategorijas" light_label="Gaišs" dark_label="Tumšs" %}

{% include docs-screenshot.html locale="lv-LV" screen="products" alt="Produkti" light_label="Gaišs" dark_label="Tumšs" %}

{% include docs-screenshot.html locale="lv-LV" screen="inventory" alt="Krājumi" light_label="Gaišs" dark_label="Tumšs" %}

{% include docs-screenshot.html locale="lv-LV" screen="cash-registers" alt="Kases termināļi" light_label="Gaišs" dark_label="Tumšs" %}

{% include docs-screenshot.html locale="lv-LV" screen="cash-session" alt="Atvērta kases sesija" light_label="Gaišs" dark_label="Tumšs" %}

{% include docs-screenshot.html locale="lv-LV" screen="sales" alt="Pārdošanas ekrāns" light_label="Gaišs" dark_label="Tumšs" %}

Atgriešana var būt daļēja vai pilna. Krājumā atgriež tikai tālākai pārdošanai apstiprinātās preces; atmaksa nepārsniedz saņemtos maksājumus un ir jāapstiprina administratoram.

Pārdošana tiek reģistrēta atvērtā kases sesijā. Maksājumus var sadalīt; čeks nav fiskāls dokuments.

## Testi un ierobežojumi

CI izpilda Go, Angular vienību un Playwright testus. Pārlūka testi izmanto API imitāciju; tie nepierāda CockroachDB transakcijas vai īstu nodokļu iestādes atļauju. Vēl jāveic vienlaicīgas pārdošanas testi, tenant izolācijas drošības pārbaudes un dublējuma atjaunošanas izmēģinājums. Nav arī automātiskas WCAG 2.2 AA kontrasta mērīšanas.

Pārdošana vēl nemaina kases atlikumu. Pakalpojums neļauj aizvērt sesiju, ja neatrisināto nodokļu dokumentu skaits pārsniedz nulli, taču plānotā pārdošanas/dokumentu plūsma šo skaitītāju vēl neatjaunina. Brazīlijas NFC-e un paziņojums citām valstīm ir plānā, bet nav ieviesti.

## Pašreizējais MVP plāns

1. Sasaistīt pārdošanu un nodokļu statusu ar kases atlikumu un slēgšanu; pieprasījumi un apstiprināšana jau darbojas.
2. Ieviest iekšējo pārdošanu ar grozu, servera cenu aprēķinu, dalītiem maksājumiem, idempotenci un atomisku krājumu samazināšanu.
3. Atgriešana ir ieviesta API un `/sales`: tiek reģistrēts iemesls un daudzums tālākpārdošanai vai norakstīšanai; atmaksu saņemto maksājumu apmērā apstiprina tikai administrators.
4. Ieviest Brazīlijas NFC-e modeli 65: grāmatveža pārbaudīti nodokļu dati, aizsargāts sertifikāts un CSC, XML ģenerēšana/parakstīšana, homologācija Sanpaulu, SEFAZ atbildes un noraidījumi, XML/protokola glabāšana, DANFE ar QR kodu, atcelšana un štata atļautā ārkārtas procedūra.
5. Citās valstīs rādīt paziņojumu, ka fiskālā izsniegšana tiek izstrādāta, un turēt funkciju atspējotu; valstu integrācijas izvērtēt pēc MVP.
6. Izveidot responsīvu publisko katalogu un iekšēju krājumu pieprasījumu rindu.
7. Pievienot paneli, pārdošanas/kases/krājumu pārskatus, CSV importu/eksportu, uzaicinājumus un paroles atjaunošanu ar konfigurējamu SMTP.
8. Pirms palaišanas pārbaudīt vienlaicīgumu un izolāciju, pārskatīt tulkojumus un piekļūstamību, pierādīt dublēšanu/atjaunošanu un apstiprināt privātuma un Brazīlijas nodokļu procesus.

[ES oficiālās valodas](https://european-union.europa.eu/principles-countries-history/languages_en) · [Avota kods](https://github.com/PuraFome/Pure-ERP) · [Galvenā dokumentācija Brazīlijas portugāļu valodā]({{ '/' | relative_url }})


