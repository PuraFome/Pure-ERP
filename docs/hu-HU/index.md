---
title: Pure ERP — MVP-dokumentáció
layout: default
lang: hu-HU
---

{% include docs-controls.html locale="hu-HU" language_label="Nyelv" theme_label="Téma" system_label="Rendszer" light_label="Világos" dark_label="Sötét" %}

# Pure ERP

Ez a dokumentáció bemutatja a már működő funkciókat, a kapcsolódó kódot és az MVP hátralévő feladatait. A képernyőképek a felületet tesztadatokkal mutatják.

## Jelenlegi állapot

- **Alapok és hozzáférés:** Go, Connect, Protocol Buffers, Angular Material és TLS-t használó CockroachDB. Bejelentkezés, üzletválasztás a jelszó ellenőrzése után, tagság újbóli ellenőrzése, kötelező TOTP az adminisztrátoroknak és API-oldali jogosultság-ellenőrzés. Az új jelszó legalább 12 karakteres. A meghívás és jelszó-visszaállítás még hiányzik; az SMTP konfigurálható lesz.
- **Kategóriák és termékek:** kategóriák létrehozása és módosítása; termékek keresése, szerkesztése, aktiválása és inaktiválása. Az eladási ár kötelező, a nulla is elfogadott. JPG, PNG és WebP képek legfeljebb 5 MB méretben tölthetők fel. A változások naplózódnak.
- **Készlet:** nyitókészlet, bevételezés, leltár alapú korrekció, megváltoztathatatlan mozgásnapló, előzmények és egyeztetés. Csökkentéshez adminisztrátor kell; negatív készlet nem engedélyezett. Az írásokat idempotenciakulcs védi.
- **Pénztárak:** az adminisztrátor a Beállításoknál rögzíti a fizikai terminálokat. Adminok és eladók megtekinthetik az aktív terminálokat és nyithatnak/zárhatnak műszakot. Terminálonként egyszerre egy nyitott műszak lehet. Közvetlen befizetést vagy kivétet csak admin rögzíthet. Az eladó befizetést vagy kivétet kérhet, az admin pedig jóváhagyja vagy elutasítja a kérelmet. Függő kérelem mellett a pénztár nem zárható.
- **Felület:** útvonalak: `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers`, `/cash`. Az alkalmazás 25 nyelvváltozatot támogat: az EU 24 hivatalos nyelvét és a brazil portugált. Alapértelmezésben a rendszer témáját követi, de világos vagy sötét mód is választható és menthető.

**Kódhivatkozások:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Képernyők

{% include docs-screenshot.html locale="hu-HU" screen="categories" alt="Kategóriák" light_label="Világos" dark_label="Sötét" %}

{% include docs-screenshot.html locale="hu-HU" screen="products" alt="Termékek" light_label="Világos" dark_label="Sötét" %}

{% include docs-screenshot.html locale="hu-HU" screen="inventory" alt="Készlet" light_label="Világos" dark_label="Sötét" %}

{% include docs-screenshot.html locale="hu-HU" screen="cash-registers" alt="Pénztárterminálok" light_label="Világos" dark_label="Sötét" %}

{% include docs-screenshot.html locale="hu-HU" screen="cash-session" alt="Nyitott pénztári műszak" light_label="Világos" dark_label="Sötét" %}

{% include docs-screenshot.html locale="hu-HU" screen="sales" alt="Értékesítési képernyő" light_label="Világos" dark_label="Sötét" %}

A visszáru lehet részleges vagy teljes. Csak a továbbértékesítésre jóváhagyott tételek kerülnek vissza a készletbe; a visszatérítés nem haladhatja meg a beérkezett fizetéseket, és adminisztrátori jóváhagyást igényel.

Az értékesítést nyitott pénztári munkamenetben rögzíti a rendszer. A fizetés felosztható; a nyugta nem adóügyi bizonylat.

## Tesztek és korlátok

A CI Go-teszteket, Angular egységteszteket és Playwrightot futtat. A böngészős tesztek szimulált API-t használnak; nem bizonyítják a CockroachDB-tranzakciókat vagy a valódi adóhatósági engedélyezést. A párhuzamos értékesítés, a tenantok elkülönítésének támadó tesztjei és a biztonsági mentés visszaállítása még hátravan. A WCAG 2.2 AA kontraszt automatikus mérése is hiányzik.

Az eladások még nem módosítják a pénztár egyenlegét. A szolgáltatás megakadályozza a zárást, ha a megoldatlan adóügyi bizonylatok számlálója nagyobb nullánál, de a jövőbeli értékesítési/bizonylati folyamat még nem frissíti. A brazil NFC-e és a más országoknak szóló figyelmeztetés tervben van, de nincs megvalósítva.

## Aktuális MVP-terv

1. Az eladásokat és adózási állapotokat a pénztáregyenleghez és záráshoz kapcsolni; a kérelmek és jóváhagyások már működnek.
2. Belső értékesítés kosárral, szerveroldali árképzéssel, megosztott fizetésekkel, idempotenciával és atomi készletcsökkentéssel.
3. A visszáru API-ja és `/sales` felülete elkészült: rögzíti az okot, valamint a továbbértékesítendő vagy selejtezendő mennyiséget; a beérkezett fizetésekig csak adminisztrátor hagyhat jóvá visszatérítést.
4. Brazil NFC-e 65-ös modell: könyvelő által ellenőrzött adóadatok, védett tanúsítvány és CSC, XML létrehozása/aláírása, São Pauló-i homologáció, SEFAZ-válaszok és elutasítások, XML/protokoll megőrzése, QR-kódos DANFE, sztornó és az állam által engedélyezett tartalékfolyamat.
5. Más országokban jelezni, hogy az adóügyi kiállítás fejlesztés alatt van, és kikapcsolva tartani; a nemzeti integrációkat az MVP után értékelni.
6. Reszponzív nyilvános katalógus és belső készletigénylési sor létrehozása.
7. Vezérlőpult, értékesítési/pénztári/készletjelentések, CSV-import/export, meghívók és jelszó-visszaállítás konfigurálható SMTP-vel.
8. Indulás előtt párhuzamossági és elkülönítési tesztek, fordítások és akadálymentesség ellenőrzése, mentés-visszaállítás bizonyítása, adatvédelmi és brazil adózási folyamatok validálása.

[Az EU hivatalos nyelvei](https://european-union.europa.eu/principles-countries-history/languages_en) · [Forráskód](https://github.com/PuraFome/Pure-ERP) · [Fődokumentáció brazil portugálul]({{ '/' | relative_url }})


