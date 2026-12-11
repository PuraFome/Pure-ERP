---
title: Pure ERP — dokumentacija MVP
layout: default
lang: sl-SI
---

{% include docs-controls.html locale="sl-SI" language_label="Jezik" theme_label="Tema" system_label="Sistem" light_label="Svetla" dark_label="Temna" %}

# Pure ERP

Dokumentacija opisuje že delujoče funkcije, povezave do kode in preostalo delo za MVP. Posnetki zaslona prikazujejo aplikacijo s testnimi podatki.

## Trenutno stanje

- **Osnova in dostop:** Go, Connect, Protocol Buffers, Angular Material in CockroachDB s TLS. Prijava, izbira trgovine po preverjanju gesla, ponovna preverba članstva, obvezni TOTP za skrbnike in dovoljenja, ki jih preverja API. Nova gesla morajo imeti vsaj 12 znakov. Povabila in obnova gesla še niso izvedeni; SMTP bo mogoče nastaviti.
- **Kategorije in izdelki:** ustvarjanje in urejanje kategorij; iskanje, urejanje, aktiviranje in deaktiviranje izdelkov. Prodajna cena je obvezna, tudi nič. Slike JPG, PNG in WebP do 5 MB. Spremembe se beležijo v revizijski sledi.
- **Zaloga:** začetno stanje, prejete količine, popravki po fizičnem popisu, nespremenljiva knjiga premikov, zgodovina in usklajevanje. Zmanjšanje zahteva skrbnika; negativna zaloga je zavrnjena. Zapise varujejo idempotentni ključi.
- **Blagajne:** skrbnik v Nastavitvah registrira fizične terminale. Skrbniki in prodajalci vidijo aktivne terminale ter lahko odprejo ali zaprejo sejo; na terminal je dovoljena ena odprta seja. Neposreden polog ali dvig lahko zabeleži le skrbnik. Prodajalec lahko zahteva polog ali dvig, skrbnik pa zahtevo odobri ali zavrne. Nerešena zahteva prepreči zaprtje blagajne.
- **Vmesnik:** poti `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` in `/cash`. Aplikacija podpira 25 jezikovnih različic: 24 uradnih jezikov EU in brazilsko portugalščino. Tema privzeto sledi sistemu; mogoče je izbrati in shraniti tudi svetlo ali temno temo.

**Sklici na kodo:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Zasloni

{% include docs-screenshot.html locale="sl-SI" screen="categories" alt="Kategorije" light_label="Svetla" dark_label="Temna" %}

{% include docs-screenshot.html locale="sl-SI" screen="products" alt="Izdelki" light_label="Svetla" dark_label="Temna" %}

{% include docs-screenshot.html locale="sl-SI" screen="inventory" alt="Zaloga" light_label="Svetla" dark_label="Temna" %}

{% include docs-screenshot.html locale="sl-SI" screen="cash-registers" alt="Blagajniški terminali" light_label="Svetla" dark_label="Temna" %}

{% include docs-screenshot.html locale="sl-SI" screen="cash-session" alt="Odprta blagajniška seja" light_label="Svetla" dark_label="Temna" %}

{% include docs-screenshot.html locale="sl-SI" screen="sales" alt="Zaslon prodaje" light_label="Svetla" dark_label="Temna" %}

Vračilo je lahko delno ali celotno. Na zalogo se vrnejo samo izdelki, odobreni za nadaljnjo prodajo; vračilo denarja je omejeno na prejeta plačila in zahteva odobritev skrbnika.

Prodaja se zabeleži v odprti blagajniški seji. Plačila je mogoče razdeliti; potrdilo ni davčni dokument.

## Testi in omejitve

CI izvaja teste Go, enotske teste Angular in Playwright. Preizkusi v brskalniku uporabljajo ponarejeni API; ne potrjujejo transakcij CockroachDB ali dejanske odobritve davčnega organa. Manjkajo preizkusi sočasne prodaje, napadalni pregledi izolacije tenantov in vaja obnovitve varnostne kopije. Prav tako še ni samodejnega merjenja kontrasta WCAG 2.2 AA.

Prodaja še ne vpliva na stanje blagajne. Storitev prepreči zaprtje, če je števec nerešenih davčnih dokumentov večji od nič, vendar ga prihodnji prodajni tok in tok dokumentov še ne posodabljata. Brazilski NFC-e in obvestilo za druge države sta načrtovana, ne pa izvedena.

## Trenutni načrt MVP

1. Povezati prodajo in davčna stanja s stanjem ter zaprtjem blagajne; zahteve in odobritve že delujejo.
2. Izvesti interno prodajo z nakupovalno košarico, izračunom cene na strežniku, razdeljenimi plačili, idempotentnostjo in atomarnim zmanjšanjem zaloge.
3. Vračila so uvedena v API-ju in na strani `/sales`: zabeležijo razlog ter količine za nadaljnjo prodajo ali odpis; vračilo do višine prejetih plačil odobri samo skrbnik.
4. Izvesti brazilski NFC-e model 65: davčni podatki, ki jih potrdi računovodja, zaščiten certifikat in CSC, izdelava in podpis XML, homologacija v São Paulu, odzivi in zavrnitve SEFAZ, hramba XML/protokola, DANFE s kodo QR, preklic in državno dovoljen postopek ob izpadu.
5. V drugih državah prikazati, da je davčno izdajanje v razvoju, in funkcijo onemogočiti; nacionalne integracije oceniti po MVP.
6. Ustvariti odziven javni katalog in interno čakalno vrsto za zahteve po dopolnitvi zaloge.
7. Dodati nadzorno ploščo, poročila o prodaji/blagajni/zalogi, uvoz/izvoz CSV, povabila in obnovo gesla prek nastavljivega SMTP.
8. Pred izdajo preveriti sočasnost in izolacijo, pregledati prevode in dostopnost, dokazati varnostno kopiranje/obnovo ter potrditi zasebnost in brazilske davčne postopke.

[Uradni jeziki EU](https://european-union.europa.eu/principles-countries-history/languages_en) · [Izvorna koda](https://github.com/PuraFome/Pure-ERP) · [Glavna dokumentacija v brazilski portugalščini]({{ '/' | relative_url }})


