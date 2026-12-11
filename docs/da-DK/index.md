---
title: Pure ERP — MVP-dokumentation
layout: default
lang: da-DK
---

{% include docs-controls.html locale="da-DK" language_label="Sprog" theme_label="Tema" system_label="System" light_label="Lys" dark_label="Mørk" %}

# Pure ERP

Denne side beskriver, hvad ERP-systemet kan nu, hvor koden findes, og hvad der mangler før MVP. Skærmbillederne viser sider med eksempeldata, og links fører til kildekoden.

## Det, der er implementeret

- **Grundlag og adgang:** Go, Connect, Protocol Buffers, Angular Material og CockroachDB med TLS. Login, valg af butik efter adgangskodekontrol, ny kontrol af medlemskab, obligatorisk TOTP for administratorer og rettigheder, der kontrolleres af API'et. Nye adgangskoder skal have mindst 12 tegn. Invitationer og nulstilling af adgangskoder mangler; SMTP gøres konfigurerbart.
- **Kategorier og produkter:** oprettelse og redigering af kategorier; søgning, redigering, aktivering og deaktivering af produkter. Salgspris er obligatorisk, også når den er nul. JPG-, PNG- og WebP-billeder kan være op til 5 MB. Ændringer registreres i revisionssporet.
- **Lager:** startsaldo, manuelle tilgange, regulering efter fysisk optælling, uforanderlig lagerbog, historik og afstemning. Reduktioner kræver en administrator; lageret kan ikke blive negativt. Idempotensnøgler beskytter skrivninger.
- **Kasseterminaler og sessioner:** Administratoren opretter fysiske kasser under Indstillinger. Administratorer og sælgere kan se aktive terminaler og åbne eller lukke en session. Hver terminal har højst én åben session. Kun en administrator må registrere indbetalinger og hævninger direkte. Sælgeren kan anmode om indbetaling eller udbetaling, som administratoren godkender eller afviser. En uafklaret anmodning blokerer lukning.
- **Grænseflade:** ruterne er `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` og `/cash`. Appen har 25 sprogvarianter: EU's 24 officielle sprog samt brasiliansk portugisisk. Temaet kan følge systemet eller vælges som lyst eller mørkt, og valget gemmes.

**Kodreferencer:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Skærmbilleder

{% include docs-screenshot.html locale="da-DK" screen="categories" alt="Kategorier" light_label="Lys" dark_label="Mørk" %}

{% include docs-screenshot.html locale="da-DK" screen="products" alt="Produkter" light_label="Lys" dark_label="Mørk" %}

{% include docs-screenshot.html locale="da-DK" screen="inventory" alt="Lager" light_label="Lys" dark_label="Mørk" %}

{% include docs-screenshot.html locale="da-DK" screen="cash-registers" alt="Fysiske kasseterminaler" light_label="Lys" dark_label="Mørk" %}

{% include docs-screenshot.html locale="da-DK" screen="cash-session" alt="Åben kassession" light_label="Lys" dark_label="Mørk" %}

{% include docs-screenshot.html locale="da-DK" screen="sales" alt="Salgsskærm" light_label="Lys" dark_label="Mørk" %}

Returnering kan være delvis eller fuld. Kun varer godkendt til videresalg lægges tilbage på lager; tilbagebetaling er begrænset til modtagne betalinger og kræver administratorens godkendelse.

Salg registreres i en åben kassesession. Betalinger kan opdeles; kvitteringen er ikke en skattebillet.

## Test og begrænsninger

CI kører Go-tests, Angular-unit-tests og Playwright. Browsertestene bruger et simuleret API; de validerer ikke transaktioner i CockroachDB eller faktisk udstedelse af et skattedokument. Test af samtidige salg, adversarial tenant-isolation og gendannelse af backup mangler stadig. Automatisk kontrastmåling efter WCAG 2.2 AA mangler også.

Salg påvirker endnu ikke kassens saldo. Servicen afviser lukning, når tælleren for uafklarede skattedokumenter er over nul, men den kommende salgs- og dokumentproces opdaterer endnu ikke tælleren. NFC-e i Brasilien og en besked til andre lande er planlagt, ikke implementeret.

## Aktuel MVP-plan

1. Knyt salg og skattedokumenters status til kassebeholdning og lukning; anmodninger og godkendelse fungerer allerede.
2. Implementér internt salg med kurv, serverberegnede priser, delte betalinger, idempotens og atomisk lagerreduktion.
3. Returnering er implementeret i API’et og på `/sales`: årsag og antal til videresalg eller kassation registreres; kun administratoren kan godkende en tilbagebetaling op til de modtagne betalinger.
4. Implementér NFC-e model 65 i Brasilien: skattedata valideret af revisor, beskyttet certifikat og CSC, XML-generering og signering, første test i São Paulo, SEFAZ-svar og afvisninger, opbevaring af XML/protokol, DANFE med QR-kode, annullering og tilladt beredskabsdrift.
5. Vis, at skattefunktionen er under udvikling, i andre lande, og hold den deaktiveret; vurder landenes integrationer efter MVP.
6. Udgiv et responsivt offentligt katalog og en intern liste over forespørgsler på varer, der ikke er på lager.
7. Tilføj dashboard, rapporter for salg/kasse/lager, CSV-import/-eksport, invitationer og nulstilling af adgangskode via konfigurerbar SMTP.
8. Før lancering: test samtidighed og isolation, gennemgå oversættelser og tilgængelighed, backup og gendannelse, privatliv og skatteprocedurer.

[EU's officielle liste over sprog](https://european-union.europa.eu/principles-countries-history/languages_en) · [Kildekode](https://github.com/PuraFome/Pure-ERP) · [Hoveddokumentation på brasiliansk portugisisk]({{ '/' | relative_url }})


