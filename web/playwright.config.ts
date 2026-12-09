import { defineConfig, devices } from '@playwright/test';

const baseURL = process.env.PLAYWRIGHT_BASE_URL ?? 'http://127.0.0.1:4300';

export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  workers: 1,
  reporter: 'list',
  use: {
    baseURL,
    ...devices['Desktop Chrome'],
  },
  webServer: {
    command: 'npm run start -- --host 0.0.0.0 --port 4300',
    url: baseURL,
    reuseExistingServer: false,
    timeout: 120_000,
  },
});
