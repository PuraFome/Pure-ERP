---
title: Pure ERP — documentazione MVP
layout: default
lang: it-IT
---

{% include docs-controls.html locale="it-IT" language_label="Lingua" theme_label="Tema" system_label="Sistema" light_label="Chiaro" dark_label="Scuro" %}

# Pure ERP

Questa documentazione descrive ciò che è già disponibile, i riferimenti al codice e il lavoro ancora necessario per l’MVP. Le schermate mostrano l’applicazione con dati di esempio.

## Stato attuale

- **Fondamenta e accesso:** Go, Connect, Protocol Buffers, Angular Material e CockroachDB con TLS. Accesso, scelta del negozio dopo la verifica della password, nuova verifica dell’appartenenza, TOTP obbligatorio per gli amministratori e autorizzazioni controllate dall’API. Le nuove password richiedono almeno 12 caratteri. Inviti e recupero password sono ancora da realizzare; SMTP sarà configurabile.
- **Categorie e prodotti:** creazione e modifica delle categorie; ricerca, modifica, attivazione e disattivazione dei prodotti. Il prezzo di vendita è obbligatorio, anche se pari a zero. Immagini JPG, PNG e WebP fino a 5 MB. Le modifiche vengono registrate nell’audit.
- **Magazzino:** giacenza iniziale, entrate, rettifiche da conteggio fisico, registro movimenti immutabile, cronologia e riconciliazione. Una riduzione richiede un amministratore; le giacenze negative sono rifiutate. Le chiavi di idempotenza proteggono le scritture.
- **Casse:** l’amministratore registra i terminali fisici nelle Impostazioni. Amministratori e venditori visualizzano i terminali attivi e possono aprire o chiudere una sessione. È consentita una sola sessione aperta per terminale. Solo un amministratore può registrare direttamente un versamento o un prelievo. Il venditore può richiedere un versamento o un prelievo; l’amministratore approva o respinge la richiesta. Una richiesta in sospeso impedisce la chiusura.
- **Interfaccia:** percorsi `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` e `/cash`. L’app supporta 25 lingue: le 24 lingue ufficiali dell’UE e il portoghese brasiliano. Il tema segue il sistema per impostazione predefinita; è possibile scegliere e salvare anche chiaro o scuro.

**Riferimenti al codice:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Schermate

{% include docs-screenshot.html locale="it-IT" screen="categories" alt="Categorie" light_label="Chiaro" dark_label="Scuro" %}

{% include docs-screenshot.html locale="it-IT" screen="products" alt="Prodotti" light_label="Chiaro" dark_label="Scuro" %}

{% include docs-screenshot.html locale="it-IT" screen="inventory" alt="Magazzino" light_label="Chiaro" dark_label="Scuro" %}

{% include docs-screenshot.html locale="it-IT" screen="cash-registers" alt="Terminali di cassa" light_label="Chiaro" dark_label="Scuro" %}

{% include docs-screenshot.html locale="it-IT" screen="cash-session" alt="Sessione di cassa aperta" light_label="Chiaro" dark_label="Scuro" %}

{% include docs-screenshot.html locale="it-IT" screen="sales" alt="Schermata vendite" light_label="Chiaro" dark_label="Scuro" %}

Il reso può essere parziale o totale. Tornano a magazzino solo gli articoli approvati per la rivendita; il rimborso è limitato ai pagamenti ricevuti e richiede l’approvazione di un amministratore.

Le vendite vengono registrate in una sessione di cassa aperta. I pagamenti possono essere suddivisi; la ricevuta non è un documento fiscale.

## Test e limiti

La CI esegue test Go, test unitari Angular e Playwright. I test del browser usano un’API simulata: non dimostrano le transazioni CockroachDB né l’autorizzazione fiscale reale. Mancano test di vendita concorrente, verifiche avversarie dell’isolamento tra tenant e prova di ripristino dei backup. È ancora da aggiungere anche la misurazione automatica del contrasto WCAG 2.2 AA.

Le vendite non aggiornano ancora il saldo di cassa. Il servizio impedisce la chiusura quando il contatore dei documenti fiscali irrisolti supera zero, ma il futuro flusso di vendita e documenti non aggiorna ancora il contatore. NFC-e brasiliana e avviso per gli altri Paesi sono pianificati, non implementati.

## Piano MVP attuale

1. Collegare vendite e stati fiscali al saldo e alla chiusura della cassa; richieste e approvazioni sono già operative.
2. Realizzare le vendite interne con carrello, prezzo ricalcolato dal server, pagamenti suddivisi, idempotenza e scarico atomico delle scorte.
3. I resi sono implementati nell’API e in `/sales`: vengono registrati il motivo e le quantità da rivendere o scartare; solo un amministratore approva rimborsi entro i pagamenti ricevuti.
4. Completare NFC-e modello 65 in Brasile: dati fiscali verificati dal commercialista, certificato e CSC protetti, generazione e firma XML, omologazione a San Paolo, risposte e rifiuti SEFAZ, conservazione di XML/protocollo, DANFE con QR, annullamento e procedura di emergenza consentita dallo Stato.
5. Negli altri Paesi, mostrare che l’emissione fiscale è in sviluppo e lasciare la funzione disattivata; valutare le integrazioni nazionali dopo l’MVP.
6. Creare un catalogo pubblico responsivo e una coda interna per le richieste di rifornimento.
7. Aggiungere dashboard, report vendite/cassa/magazzino, importazione ed esportazione CSV, inviti e recupero password tramite SMTP configurabile.
8. Prima del lancio, testare concorrenza e isolamento, rivedere traduzioni e accessibilità, dimostrare backup e ripristino e convalidare privacy e procedure fiscali brasiliane.

[Lingue ufficiali UE](https://european-union.europa.eu/principles-countries-history/languages_en) · [Codice sorgente](https://github.com/PuraFome/Pure-ERP) · [Documentazione principale in portoghese brasiliano]({{ '/' | relative_url }})


