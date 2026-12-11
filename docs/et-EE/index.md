---
title: Pure ERP — MVP dokumentatsioon
layout: default
lang: et-EE
---

{% include docs-controls.html locale="et-EE" language_label="Keel" theme_label="Teema" system_label="Süsteem" light_label="Hele" dark_label="Tume" %}

# Pure ERP

Siin on kirjas, mida ERP praegu teeb, kust vastav kood leitakse ja mis on MVP jaoks veel puudu. Ekraanipildid näitavad näidisandmetega vaateid ning lingid viivad lähtekoodi juurde.

## Praegune teostus

- **Platvorm ja ligipääs:** Go, Connect, Protocol Buffers, Angular Material ja TLS-iga CockroachDB. Sisselogimine, poe valimine pärast parooli kontrolli, liikmesuse korduskontroll, administraatorite kohustuslik TOTP ning API-põhine õiguste kontroll. Uus parool peab olema vähemalt 12 märki pikk. Kutseid ja parooli taastamist veel pole; SMTP on kavandatud seadistatavana.
- **Kategooriad ja tooted:** kategooriate lisamine ja muutmine; toodete otsimine, muutmine, aktiveerimine ja sulgemine. Müügihind on kohustuslik, ka null. JPG-, PNG- ja WebP-pilt võib olla kuni 5 MB. Muudatused lähevad auditilogisse.
- **Ladu:** algsaldo, käsitsi vastuvõtt, füüsilise loenduse järgi korrigeerimine, muutmatu liikumisregister, ajalugu ja kooskõlastus. Vähendamiseks on vaja administraatori õigust; negatiivne laoseis lükatakse tagasi. Kirjutusi kaitsevad idempotentsusvõtmed.
- **Kassaterminalid ja vahetused:** administraator lisab füüsilised kassad seadetes. Administraator ja müüja näevad aktiivseid terminale ning saavad vahetuse avada või sulgeda. Ühes terminalis saab korraga olla vaid üks avatud vahetus. Ainult administraator saab sissemakse või väljavõtte otse kirja panna. Müüja saab taotleda sissemakset või väljamakset ning administraator kinnitab või lükkab taotluse tagasi. Ootel taotlus takistab kassa sulgemist.
- **Liides:** kasutusel on marsruudid `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` ja `/cash`. Rakendus toetab 25 keelevarianti: EL-i 24 ametlikku keelt ja Brasiilia portugali keelt. Teema järgib vaikimisi süsteemi, kuid valida saab ka heleda või tumeda vaate; valik salvestatakse.

**Koodiviited:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Ekraanid

{% include docs-screenshot.html locale="et-EE" screen="categories" alt="Kategooriad" light_label="Hele" dark_label="Tume" %}

{% include docs-screenshot.html locale="et-EE" screen="products" alt="Tooted" light_label="Hele" dark_label="Tume" %}

{% include docs-screenshot.html locale="et-EE" screen="inventory" alt="Ladu" light_label="Hele" dark_label="Tume" %}

{% include docs-screenshot.html locale="et-EE" screen="cash-registers" alt="Füüsilised kassaterminalid" light_label="Hele" dark_label="Tume" %}

{% include docs-screenshot.html locale="et-EE" screen="cash-session" alt="Avatud kassavahetus" light_label="Hele" dark_label="Tume" %}

{% include docs-screenshot.html locale="et-EE" screen="sales" alt="Müügivaade" light_label="Hele" dark_label="Tume" %}

Tagastus võib olla osaline või täielik. Laos taastatakse ainult edasimüügiks kinnitatud kaubad; tagasimakse ei ületa saadud makseid ja vajab administraatori kinnitust.

Müük registreeritakse avatud kassaseansis. Makseid saab jagada; kviitung ei ole maksudokument.

## Testid ja piirangud

CI käivitab Go testid, Angulari ühiktestid ja Playwrighti. Brauseritestid kasutavad võltsitud API-t ega tõesta CockroachDB tehinguid või päris maksudokumendi kinnitamist. Puudu on samaaegse müügi testid, tenantide eraldatuse ründekatsed ja varukoopia taastamise proov. Ka WCAG 2.2 AA kontrasti automaatne mõõtmine on tegemata.

Müük ei mõjuta veel kassajääki. Teenus keeldub sulgemisest, kui lahendamata maksudokumentide loendur on üle nulli, kuid tulevane müügi- ja dokumendivoog seda loendurit praegu ei uuenda. Brasiilia NFC-e ning teiste riikide hoiatus on plaanis, mitte veel kasutusel.

## MVP praegune plaan

1. Siduda müük ja maksustaatused kassajäägi ning sulgemisega; taotlused ja kinnitused juba toimivad.
2. Valmis teha sisemüük koos ostukorvi, serveripoolse hinnastamise, osamaksete, idempotentsuse ja aatomse laoseisu vähendamisega.
3. Tagastused on rakendatud API-s ja lehel `/sales`: salvestatakse põhjus ning edasimüügiks või mahakandmiseks mõeldud kogused; saadud maksete piires tagasimakse kinnitab ainult administraator.
4. Rakendada Brasiilia NFC-e mudel 65: raamatupidaja kinnitatud maksuandmed, kaitstud sertifikaat ja CSC, XML-i loomine ja allkirjastamine, São Paulo testkeskkond, SEFAZ-i vastused ja keeldumised, XML-i/protokolli säilitamine, QR-koodiga DANFE, tühistamine ning osariigi lubatud katkestusprotseduur.
5. Näidata teistes riikides hoiatust, et maksudokumentide väljastamine on arendamisel, ja jätta funktsioon välja; nende integratsioone hinnata pärast MVP-d.
6. Luua mobiilisõbralik avalik kataloog ja sisemine laoseisu päringute järjekord.
7. Lisada juhtpaneel, müügi-, kassa- ja laoraportid, CSV import/eksport, kutsed ja parooli taastamine seadistatava SMTP kaudu.
8. Enne avaldamist testida samaaegsust ja eraldatust, vaadata üle tõlked ning ligipääsetavus, tõendada varundamine ja taastamine ning kinnitada privaatsus- ja maksuprotseduurid.

[EL-i ametlik keelte loend](https://european-union.europa.eu/principles-countries-history/languages_en) · [Lähtekood](https://github.com/PuraFome/Pure-ERP) · [Põhidokumentatsioon Brasiilia portugali keeles]({{ '/' | relative_url }})


