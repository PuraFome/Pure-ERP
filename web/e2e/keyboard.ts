import { expect, type Locator, type Page } from '@playwright/test';
import { AuthenticationStep } from '../src/app/gen/stock/v1/health_pb';
import { mockIdentityApi, testCredentials } from './identity-api';

export async function tabTo(page: Page, target: Locator, maxTabs = 80): Promise<void> {
  for (let index = 0; index < maxTabs; index += 1) {
    if (await target.evaluate(element => element === document.activeElement).catch(() => false)) return;
    await page.keyboard.press('Tab');
  }
  throw new Error(`Target was not reached after ${maxTabs} Tab presses`);
}

export async function expectVisibleFocusIndicator(target: Locator): Promise<void> {
  const indicator = await target.evaluate(element => {
    const style = getComputedStyle(element);
    const container = element.closest('.sales-page, .cash-session-page');
    return {
      outlineStyle: style.outlineStyle,
      outlineWidth: style.outlineWidth,
      outlineColor: style.outlineColor,
      backgroundColor: container ? getComputedStyle(container).backgroundColor : '',
    };
  });
  if (indicator.outlineStyle !== 'solid' || indicator.outlineWidth !== '3px' || indicator.outlineColor === 'rgba(0, 0, 0, 0)') {
    throw new Error(`Expected visible 3px outline, received ${JSON.stringify(indicator)}`);
  }
  const contrast = contrastRatio(indicator.outlineColor, indicator.backgroundColor);
  if (contrast < 3) throw new Error(`Expected focus outline contrast >= 3:1, received ${contrast.toFixed(2)}:1`);
}

function contrastRatio(foreground: string, background: string): number {
  const luminance = (color: string): number => {
    const channels = color.match(/[\d.]+/g)?.slice(0, 3).map(Number);
    if (!channels || channels.length !== 3) throw new Error(`Cannot parse color ${color}`);
    const linear = channels.map(channel => {
      const value = channel / 255;
      return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * linear[0] + 0.7152 * linear[1] + 0.0722 * linear[2];
  };
  const first = luminance(foreground);
  const second = luminance(background);
  return (Math.max(first, second) + 0.05) / (Math.min(first, second) + 0.05);
}

export async function signInWithKeyboard(page: Page, roles: string[], seedOpenCashSession = false): Promise<void> {
  await mockIdentityApi(page, AuthenticationStep.AUTHENTICATED, roles, false, seedOpenCashSession);
  await page.goto('/');

  const email = page.getByLabel('E-mail');
  await tabTo(page, email);
  await page.keyboard.type(testCredentials.email);
  await page.keyboard.press('Tab');
  await page.keyboard.type(testCredentials.password);
  const continueButton = page.getByRole('button', { name: 'Continuar' });
  await tabTo(page, continueButton);
  await page.keyboard.press('Enter');

  const tenant = page.getByRole('button', { name: 'loja-demo' });
  await tabTo(page, tenant);
  await page.keyboard.press('Enter');
  await expect(page.getByRole('heading', { name: 'Bem-vindo ao Pure ERP' })).toBeVisible();
}
