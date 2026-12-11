---
title: Pure ERP — MVP-dokumentation
layout: default
lang: sv-SE
---

{% include docs-controls.html locale="sv-SE" language_label="Språk" theme_label="Tema" system_label="System" light_label="Ljust" dark_label="Mörkt" %}

# Pure ERP

Dokumentationen beskriver funktionerna som redan finns, var den tillhörande koden finns och vad som återstår för MVP:n. Skärmbilderna visar appen med exempeldata.

## Nuvarande implementation

- **Grund och åtkomst:** Go, Connect, Protocol Buffers, Angular Material och CockroachDB med TLS. Inloggning, val av butik efter lösenordskontroll, ny kontroll av medlemskap, obligatorisk TOTP för administratörer och behörigheter som kontrolleras av API:t. Nya lösenord måste vara minst 12 tecken. Inbjudningar och lösenordsåterställning saknas ännu; SMTP ska kunna konfigureras.
- **Kategorier och produkter:** skapa och ändra kategorier; söka, redigera, aktivera och inaktivera produkter. Försäljningspris krävs, även noll. JPG-, PNG- och WebP-bilder får vara högst 5 MB. Ändringar loggas.
- **Lager:** ingående saldo, mottagningar, justeringar efter fysisk inventering, oföränderlig rörelselog, historik och avstämning. En minskning kräver administratör; negativt lagersaldo nekas. Idempotensnycklar skyddar skrivningar.
- **Kassor:** administratören registrerar fysiska terminaler under Inställningar. Administratörer och säljare kan se aktiva terminaler och öppna eller stänga ett pass; varje terminal kan ha högst ett öppet pass. Endast administratören får bokföra en direkt insättning eller ett uttag. Säljaren kan begära insättning eller uttag; administratören godkänner eller avslår begäran. En väntande begäran hindrar kassastängning.
- **Gränssnitt:** rutterna `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` och `/cash`. Appen stöder 25 språk: EU:s 24 officiella språk och brasiliansk portugisiska. Temat följer systemet som standard; ljust eller mörkt läge kan också väljas och sparas.

**Kodreferenser:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Skärmbilder

{% include docs-screenshot.html locale="sv-SE" screen="categories" alt="Kategorier" light_label="Ljust" dark_label="Mörkt" %}

{% include docs-screenshot.html locale="sv-SE" screen="products" alt="Produkter" light_label="Ljust" dark_label="Mörkt" %}

{% include docs-screenshot.html locale="sv-SE" screen="inventory" alt="Lager" light_label="Ljust" dark_label="Mörkt" %}

{% include docs-screenshot.html locale="sv-SE" screen="cash-registers" alt="Kassaterminaler" light_label="Ljust" dark_label="Mörkt" %}

{% include docs-screenshot.html locale="sv-SE" screen="cash-session" alt="Öppet kassapass" light_label="Ljust" dark_label="Mörkt" %}

{% include docs-screenshot.html locale="sv-SE" screen="sales" alt="Försäljningsvy" light_label="Ljust" dark_label="Mörkt" %}

Returer kan vara partiella eller fullständiga. Endast varor som godkänts för återförsäljning läggs tillbaka i lagret; återbetalning begränsas till mottagna betalningar och kräver administratörens godkännande.

Försäljningar registreras i ett öppet kassapass. Betalningar kan delas upp; kvittot är inte ett skattedokument.

## Tester och begränsningar

CI kör Go-tester, Angular-enhetstester och Playwright. Webbläsartesterna använder ett simulerat API och bevisar inte CockroachDB-transaktioner eller verkligt godkännande från skattemyndigheten. Tester för samtidiga försäljningar, adversariella kontroller av tenantisolering och återställning från säkerhetskopia återstår. Automatisk mätning av WCAG 2.2 AA-kontrast saknas också.

Försäljningar ändrar ännu inte kassans saldo. Tjänsten hindrar stängning när räknaren för olösta skattedokument är större än noll, men det framtida försäljnings- och dokumentflödet uppdaterar inte räknaren ännu. Brasiliansk NFC-e och en varning för andra länder är planerade, inte implementerade.

## Aktuell MVP-plan

1. Koppla försäljningar och skattehändelser till kassasaldo och stängning; begäranden och godkännanden fungerar redan.
2. Bygga intern försäljning med varukorg, serverberäknat pris, delade betalningar, idempotens och atomisk lagerminskning.
3. Returer är implementerade i API:t och på `/sales`: orsak och antal för återförsäljning eller kassering registreras; endast en administratör godkänner återbetalning upp till mottagna betalningar.
4. Implementera brasiliansk NFC-e modell 65: skatteuppgifter som godkänts av redovisningskonsult, skyddat certifikat och CSC, generering och signering av XML, homologering i São Paulo, SEFAZ-svar och avslag, lagring av XML/protokoll, DANFE med QR-kod, annullering och den reservrutin som delstaten tillåter.
5. I andra länder visa att skatteutskrift är under utveckling och hålla funktionen avstängd; utvärdera nationella integrationer efter MVP:n.
6. Skapa en responsiv offentlig katalog och en intern kö för påfyllningsförfrågningar.
7. Lägga till dashboard, rapporter för försäljning/kassa/lager, CSV-import och export, inbjudningar och lösenordsåterställning via konfigurerbar SMTP.
8. Före lansering testa samtidighet och isolering, granska översättningar och tillgänglighet, verifiera säkerhetskopiering/återställning och validera integritet och brasilianska skatteprocesser.

[EU:s officiella språk](https://european-union.europa.eu/principles-countries-history/languages_en) · [Källkod](https://github.com/PuraFome/Pure-ERP) · [Huvuddokumentation på brasiliansk portugisiska]({{ '/' | relative_url }})


