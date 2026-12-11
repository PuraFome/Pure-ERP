import { randomUUID } from 'node:crypto';
import { rename, rm } from 'node:fs/promises';
import type { Page } from '@playwright/test';

export async function capturePageScreenshot(page: Page, path: string): Promise<void> {
  const temporaryPath = path.replace(/\.png$/i, `.${randomUUID()}.tmp.png`);
  try {
    await page.screenshot({ path: temporaryPath, fullPage: true, type: 'png' });
    await rename(temporaryPath, path);
  } finally {
    await rm(temporaryPath, { force: true });
  }
}
