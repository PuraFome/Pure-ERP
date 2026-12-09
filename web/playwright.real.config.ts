import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: './e2e',
  testMatch: 'real-product-api.spec.ts',
  workers: 1,
  reporter: 'list',
  use: {
    baseURL: 'http://localhost:4200',
    ...devices['Desktop Chrome'],
  },
});
