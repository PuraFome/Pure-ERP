---
title: Pure ERP — MVP documentation
layout: default
lang: en-GB
---

{% include docs-controls.html locale="en-GB" language_label="Language" theme_label="Theme" system_label="System" light_label="Light" dark_label="Dark" %}

# Pure ERP

This page describes what the ERP can do today, where the code lives and what remains for the MVP. The screenshots show the interface with sample data; links point to the source files.

> This English page is a draft pending native-language review. The maintained product status is on the [Brazilian Portuguese page]({{ '/' | relative_url }}).

## Current implementation

- **Platform and security:** Go, Connect, Protocol Buffers, Angular Material and CockroachDB over TLS. Tenant-scoped tables use forced Row-Level Security and serializable transactions. Sign-in, shop selection after password verification, membership revalidation, mandatory TOTP for administrators, session revocation for inactive tenants and API-side permission checks are implemented.
- **Accounts:** invitations and password recovery use single-use tokens, attempt limits and session revocation. Delivery requires production SMTP credentials and a configured sender domain.
- **Categories, products and stock:** category and product management, search by name/SKU/barcode, optional JPG/PNG/WebP images up to 5 MB, atomic CSV import with preview, opening balances, receipts and physical-count adjustments. Movements are immutable and idempotent; negative balances are rejected. The CockroachDB integration test verifies concurrent receipts, the ledger and projected balance, idempotent replay and reconciliation.
- **Till terminals and sessions:** an administrator registers physical tills in Settings. Administrators and sales staff can view active terminals and open or close a session. Each terminal can have only one open session. Staff can request a cash supply or withdrawal; an administrator approves or rejects it. An unresolved request blocks closing.
- **Sales and returns:** `/sales` uses the active till session, supports whole-unit quantities, split manual payments and a printable non-fiscal receipt. Partial and full returns record resale or discard quantities; only an administrator can approve refunds, capped at payments received.
- **Fiscal demo:** `/fiscal-demo` shows fictional records and a persistent notice that the integration is in development. It does not transmit anything to SEFAZ; real NFC-e is outside this MVP.
- **Public catalogue and requests:** available at `/store/{slug}` without an account. Products are opt-in. Visitors can request an unavailable product only when the tenant has configured its privacy notice and retention period. The 90-day default runs from submission while a request is open, or from closure if it is closed sooner; expired contact data is anonymised. Admin and stock staff process the tenant-isolated queue at `/catalog/requests`; administrators manage the notice at `/settings/privacy`. Requests do not reserve stock, promise replenishment or send external messages. Read the [request contract](catalog-requests.md). Anonymous image delivery is limited to active, published products; responses are not cached.
- **Reports:** daily summary and filtered CSV exports for products, balances, movements and sales/returns, with server-side role checks.
- **Interface:** routes include `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers`, `/settings/privacy`, `/catalog/requests`, `/cash` and `/sales`. The app supports 25 locales: the 24 official EU languages plus Brazilian Portuguese. The theme follows the system by default; users can also choose light or dark, and the preference is saved.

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

The local Docker Go checks and vet passed, and Angular passed 100 unit tests. The final Playwright run had 79 passes and one real-API product flow skipped because credentials were not configured. An intermittent till-terminal locator failure did not recur across 20 focused runs or the final full suite. Browser tests mostly use a mocked API and do not replace CockroachDB transactions or tax-authority homologation. CockroachDB integration tests cover concurrent stock receipts and sales, tenant isolation, CSV reports and imports, public catalog images and requests, cash requests and inactive-tenant sessions.

The local backup/restore proof covers all 35 public tables through migration 000031. Automated axe-core scans passed on the main routes, reports and public catalog across supported themes and viewports. Manual keyboard, screen-reader, contrast, translation and legal reviews remain launch gates. Production backup/restore and SMTP delivery remain pending. Real Brazilian NFC-e is outside this MVP.

## Current MVP plan

1. Fix the pending Playwright gate: investigate the till-terminal edit failure and rerun the complete browser suite.
2. Internal sales: complete, including server-confirmed prices, split payments, idempotency, atomic stock deduction, history and non-fiscal receipt.
3. Returns and refunds: complete in the API and `/sales`; refund approval is administrative and capped at collected payments.
4. Fiscal demo: complete. `/fiscal-demo` uses fictional local fixtures and a persistent notice; it has no issuance action and sends nothing to SEFAZ. Real NFC-e is outside this MVP and requires a separately approved phase.
5. Other countries: `/sales` displays a translated notice that integrated fiscal issuance is in development; no issuance action is available.
6. Public catalogue and restock: the no-account request form, shared database rate limit, privacy settings and internal tenant-isolated queue are implemented. Configure an approved notice and retention period per tenant before accepting requests; review proxy-aware rate-limit operation for the pilot deployment.
7. Operations: reports, CSV import/export, invitations and password recovery are implemented; SMTP delivery requires production credentials and a sender domain.
8. Launch gates: complete adversarial isolation coverage, manual accessibility and pilot translation reviews, local backup/restore, and privacy/support/legal review. Real Brazilian NFC-e homologation is outside this MVP.

[Official EU language list](https://european-union.europa.eu/principles-countries-history/languages_en) · [Source code](https://github.com/PuraFome/Pure-ERP) · [Main documentation in Brazilian Portuguese]({{ '/' | relative_url }})


