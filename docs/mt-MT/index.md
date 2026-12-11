---
title: Pure ERP — dokumentazzjoni tal-MVP
layout: default
lang: mt-MT
---

{% include docs-controls.html locale="mt-MT" language_label="Lingwa" theme_label="Tema" system_label="Sistema" light_label="Ċar" dark_label="Skur" %}

# Pure ERP

Din id-dokumentazzjoni tispjega x’diġà jaħdem, fejn jinsab il-kodiċi relatat u x’fadal għall-MVP. L-istampi juru l-applikazzjoni b’dejta ta’ eżempju.

## Implimentazzjoni attwali

- **Bażi u aċċess:** Go, Connect, Protocol Buffers, Angular Material u CockroachDB b’TLS. Dħul, għażla tal-ħanut wara verifika tal-password, verifika mill-ġdid tas-sħubija, TOTP obbligatorju għall-amministraturi u permessi kkontrollati mill-API. Passwords ġodda jeħtieġu mill-inqas 12-il karattru. L-istediniet u l-irkupru tal-password għadhom neqsin; SMTP se jkun konfigurabbli.
- **Kategoriji u prodotti:** ħolqien u tibdil tal-kategoriji; tiftix, editjar, attivazzjoni u diżattivazzjoni tal-prodotti. Il-prezz tal-bejgħ huwa obbligatorju, anki jekk żero. Stampi JPG, PNG u WebP sa 5 MB. Il-bidliet jiġu rreġistrati.
- **Stokk:** bilanċ tal-ftuħ, riċevimenti, korrezzjonijiet minn għadd fiżiku, reġistru tal-movimenti li ma jinbidilx, storja u rikonċiljazzjoni. Tnaqqis jeħtieġ amministratur; bilanċ negattiv jiġi miċħud. Iċ-ċwievet tal-idempotenza jipproteġu l-kitbiet.
- **Kaxxijiet:** l-amministratur jirreġistra t-terminals fiżiċi fis-Settings. L-amministraturi u l-bejjiegħa jaraw it-terminals attivi u jistgħu jiftħu jew jagħlqu sessjoni; terminal jista’ jkollu sessjoni waħda miftuħa. Amministratur biss jista’ jirreġistra direttament dħul jew ħruġ ta’ flus. Il-bejjiegħ jista’ jitlob dħul jew ħruġ ta’ flus; l-amministratur japprova jew jiċħad it-talba. Talba pendenti twaqqaf l-għeluq tal-kaxxa.
- **Interface:** rotot `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` u `/cash`. L-app tappoġġa 25 lokalità: l-24 lingwa uffiċjali tal-UE u l-Portugiż Brażiljan. It-tema ssegwi s-sistema b’mod awtomatiku; tista’ tintgħażel u tinżamm tema ċara jew skura.

**Referenzi għall-kodiċi:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Skrins

{% include docs-screenshot.html locale="mt-MT" screen="categories" alt="Kategoriji" light_label="Ċar" dark_label="Skur" %}

{% include docs-screenshot.html locale="mt-MT" screen="products" alt="Prodotti" light_label="Ċar" dark_label="Skur" %}

{% include docs-screenshot.html locale="mt-MT" screen="inventory" alt="Stokk" light_label="Ċar" dark_label="Skur" %}

{% include docs-screenshot.html locale="mt-MT" screen="cash-registers" alt="Terminals tar-reġistru tal-flus" light_label="Ċar" dark_label="Skur" %}

{% include docs-screenshot.html locale="mt-MT" screen="cash-session" alt="Sessjoni miftuħa tar-reġistru tal-flus" light_label="Ċar" dark_label="Skur" %}

{% include docs-screenshot.html locale="mt-MT" screen="sales" alt="Skrin tal-bejgħ" light_label="Ċar" dark_label="Skur" %}

Ir-ritorn jista’ jkun parzjali jew sħiħ. L-istokk jiżdied biss b’oġġetti approvati għall-bejgħ mill-ġdid; ir-rifużjoni ma taqbiżx il-ħlasijiet riċevuti u teħtieġ l-approvazzjoni tal-amministratur.

Il-bejgħ jiġi rreġistrat f’sessjoni miftuħa tal-cash register. Il-ħlasijiet jistgħu jinqasmu; l-irċevuta mhijiex dokument fiskali.

## Testijiet u limiti

CI tħaddem testijiet Go, testijiet unitarji Angular u Playwright. It-testijiet tal-browser jużaw API simulata; ma jipprovawx tranżazzjonijiet CockroachDB jew approvazzjoni reali mill-awtorità tat-taxxa. Għad hemm bżonn testijiet ta’ bejgħ konkorrenti, verifiki avversarji tal-iżolament tat-tenant u prova ta’ restawr tal-backup. Għadha nieqsa wkoll il-kejl awtomatiku tal-kuntrast WCAG 2.2 AA.

Il-bejgħ għadu ma jbiddilx il-bilanċ tar-reġistru tal-flus. Is-servizz jimblokka l-għeluq meta l-għadd ta’ dokumenti fiskali mhux solvuti jkun ogħla minn żero, iżda l-fluss futur tal-bejgħ u tad-dokumenti għadu ma jaġġornax dan l-għadd. L-NFC-e Brażiljan u twissija għal pajjiżi oħra huma ppjanati, mhux implimentati.

## Pjan attwali tal-MVP

1. Rabat il-bejgħ u l-istatus fiskali mal-bilanċ u l-għeluq tal-kaxxa; it-talbiet u l-approvazzjonijiet diġà jaħdmu.
2. Ibni bejgħ intern b’basket, kalkolu tal-prezz fuq is-server, pagamenti maqsuma, idempotenza u tnaqqis atomiku tal-istokk.
3. Ir-ritorni huma implimentati fl-API u fuq `/sales`: jiġu rreġistrati r-raġuni u l-kwantitajiet għall-bejgħ mill-ġdid jew għar-rimi; amministratur biss japprova rifużjoni sal-ammont riċevut.
4. Implimenta NFC-e mudell 65 fil-Brażil: dejta fiskali vvalidata mill-accountant, ċertifikat u CSC protetti, ġenerazzjoni u firma XML, prova ta’ homologação f’São Paulo, tweġibiet u rifjuti SEFAZ, ħażna tal-XML/protokoll, DANFE b’QR, kanċellazzjoni u proċedura ta’ kontinġenza permessa mill-istat.
5. F’pajjiżi oħra, uri li l-ħruġ fiskali qed jiġi żviluppat u żomm il-funzjoni mitfija; evalwa l-integrazzjonijiet nazzjonali wara l-MVP.
6. Oħloq katalgu pubbliku adattiv u kju intern għal talbiet ta’ riforniment.
7. Żid dashboard, rapporti tal-bejgħ/reġistru tal-flus/stokk, importazzjoni/esportazzjoni CSV, stediniet u rkupru tal-password permezz ta’ SMTP konfigurabbli.
8. Qabel it-tnedija, ittestja l-konkorrenza u l-iżolament, irrevedi t-traduzzjonijiet u l-aċċessibbiltà, ipprova l-backup u r-restawr u vvalida l-privatezza u l-proċeduri fiskali Brażiljani.

[Lingwi uffiċjali tal-UE](https://european-union.europa.eu/principles-countries-history/languages_en) · [Kodiċi sors](https://github.com/PuraFome/Pure-ERP) · [Dokumentazzjoni ewlenija bil-Portugiż Brażiljan]({{ '/' | relative_url }})



