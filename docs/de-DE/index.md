---
title: Pure ERP — MVP-Dokumentation
layout: default
lang: de-DE
---

{% include docs-controls.html locale="de-DE" language_label="Sprache" theme_label="Darstellung" system_label="System" light_label="Hell" dark_label="Dunkel" %}

# Pure ERP

Diese Dokumentation beschreibt den aktuellen Funktionsumfang, die zugehörigen Code-Stellen und die noch offenen MVP-Arbeiten. Die Screenshots zeigen die Anwendung mit Beispieldaten.

## Aktueller Stand

- **Grundlage und Zugriff:** Go-Dienste mit Connect und Protocol Buffers, Angular Material und CockroachDB mit TLS. Anmeldung, Shop-Auswahl nach Passwortprüfung, erneute Prüfung der Mitgliedschaft, verpflichtendes TOTP für Administratoren und serverseitige Rechteprüfung. Neue Passwörter benötigen mindestens 12 Zeichen. Einladungen und Passwortwiederherstellung fehlen noch; SMTP wird konfigurierbar.
- **Kategorien und Produkte:** Kategorien erstellen und bearbeiten; Produkte suchen, bearbeiten, aktivieren und deaktivieren. Ein Verkaufspreis ist Pflicht, auch bei null. JPG-, PNG- und WebP-Bilder dürfen bis zu 5 MB groß sein. Änderungen werden protokolliert.
- **Lager:** Anfangsbestand, Zugänge, Zählkorrekturen, unveränderliches Bewegungsjournal, Verlauf und Abstimmung. Bestandsminderungen benötigen einen Administrator; negativer Bestand wird abgelehnt. Idempotenzschlüssel schützen Schreibvorgänge.
- **Kassen:** Administratoren verwalten physische Terminals in den Einstellungen. Admins und Verkäufer sehen aktive Terminals und können Sitzungen öffnen und schließen. Je Terminal ist nur eine offene Sitzung zulässig. Direkte Einlagen und Entnahmen darf nur ein Admin buchen. Verkäufer können Einlagen oder Entnahmen beantragen; ein Admin genehmigt oder lehnt den Antrag ab. Offene Anträge verhindern den Kassenabschluss.
- **Oberfläche:** Routen `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` und `/cash`. Die Anwendung bietet 25 Sprachvarianten: die 24 Amtssprachen der EU und brasilianisches Portugiesisch. Das Design folgt standardmäßig dem System; Hell und Dunkel können gewählt und gespeichert werden.

**Code-Referenzen:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Screenshots

{% include docs-screenshot.html locale="de-DE" screen="categories" alt="Kategorien" light_label="Hell" dark_label="Dunkel" %}

{% include docs-screenshot.html locale="de-DE" screen="products" alt="Produkte" light_label="Hell" dark_label="Dunkel" %}

{% include docs-screenshot.html locale="de-DE" screen="inventory" alt="Lager" light_label="Hell" dark_label="Dunkel" %}

{% include docs-screenshot.html locale="de-DE" screen="cash-registers" alt="Kassenterminals" light_label="Hell" dark_label="Dunkel" %}

{% include docs-screenshot.html locale="de-DE" screen="cash-session" alt="Offene Kassensitzung" light_label="Hell" dark_label="Dunkel" %}

{% include docs-screenshot.html locale="de-DE" screen="sales" alt="Verkaufsansicht" light_label="Hell" dark_label="Dunkel" %}

Rückgaben können teilweise oder vollständig sein. Nur zum Wiederverkauf freigegebene Artikel werden wieder eingebucht; Erstattungen sind auf eingegangene Zahlungen begrenzt und benötigen eine Administratorfreigabe.

Verkäufe werden in einer geöffneten Kassensitzung erfasst. Zahlungen lassen sich aufteilen; der Beleg ist kein Steuerdokument.

## Tests und Grenzen

CI führt Go-Tests, Angular-Unit-Tests und Playwright aus. Die Browser-Tests verwenden eine simulierte API; sie belegen weder CockroachDB-Transaktionen noch eine echte Steuerfreigabe. Tests für gleichzeitige Verkäufe, Angriffe auf die Mandantentrennung und die Wiederherstellung eines Backups fehlen noch. Auch eine automatische WCAG-2.2-AA-Kontrastmessung steht aus.

Verkäufe verändern den Kassenstand noch nicht. Das Schließen wird verhindert, wenn der Zähler offener Steuerbelege größer als null ist; der künftige Verkaufs- und Belegfluss aktualisiert ihn aber noch nicht. Die brasilianische NFC-e und ein Hinweis für andere Länder sind geplant, aber noch nicht implementiert.

## Aktueller MVP-Plan

1. Verkäufe und Steuerstatus mit Kassenbestand und Abschluss verbinden; Anträge und Genehmigungen sind bereits umgesetzt.
2. Interne Verkäufe mit Warenkorb, serverseitiger Preisberechnung, geteilten Zahlungen, Idempotenz und atomarer Bestandsbuchung umsetzen.
3. Rückgaben sind in der API und unter `/sales` umgesetzt: Grund und Mengen zur Wiederveräußerung oder Entsorgung werden erfasst; Erstattungen bis zur Höhe der erhaltenen Zahlungen genehmigt nur ein Administrator.
4. NFC-e Modell 65 in Brasilien umsetzen: steuerlich vom Buchhalter geprüfte Artikeldaten, geschütztes Zertifikat und CSC, XML-Erstellung und Signatur, Homologation in São Paulo, SEFAZ-Antworten und Ablehnungen, Speicherung von XML/Protokoll, DANFE mit QR-Code, Storno und zulässiger Notbetrieb des Bundesstaats.
5. In anderen Ländern auf die Entwicklung hinweisen und die Ausstellung deaktivieren; nationale Integrationen nach dem MVP prüfen.
6. Einen responsiven öffentlichen Katalog und eine interne Warteschlange für Bestandsanfragen erstellen.
7. Dashboard, Verkaufs-/Kassen-/Lagerberichte, CSV-Import und -Export sowie Einladungen und Passwortwiederherstellung über konfigurierbares SMTP ergänzen.
8. Vor dem Start Parallelität und Mandantentrennung testen, Übersetzungen und Barrierefreiheit prüfen, Backup/Wiederherstellung nachweisen und Datenschutz- sowie brasilianische Steuerabläufe validieren.

[Offizielle EU-Sprachen](https://european-union.europa.eu/principles-countries-history/languages_en) · [Quellcode](https://github.com/PuraFome/Pure-ERP) · [Hauptdokumentation auf brasilianischem Portugiesisch]({{ '/' | relative_url }})


