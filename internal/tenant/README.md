# Tenant context spike

Before any product table is introduced, the database access layer must prove that tenant context is bound to the same transaction and pooled connection as each query. The context must come from an authenticated membership in Go; request headers and route parameters are never authorization.

The spike will use `SET LOCAL application_name = 'estoque.<validated UUID>'` inside a transaction, force row-level security on a tenant-scoped table, and query it as a non-admin runtime role. Missing or malformed context must reveal or change no rows. Pool reuse and transaction retry behavior must be checked against the selected CockroachDB version.

Local CockroachDB in Compose is an insecure, single-node development service only. Cloud plan, region, backups, production roles, and operational recovery remain separate launch gates.
