---
title: Pure ERP — dokumentacija MVP-a
layout: default
lang: hr-HR
---

{% include docs-controls.html locale="hr-HR" language_label="Jezik" theme_label="Tema" system_label="Sustav" light_label="Svijetla" dark_label="Tamna" %}

# Pure ERP

Ova dokumentacija opisuje što ERP trenutačno radi, gdje se nalazi odgovarajući kod i što još treba dovršiti za MVP. Snimke prikazuju sučelje s oglednim podacima, a poveznice vode na izvorni kod.

## Trenutačno stanje

- **Temelji i pristup:** Go, Connect, Protocol Buffers, Angular Material i CockroachDB s TLS-om. Prijava, odabir trgovine nakon provjere lozinke, ponovna provjera članstva, obvezni TOTP za administratore te provjera ovlasti u API-ju. Nove lozinke imaju najmanje 12 znakova. Pozivnice i oporavak lozinke još nisu napravljeni; SMTP će se moći konfigurirati.
- **Kategorije i proizvodi:** izrada i uređivanje kategorija; pretraživanje, uređivanje, aktiviranje i deaktiviranje proizvoda. Prodajna cijena je obvezna, a nula je dopuštena. Prijenos JPG, PNG i WebP slika ograničen je na 5 MB. Promjene se bilježe u revizijskom zapisu.
- **Zalihe:** početno stanje, ručni ulazi, korekcije prema fizičkom popisu, nepromjenjiva knjiga kretanja, povijest i usklađivanje. Smanjenje zalihe zahtijeva administratora; negativno stanje nije dopušteno. Upisi koriste ključeve idempotentnosti.
- **Blagajne i sesije:** administrator u Postavkama registrira fizičke blagajne. Administrator i prodavač vide aktivne terminale te mogu otvoriti ili zatvoriti sesiju. Svaki terminal može imati samo jednu otvorenu sesiju. Samo administrator može izravno evidentirati uplatu ili isplatu. Prodavač može zatražiti uplatu ili isplatu, a administrator zahtjev odobrava ili odbija. Neriješen zahtjev sprječava zatvaranje blagajne.
- **Sučelje:** rute su `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` i `/cash`. Aplikacija nudi 25 lokalizacija: 24 službena jezika EU-a i brazilski portugalski. Tema se može postaviti na sustav, svijetlu ili tamnu, a izbor se pamti.

**Poveznice na kôd:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Zasloni

{% include docs-screenshot.html locale="hr-HR" screen="categories" alt="Kategorije" light_label="Svijetla" dark_label="Tamna" %}

{% include docs-screenshot.html locale="hr-HR" screen="products" alt="Proizvodi" light_label="Svijetla" dark_label="Tamna" %}

{% include docs-screenshot.html locale="hr-HR" screen="inventory" alt="Zalihe" light_label="Svijetla" dark_label="Tamna" %}

{% include docs-screenshot.html locale="hr-HR" screen="cash-registers" alt="Fizički terminali blagajne" light_label="Svijetla" dark_label="Tamna" %}

{% include docs-screenshot.html locale="hr-HR" screen="cash-session" alt="Otvorena sesija blagajne" light_label="Svijetla" dark_label="Tamna" %}

{% include docs-screenshot.html locale="hr-HR" screen="sales" alt="Zaslon prodaje" light_label="Svijetla" dark_label="Tamna" %}

Povrat može biti djelomičan ili potpun. Samo odobreni artikli za daljnju prodaju vraćaju se na zalihu; povrat novca ograničen je na primljene uplate i zahtijeva odobrenje administratora.

Prodaja se bilježi u otvorenoj blagajničkoj sesiji. Plaćanja se mogu podijeliti; potvrda nije fiskalni račun.

## Testiranje i poznata ograničenja

CI pokreće Go testove, Angular unit testove i Playwright. Testovi u pregledniku koriste simulirani API; ne potvrđuju transakcije na CockroachDB-u ni stvarno izdavanje poreznog dokumenta. Još nedostaju testovi konkurentne prodaje, adversarijalne provjere izolacije među tenantima i vraćanja sigurnosne kopije. Automatska provjera kontrasta prema WCAG-u 2.2 AA također je na čekanju.

Prodaje još ne utječu na saldo blagajne. Servis blokira zatvaranje kada je brojač neriješenih fiskalnih dokumenata veći od nule, ali budući tok prodaje i dokumenata još ne ažurira taj brojač. NFC-e za Brazil i obavijest za druge zemlje planirani su, ali nisu implementirani.

## Trenutačni plan MVP-a

1. Povezati prodaje i fiskalna stanja sa saldom i zatvaranjem blagajne; zahtjevi i odobravanje već rade.
2. Uvesti interne prodaje: košaricu, preračun cijene na poslužitelju, podijeljena plaćanja, idempotentnost i atomsko smanjenje zalihe.
3. Povrati su implementirani u API-ju i na `/sales`: bilježe razlog i količine za daljnju prodaju ili otpis; samo administrator odobrava povrat novca do iznosa primljenih uplata.
4. Implementirati NFC-e model 65 za Brazil: porezne podatke koje je potvrdio računovođa, zaštićeni certifikat i CSC, izradu i potpis XML-a, prvo testiranje u São Paulu, odgovore i odbijanja SEFAZ-a, XML i protokol, DANFE s QR kodom, otkazivanje i dopušteni izvanmrežni postupak.
5. Za druge zemlje prikazati da je fiskalna funkcija u razvoju i držati je isključenom; njihove integracije procijeniti nakon MVP-a.
6. Objaviti prilagodljiv javni katalog i interni popis zahtjeva za nedostupne proizvode.
7. Dodati nadzornu ploču, izvješća o prodaji/blagajni/zalihama, CSV uvoz/izvoz, pozivnice i oporavak lozinke preko konfigurabilnog SMTP-a.
8. Prije objave provesti testove konkurentnosti i izolacije, pregled prijevoda i pristupačnosti, provjeru sigurnosnih kopija, privatnosti i poreznog postupka.

[Službeni popis jezika EU-a](https://european-union.europa.eu/principles-countries-history/languages_en) · [Izvorni kod](https://github.com/PuraFome/Pure-ERP) · [Glavna dokumentacija na brazilskom portugalskom]({{ '/' | relative_url }})


