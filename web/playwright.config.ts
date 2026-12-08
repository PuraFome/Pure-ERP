import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  reporter: 'list',
  use: {
    baseURL: process.env.PLAYWRIGHT_BASE_URL ?? 'http://127.0.0.1:4200',
    ...devices['Desktop Chrome'],
  },
  webServer: {
    command: 'npm run start -- --host 0.0.0.0',
    url: process.env.PLAYWRIGHT_BASE_URL ?? 'http://127.0.0.1:4200',
    reuseExistingServer: !process.env.CI,
    timeout: 120_000,
  },
});
