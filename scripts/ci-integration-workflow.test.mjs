import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const workflow = readFileSync(new URL('../.github/workflows/ci.yml', import.meta.url), 'utf8');
const integrationJob = workflow.split(/\n  integration:\s*\n/)[1]?.split(/\n  [a-zA-Z_-]+:\s*\n/)[0];

test('CI runs CockroachDB-backed Go tests with both database roles', () => {
  assert.ok(integrationJob, 'CI must define a dedicated integration job');
  assert.match(integrationJob, /docker compose up -d db/, 'the integration job must start the local CockroachDB service');
  assert.match(integrationJob, /docker compose run --rm migrate\s*\n/, 'the integration job must apply migrations first');
  assert.match(integrationJob, /DATABASE_URL=postgres:\/\/runtime@db:26257\/pure_erp\?sslmode=verify-full/);
  assert.match(integrationJob, /MIGRATOR_DATABASE_URL=postgres:\/\/migrator@db:26257\/pure_erp\?sslmode=verify-full/);
  assert.match(integrationJob, /go test -v \.\/\.\.\. -count=1/, 'the integration job must run every Go package');
  assert.match(integrationJob, /migrate sh -c/, 'the integration job must preserve the Go image PATH in a non-login shell');
  assert.match(integrationJob, /grep -E "\^--- SKIP:/, 'the integration job must fail if a test is skipped');
});
