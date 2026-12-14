---
title: Public catalogue requests
layout: default
lang: en-GB
---

{% include docs-controls.html locale="en-GB" language_label="Language" theme_label="Theme" system_label="System" light_label="Light" dark_label="Dark" %}

# Public catalogue request contract

This page records the implementation of MVP phase 5. The public catalogue is available without an account. Its request form is shown only after the tenant has configured a privacy notice and a retention period.

## Customer flow

- Requests are accepted only for an active, published, unavailable product from an active tenant resolved by the public slug.
- The no-account form collects a name, contact method/value and positive whole-number quantity.
- Before submission, the page shows the tenant controller and privacy notice. The request records the notice version shown.
- Confirmation says the team received the request for review. It does not reserve stock, create a sale, promise replenishment or send a customer notification.
- Without a complete notice and retention configuration, the API rejects requests and the page does not offer the form.

## Internal queue and data handling

Administrators and stock staff can view and update requests for their own tenant; sales staff cannot access the queue. The queue can filter by status, product and received-date range (inclusive start, exclusive end), with pagination. Both selected dates are inclusive; the final date is sent as the start of the following day, so a single day can be queried by selecting the same start and end date. A request moves from `new` to `in_progress`, then to `closed`, `no_forecast` or `canceled`. Staff can save an internal handling note; it is visible only in the authorized queue and is never exposed in the public catalogue or the data-subject export. Each transition records the actor, time and prior/new state in the tenant-scoped audit log. Requests do not change stock, sales or till totals.

The PostgreSQL-compatible rate limiter applies five requests per tenant and network origin in a 15-minute window, shared between API instances. A database failure rejects a new request. Idempotent replays do not consume quota; reuse of a key with a different payload is rejected while the request data is retained.

The approved default retention period is 90 days. Open requests expire after that period from submission; if closed, canceled or marked `no_forecast` sooner, the period starts at closure and replaces the submission-based deadline. The service then removes the name, contact details and payload fingerprint derived from them. A hash of the random idempotency key remains so a retry cannot create a duplicate without retaining customer details. Administrators can change the tenant's period or clear it to disable new requests.

The implementation is covered by Docker unit, Playwright and CockroachDB tests for tenant isolation, CSRF, rate limiting, idempotency, role checks, transitions and retention. The local backup/restore drill covers all 38 public tables through migration 000034. The public catalogue and internal queue are localized in 25 interface locales. Production privacy/legal review, trusted proxy configuration and production backup proof remain separate launch gates.

The cleanup worker prunes counters unused for 24 hours at startup and hourly. This exceeds the current 15-minute windows; migration 000030 indexes `updated_at` for the cleanup query. The implementation uses `RemoteAddr` by default. `TRUSTED_PROXY_CIDRS` explicitly trusts configured proxies; when set, `X-Forwarded-For` is resolved from right to left and the first address outside the trusted networks is selected. The edge proxy must overwrite/append the actual client address. Forwarded headers from untrusted peers are ignored.
