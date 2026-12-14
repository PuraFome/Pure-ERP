import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const workflow = readFileSync(new URL('../.github/workflows/ci.yml', import.meta.url), 'utf8');
const integrationJob = workflow.split(/\n  integration:\s*\n/)[1]?.split(/\n  [a-zA-Z_-]+:\s*\n/)[0];
const foundationJob = workflow.split(/\n  foundation:\s*\n/)[1]?.split(/\n  integration:\s*\n/)[0];

test('CI runs CockroachDB-backed Go tests with runtime, migrator and isolated audit identities', () => {
  assert.ok(integrationJob, 'CI must define a dedicated integration job');
  assert.match(integrationJob, /docker compose up -d db/, 'the integration job must start the local CockroachDB service');
  assert.match(integrationJob, /docker compose run --rm migrate\s*\n/, 'the integration job must apply migrations first');
  assert.match(integrationJob, /DATABASE_URL=postgres:\/\/runtime@db:26257\/pure_erp\?sslmode=verify-full/);
  assert.match(integrationJob, /MIGRATOR_DATABASE_URL=postgres:\/\/migrator@db:26257\/pure_erp\?sslmode=verify-full/);
  assert.match(integrationJob, /AUDIT_DATABASE_URL=postgres:\/\/root@db:26257\/pure_erp\?sslmode=verify-full/, 'role ownership assertions must use an admin-only test connection');
  assert.match(integrationJob, /go test -v \.\/\.\.\. -count=1/, 'the integration job must run every Go package');
  assert.match(integrationJob, /migrate sh -c/, 'the integration job must preserve the Go image PATH in a non-login shell');
  assert.match(integrationJob, /grep -E "\^--- SKIP:/, 'the integration job must fail if a test is skipped');
});

test('Playwright CI dependencies use the pinned Ubuntu 24.04 runner', () => {
  assert.ok(foundationJob, 'CI must define a foundation job');
  assert.match(foundationJob, /runs-on:\s*ubuntu-24\.04/, 'avoid the moving ubuntu-latest image for apt-based Playwright dependency installation');
  assert.match(foundationJob, /playwright install --with-deps chromium firefox webkit/, 'keep the three browser engines and their system dependencies installed');
});
