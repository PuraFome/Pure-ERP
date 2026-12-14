import { defineConfig, devices } from '@playwright/test';

const baseURL = process.env.PLAYWRIGHT_BASE_URL || 'http://127.0.0.1:4300';

export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  workers: 1,
  reporter: 'list',
  projects: [
    {
      name: 'chromium',
      use: { baseURL, ...devices['Desktop Chrome'], browserName: 'chromium' },
    },
    {
      name: 'firefox',
      testMatch: '**/browser-smoke.spec.ts',
      use: { baseURL, ...devices['Desktop Firefox'], browserName: 'firefox' },
    },
    {
      name: 'webkit',
      testMatch: '**/browser-smoke.spec.ts',
      use: { baseURL, ...devices['Desktop Safari'], browserName: 'webkit' },
    },
  ],
  webServer: {
    command: 'npm run start -- --host 0.0.0.0 --port 4300',
    url: baseURL,
    reuseExistingServer: false,
    timeout: 240_000,
  },
});
