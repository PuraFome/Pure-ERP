---
title: Pure ERP — MVP-documentatie
layout: default
lang: nl-NL
---

{% include docs-controls.html locale="nl-NL" language_label="Taal" theme_label="Thema" system_label="Systeem" light_label="Licht" dark_label="Donker" %}

# Pure ERP

Deze documentatie laat zien wat het ERP nu al kan, waar de bijbehorende code staat en wat nog nodig is voor het MVP. De afbeeldingen tonen schermen met voorbeeldgegevens; de links verwijzen naar de broncode.

## Huidige stand

- **Technische basis en toegang:** Go, Connect, Protocol Buffers, Angular Material en CockroachDB met TLS. Inloggen, een winkel kiezen nadat het wachtwoord is gecontroleerd, lidmaatschap opnieuw valideren, verplichte TOTP voor beheerders en rechten die ook door de API worden gecontroleerd. Nieuwe wachtwoorden zijn minimaal 12 tekens lang. Uitnodigingen en wachtwoordherstel ontbreken nog; SMTP wordt instelbaar.
- **Categorieën en producten:** categorieën aanmaken en bewerken; producten zoeken, aanpassen, activeren en deactiveren. Een verkoopprijs is verplicht, ook als die nul is. JPG-, PNG- en WebP-afbeeldingen mogen maximaal 5 MB zijn. Wijzigingen komen in het auditlog.
- **Voorraad:** beginvoorraad, handmatige ontvangst, correcties op basis van een fysieke telling, een onveranderbaar mutatielog, geschiedenis en reconciliatie. Een verlaging vereist een beheerder; negatieve voorraad is niet toegestaan. Idempotentiesleutels beschermen schrijfacties.
- **Kassa's en sessies:** de beheerder registreert fysieke kassa's bij Instellingen. Beheerders en verkopers kunnen actieve terminals bekijken en een sessie openen of sluiten. Per terminal kan maar één sessie tegelijk openstaan. Alleen een beheerder kan een storting of opname rechtstreeks boeken. De verkoper kan een storting of opname aanvragen; de beheerder keurt het verzoek goed of wijst het af. Een openstaand verzoek blokkeert het sluiten van de kassa.
- **Interface:** de routes zijn `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` en `/cash`. De app biedt 25 talen: de 24 officiële EU-talen en Braziliaans-Portugees. Het thema volgt het systeem of is licht/donker in te stellen; de keuze wordt bewaard.

**Codereferenties:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Schermen

{% include docs-screenshot.html locale="nl-NL" screen="categories" alt="Categorieën" light_label="Licht" dark_label="Donker" %}

{% include docs-screenshot.html locale="nl-NL" screen="products" alt="Producten" light_label="Licht" dark_label="Donker" %}

{% include docs-screenshot.html locale="nl-NL" screen="inventory" alt="Voorraad" light_label="Licht" dark_label="Donker" %}

{% include docs-screenshot.html locale="nl-NL" screen="cash-registers" alt="Fysieke kassaterminals" light_label="Licht" dark_label="Donker" %}

{% include docs-screenshot.html locale="nl-NL" screen="cash-session" alt="Geopende kassasessie" light_label="Licht" dark_label="Donker" %}

{% include docs-screenshot.html locale="nl-NL" screen="sales" alt="Verkoopscherm" light_label="Licht" dark_label="Donker" %}

Retouren kunnen gedeeltelijk of volledig zijn. Alleen goedgekeurde artikelen voor wederverkoop gaan terug naar de voorraad; terugbetaling is beperkt tot ontvangen betalingen en vereist goedkeuring van een beheerder.

Verkopen worden geregistreerd in een open kassasessie. Betalingen kunnen worden gesplitst; de bon is geen fiscaal document.

## Tests en beperkingen

CI voert Go-tests, Angular-unittests en Playwright uit. De browsertests gebruiken een nagebootste API; ze bewijzen geen transacties op CockroachDB en geen echte fiscale goedkeuring. Tests voor gelijktijdige verkoop, aanvallen op tenantisolatie en herstel van een back-up ontbreken nog. Ook een automatische WCAG 2.2 AA-contrastmeting moet nog worden toegevoegd.

Verkopen werken nog niet door in het kassaldo. De service weigert een sessie te sluiten als de teller voor onopgeloste fiscale documenten hoger dan nul is, maar het toekomstige verkoop- en documentproces werkt die teller nog niet bij. NFC-e voor Brazilië en een waarschuwing voor andere landen staan op de planning en zijn nog niet gebouwd.

## Huidig MVP-plan

1. Verkopen en fiscale statussen aan het kassasaldo en de afsluiting koppelen; verzoeken en goedkeuring werken al.
2. Interne verkoop toevoegen met winkelmand, prijsberekening op de server, gesplitste betalingen, idempotentie en een atomaire voorraadboeking.
3. Retouren zijn geïmplementeerd in de API en op `/sales`: de reden en aantallen voor wederverkoop of afschrijving worden vastgelegd; alleen een beheerder keurt terugbetaling tot het ontvangen bedrag goed.
4. NFC-e model 65 voor Brazilië volledig realiseren: door de accountant gecontroleerde fiscale gegevens, beveiligd certificaat en CSC, XML opbouwen en ondertekenen, eerst testen in São Paulo, SEFAZ-antwoorden en afwijzingen verwerken, XML/protocol bewaren, DANFE met QR-code, annulering en toegestane noodprocedure.
5. In andere landen melden dat fiscale uitgifte in ontwikkeling is en de functie uitgeschakeld houden; de integraties daar na het MVP beoordelen.
6. Een responsieve openbare catalogus en een interne lijst voor voorraadverzoeken bouwen.
7. Een dashboard, verkoop-, kassa- en voorraadrapporten, CSV-import/-export, uitnodigingen en wachtwoordherstel via configureerbare SMTP toevoegen.
8. Voor de lancering: concurrency en isolatie testen, vertalingen en toegankelijkheid nalopen, back-up en herstel aantonen en privacy- en fiscale procedures valideren.

[Officiële EU-talen](https://european-union.europa.eu/principles-countries-history/languages_en) · [Broncode](https://github.com/PuraFome/Pure-ERP) · [Hoofddocumentatie in Braziliaans-Portugees]({{ '/' | relative_url }})


