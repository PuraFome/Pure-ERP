---
title: Pure ERP — documentația MVP
layout: default
lang: ro-RO
---

{% include docs-controls.html locale="ro-RO" language_label="Limbă" theme_label="Temă" system_label="Sistem" light_label="Luminos" dark_label="Întunecat" %}

# Pure ERP

Documentația descrie funcțiile deja disponibile, referințele din cod și lucrările rămase pentru MVP. Capturile prezintă aplicația cu date demonstrative.

## Stadiul actual

- **Platformă și acces:** Go, Connect, Protocol Buffers, Angular Material și CockroachDB cu TLS. Autentificare, alegerea magazinului după verificarea parolei, reverificarea apartenenței, TOTP obligatoriu pentru administratori și permisiuni verificate de API. Parolele noi au cel puțin 12 caractere. Invitațiile și recuperarea parolei nu sunt implementate; SMTP va putea fi configurat.
- **Categorii și produse:** creare și modificare de categorii; căutare, editare, activare și dezactivare a produselor. Prețul de vânzare este obligatoriu, inclusiv zero. Imagini JPG, PNG și WebP de maximum 5 MB. Modificările sunt auditate.
- **Stoc:** sold inițial, recepții, corecții prin inventar fizic, registru imuabil al mișcărilor, istoric și reconciliere. Reducerea necesită un administrator; stocul negativ este respins. Cheile de idempotentă protejează scrierile.
- **Case:** administratorul înregistrează terminalele fizice în Setări. Administratorii și vânzătorii văd terminalele active și pot deschide sau închide o sesiune; este permisă o singură sesiune deschisă per terminal. Numai administratorul înregistrează direct o alimentare sau o retragere. Vânzătorul poate solicita o alimentare sau o retragere, iar administratorul aprobă ori respinge cererea. O cerere în așteptare blochează închiderea casei.
- **Interfață:** rutele `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` și `/cash`. Aplicația oferă 25 de localizări: cele 24 de limbi oficiale ale UE și portugheza braziliană. Tema urmează implicit sistemul; se poate alege și salva tema luminoasă sau întunecată.

**Referințe la cod:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Ecrane

{% include docs-screenshot.html locale="ro-RO" screen="categories" alt="Categorii" light_label="Luminos" dark_label="Întunecat" %}

{% include docs-screenshot.html locale="ro-RO" screen="products" alt="Produse" light_label="Luminos" dark_label="Întunecat" %}

{% include docs-screenshot.html locale="ro-RO" screen="inventory" alt="Stoc" light_label="Luminos" dark_label="Întunecat" %}

{% include docs-screenshot.html locale="ro-RO" screen="cash-registers" alt="Terminale de casă" light_label="Luminos" dark_label="Întunecat" %}

{% include docs-screenshot.html locale="ro-RO" screen="cash-session" alt="Sesiune de casă deschisă" light_label="Luminos" dark_label="Întunecat" %}

{% include docs-screenshot.html locale="ro-RO" screen="sales" alt="Ecran de vânzări" light_label="Luminos" dark_label="Întunecat" %}

Returul poate fi parțial sau total. Numai produsele aprobate pentru revânzare revin în stoc; rambursarea este limitată la plățile primite și necesită aprobarea unui administrator.

Vânzările sunt înregistrate într-o sesiune de casă deschisă. Plățile pot fi împărțite; bonul nu este un document fiscal.

## Teste și limite

CI rulează teste Go, teste unitare Angular și Playwright. Testele de browser folosesc un API simulat; nu dovedesc tranzacțiile CockroachDB și nici aprobarea reală a autorității fiscale. Mai sunt necesare teste pentru vânzări concurente, verificări adversariale ale izolării tenantului și un exercițiu de restaurare a copiilor de siguranță. Lipsește și măsurarea automată a contrastului WCAG 2.2 AA.

Vânzările nu modifică încă soldul casei. Serviciul blochează închiderea când contorul documentelor fiscale nerezolvate este mai mare decât zero, dar viitorul flux de vânzări/documente nu actualizează încă acest contor. NFC-e în Brazilia și avertismentul pentru alte țări sunt planificate, nu implementate.

## Planul actual al MVP-ului

1. Conectarea vânzărilor și a stărilor fiscale la soldul și închiderea casei; cererile și aprobările funcționează deja.
2. Vânzări interne cu coș, recalcularea prețului pe server, plăți împărțite, idempotentă și scădere atomică a stocului.
3. Retururile sunt implementate în API și în `/sales`: se înregistrează motivul și cantitățile pentru revânzare sau casare; numai administratorul aprobă rambursări în limita plăților primite.
4. NFC-e model 65 pentru Brazilia: date fiscale validate de contabil, certificat și CSC protejate, generare și semnare XML, omologare în São Paulo, răspunsuri și respingeri SEFAZ, păstrarea XML/protocolului, DANFE cu QR, anulare și procedura de contingență permisă de stat.
5. În celelalte țări, afișarea unui mesaj că emiterea fiscală este în dezvoltare și dezactivarea funcției; evaluarea integrărilor naționale după MVP.
6. Catalog public adaptabil și coadă internă pentru solicitări de reaprovizionare.
7. Panou de bord, rapoarte de vânzări/casă/stoc, import/export CSV, invitații și recuperarea parolei prin SMTP configurabil.
8. Înainte de lansare, testarea concurenței și izolării, revizuirea traducerilor și accesibilității, demonstrarea copierii/restaurării de siguranță și validarea confidențialității și a procedurilor fiscale braziliene.

[Limbile oficiale ale UE](https://european-union.europa.eu/principles-countries-history/languages_en) · [Cod sursă](https://github.com/PuraFome/Pure-ERP) · [Documentația principală în portugheză braziliană]({{ '/' | relative_url }})


