import { readFileSync, readdirSync } from 'node:fs';
import { basename, join, resolve } from 'node:path';
import { expect, test } from '@playwright/test';

const docsRoot = resolve(process.cwd(), '../docs');
const baseUrl = readFileSync(join(docsRoot, '_config.yml'), 'utf8').match(/^baseurl:\s*(\S+)/m)?.[1] ?? '';
const docsCss = readFileSync(join(docsRoot, 'assets/docs.css'), 'utf8');
const docsJs = readFileSync(join(docsRoot, 'assets/docs.js'), 'utf8');
const controlsTemplate = readFileSync(join(docsRoot, '_includes/docs-controls.html'), 'utf8');
const locales = ['pt-BR', ...readdirSync(docsRoot, { withFileTypes: true })
  .filter((entry) => entry.isDirectory() && /^[a-z]{2}-[A-Z]{2}$/.test(entry.name))
  .map((entry) => entry.name)
  .sort()];
const localeOptions = [...controlsTemplate.matchAll(/<option value="\{\{ '([^']+)' \| relative_url \}\}"[^>]*>(.*?)<\/option>/g)]
  .map(([, path, name]) => `<option value="${baseUrl}${path}">${name}</option>`)
  .join('');

function escapeHtml(value: string): string {
  return value.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;');
}

function inlineMarkdown(value: string): string {
  return escapeHtml(value)
    .replace(/`([^`]+)`/g, '<code>$1</code>')
    .replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
    .replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<a href="#">$1</a>');
}

function renderMarkdown(markdown: string): string {
  const lines = markdown.replace(/^---\r?\n[\s\S]*?\r?\n---\r?\n/, '').split(/\r?\n/);
  const html: string[] = [];
  for (let index = 0; index < lines.length; index += 1) {
    const line = lines[index];
    if (!line.trim()) continue;
    const shot = line.match(/^\{% include docs-screenshot\.html (.+) %\}$/);
    if (shot) {
      const attribute = (name: string) => shot[1].match(new RegExp(`${name}="([^"]+)"`))?.[1] ?? '';
      const locale = attribute('locale');
      const screen = attribute('screen');
      const light = `${baseUrl}/screenshots/${locale}/${screen}-light.png`;
      const dark = `${baseUrl}/screenshots/${locale}/${screen}-dark.png`;
      html.push(`<figure class="docs-shot" data-light-src="${light}" data-dark-src="${dark}">
        <div class="docs-shot-controls" role="group" aria-label="${escapeHtml(attribute('alt'))}">
          <button type="button" data-shot-theme="light" aria-pressed="true">${escapeHtml(attribute('light_label'))}</button>
          <button type="button" data-shot-theme="dark" aria-pressed="false">${escapeHtml(attribute('dark_label'))}</button>
        </div><img src="${light}" alt="${escapeHtml(attribute('alt'))}"></figure>`);
      continue;
    }
    if (line.startsWith('{%')) continue;
    const image = line.match(/^!\[([^\]]*)\]\(([^)]+)\)$/);
    if (image) {
      const imagePath = join(docsRoot, 'screenshots', basename(image[2]));
      const data = readFileSync(imagePath).toString('base64');
      html.push(`<img alt="${escapeHtml(image[1])}" src="data:image/png;base64,${data}">`);
      continue;
    }
    const heading = line.match(/^(#{1,6})\s+(.+)$/);
    if (heading) {
      const level = heading[1].length;
      html.push(`<h${level}>${inlineMarkdown(heading[2])}</h${level}>`);
      continue;
    }
    if (line.trim().startsWith('|')) {
      const rows: string[][] = [];
      while (index < lines.length && lines[index].trim().startsWith('|')) {
        const cells = lines[index].split('|').slice(1, -1).map((cell) => cell.trim());
        if (!cells.every((cell) => /^:?-{3,}:?$/.test(cell))) rows.push(cells);
        index += 1;
      }
      index -= 1;
      html.push(`<table><tbody>${rows.map((row, rowIndex) => `<tr>${row.map((cell) => rowIndex === 0 ? `<th>${inlineMarkdown(cell)}</th>` : `<td>${inlineMarkdown(cell)}</td>`).join('')}</tr>`).join('')}</tbody></table>`);
      continue;
    }
    const listItem = line.match(/^\s*(?:-\s+|\d+\.\s+)(.+)$/);
    if (listItem) {
      html.push(`<p>${inlineMarkdown(listItem[1])}</p>`);
      continue;
    }
    html.push(`<p>${inlineMarkdown(line)}</p>`);
  }
  return html.join('\n');
}

function includeLabel(include: string, key: string): string {
  return include.match(new RegExp(`${key}="([^"]+)"`))?.[1] ?? key;
}

function contrastRatio(foreground: string, background: string): number {
  const luminance = (color: string) => {
    const channels = color.match(/\d+/g)!.slice(0, 3).map((channel) => Number(channel) / 255).map((channel) => channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4);
    return 0.2126 * channels[0] + 0.7152 * channels[1] + 0.0722 * channels[2];
  };
  const foregroundLuminance = luminance(foreground);
  const backgroundLuminance = luminance(background);
  return (Math.max(foregroundLuminance, backgroundLuminance) + 0.05) / (Math.min(foregroundLuminance, backgroundLuminance) + 0.05);
}

test('all documentation locales render their screens and stay readable in every theme', async ({ page }) => {
  test.setTimeout(120_000);
  await page.route('**/screenshots/**', async (route) => {
    const match = new URL(route.request().url()).pathname.match(/\/screenshots\/([a-z]{2}-[A-Z]{2})\/([a-z-]+)-(light|dark)\.png$/);
    if (!match) return route.abort();
    await route.fulfill({ status: 200, contentType: 'image/png', body: readFileSync(join(docsRoot, 'screenshots', match[1], `${match[2]}-${match[3]}.png`)) });
  });
  await page.emulateMedia({ colorScheme: 'dark' });
  await page.goto('/');

  for (const locale of locales) {
    const pagePath = locale === 'pt-BR' ? join(docsRoot, 'index.md') : join(docsRoot, locale, 'index.md');
    const markdown = readFileSync(pagePath, 'utf8');
    const screenshotCount = (markdown.match(/^\{% include docs-screenshot\.html /gm) ?? []).length;
    const include = markdown.match(/\{% include docs-controls\.html ([^%]+)%\}/)?.[1] ?? '';
    const languageLabel = includeLabel(include, 'language_label');
    const themeLabel = includeLabel(include, 'theme_label');
    const currentRoute = locale === 'pt-BR' ? `${baseUrl}/` : `${baseUrl}/${locale}/`;
    const controls = `<nav class="docs-controls" aria-label="${languageLabel}">
      <label for="docs-language">${languageLabel}</label><select id="docs-language" data-current-locale="${locale}">${localeOptions}</select>
      <label for="docs-theme">${themeLabel}</label><select id="docs-theme">
        <option value="system">${includeLabel(include, 'system_label')}</option>
        <option value="light">${includeLabel(include, 'light_label')}</option>
        <option value="dark">${includeLabel(include, 'dark_label')}</option>
      </select></nav>`;

    await page.setContent(`<html lang="${locale}"><head><style>${docsCss}</style></head><body>
      <header class="site-header"><div class="wrapper"><a class="site-title">Pure ERP</a></div></header>
      <main class="page-content wrapper"><article class="docs-body">${controls}${renderMarkdown(markdown)}</article></main>
      <footer class="site-footer"></footer><script>${docsJs}</script></body></html>`);
    await page.evaluate((route) => {
      const language = document.querySelector<HTMLSelectElement>('#docs-language')!;
      const theme = document.querySelector<HTMLSelectElement>('#docs-theme')!;
      language.value = route;
      localStorage.removeItem('pure-erp.docs-theme');
      theme.value = 'system';
      theme.dispatchEvent(new Event('change', { bubbles: true }));
    }, currentRoute);

    await expect(page.locator('html')).toHaveAttribute('lang', locale);
    await expect(page.getByRole('heading', { level: 1, name: 'Pure ERP' })).toBeVisible();
    await expect(page.locator('#docs-language')).toHaveValue(currentRoute);
    await expect(page.locator('label[for="docs-language"]')).toHaveText(languageLabel);
    await expect(page.locator('label[for="docs-theme"]')).toHaveText(themeLabel);
    await expect(page.locator('#docs-language option')).toHaveCount(25);
    await expect(page.locator('.docs-body img')).toHaveCount(screenshotCount);
    await expect(page.locator('.docs-shot')).toHaveCount(screenshotCount);
    await expect(page.locator('.docs-shot-controls button')).toHaveCount(screenshotCount * 2);
    await expect.poll(() => page.locator('.docs-body img').evaluateAll((images) => images.every((image) => {
      const element = image as HTMLImageElement;
      return element.complete && element.naturalWidth > 0 && getComputedStyle(element).display !== 'none';
    }))).toBe(true);
    await expect(page.locator('#docs-theme')).toHaveValue('system');
    await expect(page.locator('.docs-body')).toContainText(/./);
    await expect(page.locator('.docs-body')).not.toContainText(/\{\{|\{%|undefined/i);

    const theme = page.locator('#docs-theme');
    await expect.poll(() => page.locator('body').evaluate((body) => getComputedStyle(body).backgroundColor)).toBe('rgb(23, 18, 22)');
    const darkTextColors = await page.locator('.docs-body p').first().evaluate((paragraph) => ({
      foreground: getComputedStyle(paragraph).color,
      background: getComputedStyle(document.body).backgroundColor,
    }));
    expect(contrastRatio(darkTextColors.foreground, darkTextColors.background)).toBeGreaterThanOrEqual(4.5);
    const darkLinkColors = await page.locator('.docs-body a').first().evaluate((link) => ({
      foreground: getComputedStyle(link).color,
      background: getComputedStyle(document.body).backgroundColor,
    }));
    expect(contrastRatio(darkLinkColors.foreground, darkLinkColors.background)).toBeGreaterThanOrEqual(4.5);
    await theme.selectOption('light');
    await expect.poll(() => page.locator('body').evaluate((body) => getComputedStyle(body).backgroundColor)).toBe('rgb(255, 250, 250)');
    const lightTextColors = await page.locator('.docs-body p').first().evaluate((paragraph) => ({
      foreground: getComputedStyle(paragraph).color,
      background: getComputedStyle(document.body).backgroundColor,
    }));
    expect(contrastRatio(lightTextColors.foreground, lightTextColors.background)).toBeGreaterThanOrEqual(4.5);
    const lightLinkColors = await page.locator('.docs-body a').first().evaluate((link) => ({
      foreground: getComputedStyle(link).color,
      background: getComputedStyle(document.body).backgroundColor,
    }));
    expect(contrastRatio(lightLinkColors.foreground, lightLinkColors.background)).toBeGreaterThanOrEqual(4.5);
    await theme.selectOption('dark');
    await expect.poll(() => page.locator('body').evaluate((body) => getComputedStyle(body).backgroundColor)).toBe('rgb(23, 18, 22)');
    if (locale === 'pt-BR') {
      const darkTableColors = await page.locator('tbody tr:nth-child(even) td').first().evaluate((cell) => ({
        foreground: getComputedStyle(cell).color,
        background: getComputedStyle(cell.parentElement!).backgroundColor,
      }));
      const darkTableContrast = contrastRatio(darkTableColors.foreground, darkTableColors.background);
      expect(darkTableContrast).toBeGreaterThanOrEqual(4.5);
    }
    await theme.selectOption('system');
    await page.emulateMedia({ colorScheme: 'light' });
    await expect.poll(() => page.locator('body').evaluate((body) => getComputedStyle(body).backgroundColor)).toBe('rgb(255, 250, 250)');
    await page.emulateMedia({ colorScheme: 'dark' });
    for (const shot of await page.locator('.docs-shot').all()) {
      const filename = await shot.getAttribute('data-light-src');
      const group = shot.locator('.docs-shot-controls');
      await group.getByRole('button', { name: includeLabel(include, 'light_label') }).click();
      await expect(shot.locator('img')).toHaveAttribute('src', filename!);
      await group.getByRole('button', { name: includeLabel(include, 'dark_label') }).click();
      await expect(shot.locator('img')).toHaveAttribute('src', filename!.replace('-light.png', '-dark.png'));
    }
  }

});
