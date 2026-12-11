---
title: Pure ERP — MVP documentation
layout: default
lang: en-GB
---

{% include docs-controls.html locale="en-GB" language_label="Language" theme_label="Theme" system_label="System" light_label="Light" dark_label="Dark" %}

# Pure ERP

This page describes what the ERP can do today, where the code lives and what remains for the MVP. The screenshots show the interface with sample data; links point to the source files.

## Current implementation

- **Platform and access:** Go, Connect, Protocol Buffers, Angular Material and CockroachDB over TLS. Sign-in, shop selection after password verification, membership revalidation, mandatory TOTP for administrators and API-side permission checks. New passwords must be at least 12 characters. User invitations and password recovery are not implemented; SMTP will be configurable.
- **Categories and products:** create and edit categories; search, edit, activate and deactivate products. A sale price is required, including zero. JPG, PNG and WebP uploads are limited to 5 MB. Changes are recorded in the audit trail.
- **Stock:** opening balance, manual receipts, physical-count adjustments, an immutable movement ledger, history and reconciliation. Reductions require an administrator; negative stock is rejected. Idempotency keys protect writes.
- **Till terminals and sessions:** an administrator registers physical tills in Settings. Administrators and sales staff can view active terminals and open or close a session. Each terminal can have only one open session. Staff can request a cash supply or withdrawal; an administrator approves or rejects it. An unresolved request blocks closing. Administrators can also post a movement directly.
- **Sales:** `/sales` uses the active till session, supports whole-unit quantities and split manual payments, refreshes changed prices for a second confirmation and prints a non-fiscal receipt. Search covers product name, SKU and barcode.
- **Interface:** routes are `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers`, `/cash` and `/sales`. The app supports 25 locales: the 24 official EU languages plus Brazilian Portuguese. The theme follows the system by default; users can also choose light or dark, and the preference is saved.

**Code references:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Screens

{% include docs-screenshot.html locale="en-GB" screen="categories" alt="Categories" light_label="Light" dark_label="Dark" %}

{% include docs-screenshot.html locale="en-GB" screen="products" alt="Products" light_label="Light" dark_label="Dark" %}

{% include docs-screenshot.html locale="en-GB" screen="inventory" alt="Stock" light_label="Light" dark_label="Dark" %}

{% include docs-screenshot.html locale="en-GB" screen="cash-registers" alt="Physical till terminals" light_label="Light" dark_label="Dark" %}

{% include docs-screenshot.html locale="en-GB" screen="cash-session" alt="Open till session" light_label="Light" dark_label="Dark" %}

{% include docs-screenshot.html locale="en-GB" screen="sales" alt="Sales screen with products and an empty basket" light_label="Light" dark_label="Dark" %}

Returns can be partial or complete. Only items approved for resale return to stock; refunds are capped at payments received and require administrator approval.

## Tests and limits

CI runs Go tests, Angular unit tests and Playwright. Browser tests use a mocked API; they do not prove transactions against CockroachDB or real tax-authority approval. Concurrent-sale tests, adversarial tenant-isolation checks and a backup-restore exercise are still outstanding. Automated WCAG 2.2 AA contrast measurement is also pending.

The sale transaction updates cash received and increments the pending-fiscal counter when required. Returns/refunds and resolving fiscal states are not implemented. Brazilian NFC-e and the notice for other countries remain pending. The sales browser flow covers split payments, the non-fiscal receipt, themes, mobile overflow and all 25 locales; see [sales.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/sales.spec.ts).

## Current MVP plan

1. Connect sales and fiscal states to till balances and closing. Staff requests, administrator decisions and the pending-request closing block are implemented.
2. Build internal sales with a basket, server-side price calculation, split payments, idempotency and an atomic stock deduction.
3. Returns are implemented in the API and on `/sales`: the reason and quantities for resale or discard are recorded; only an administrator approves refunds, capped at payments received.
4. Deliver Brazil’s NFC-e model 65 flow: accountant-validated tax data, protected certificate and CSC, XML generation and signing, São Paulo sandbox testing, SEFAZ responses and rejections, XML/protocol storage, DANFE with QR code, cancellation and the contingency procedure allowed by the state.
5. For other countries, show that fiscal issuance is in development and keep it disabled; assess those integrations after the MVP.
6. Build a responsive public catalogue and an internal queue for out-of-stock requests.
7. Add a dashboard, sales/till/stock reports, CSV import/export, invitations and password recovery through configurable SMTP.
8. Before launch, test concurrency and isolation, review translations and accessibility, prove backup and restore, and validate privacy and Brazilian tax procedures.

[Official EU language list](https://european-union.europa.eu/principles-countries-history/languages_en) · [Source code](https://github.com/PuraFome/Pure-ERP) · [Main documentation in Brazilian Portuguese]({{ '/' | relative_url }})


