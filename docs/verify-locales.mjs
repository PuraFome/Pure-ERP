import assert from 'node:assert/strict';
import { existsSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const docsRoot = dirname(fileURLToPath(import.meta.url));
const locales = [
  'bg-BG', 'hr-HR', 'cs-CZ', 'da-DK', 'nl-NL', 'en-GB', 'et-EE', 'fi-FI',
  'fr-FR', 'de-DE', 'el-GR', 'hu-HU', 'ga-IE', 'it-IT', 'lv-LV', 'lt-LT',
  'mt-MT', 'pl-PL', 'pt-PT', 'ro-RO', 'sk-SK', 'sl-SI', 'es-ES', 'sv-SE',
];
const screenshots = [
  'categories.png', 'products.png', 'inventory.png', 'cash-registers.png', 'cash-session.png',
];
const lastSectionHasMvpSteps = (page) => {
  const sections = [...page.matchAll(/^## .+$/gm)];
  if (sections.length < 2) return false;
  const finalSection = page.slice(sections.at(-1).index);
  return /^## .+\n\n1\..*[\s\S]*\n8\./m.test(finalSection);
};

const root = readFileSync(join(docsRoot, 'index.md'), 'utf8');
const controls = readFileSync(join(docsRoot, '_includes', 'docs-controls.html'), 'utf8');
assert.match(controls, /docs\.css' \| relative_url \}\}\?v=\{\{ site\.time/, 'The stylesheet URL must change on each Pages build.');
assert.match(controls, /docs\.js' \| relative_url \}\}\?v=\{\{ site\.time/, 'The controls script URL must change on each Pages build.');
const config = readFileSync(join(docsRoot, '_config.yml'), 'utf8');
const selectorLocales = [...controls.matchAll(/value="\{\{ '\/([a-z]{2}-[A-Z]{2})\//g)].map((match) => match[1]);
assert.equal(selectorLocales.length, 24, 'The language selector must contain 24 EU locales.');
assert.equal(new Set(selectorLocales).size, 24, 'The language selector contains duplicate locales.');
assert.match(controls, /value="\{\{ '\/' \| relative_url \}\}"/, 'Brazilian Portuguese must link to the root page.');
assert.match(config, /^header_pages:\s*\[\]\s*$/m, 'Translated pages should not flood the theme header navigation.');
assert.match(root, /^lang: pt-BR$/m, 'The main documentation must declare Brazilian Portuguese.');
assert.match(root, /## Plano atual do MVP[\s\S]*$/m, 'The MVP plan must be the final section of the main page.');
for (const screenshot of screenshots) {
  const screen = screenshot.replace(/\.png$/, '');
  assert.ok(root.includes(`docs-screenshot.html locale="pt-BR" screen="${screen}"`), `pt-BR: missing screenshot component ${screen}.`);
  for (const theme of ['light', 'dark']) {
    assert.ok(existsSync(join(docsRoot, 'screenshots', 'pt-BR', `${screen}-${theme}.png`)), `pt-BR: missing ${screen}-${theme}.png.`);
  }
  assert.ok(!readFileSync(join(docsRoot, 'screenshots', 'pt-BR', `${screen}-light.png`)).equals(readFileSync(join(docsRoot, 'screenshots', 'pt-BR', `${screen}-dark.png`))), `pt-BR: ${screen} themes have identical images.`);
}

for (const locale of locales) {
  const file = join(docsRoot, locale, 'index.md');
  assert.ok(existsSync(file), `Missing documentation page: ${locale}`);
  const page = readFileSync(file, 'utf8');
  assert.match(page, new RegExp(`^lang: ${locale}$`, 'm'), `${locale}: incorrect lang metadata.`);
  assert.ok(page.includes(`locale="${locale}"`), `${locale}: language selector does not mark the current locale.`);
  assert.match(page, /language_label="[^"]+" theme_label="[^"]+" system_label="[^"]+" light_label="[^"]+" dark_label="[^"]+"/, `${locale}: translated language/theme controls are incomplete.`);
  assert.ok(lastSectionHasMvpSteps(page), `${locale}: the final section must contain the eight MVP steps.`);
  assert.match(page, /^\*\*[^*]+:\*\* \[app\.ts\]/m, `${locale}: source-code references are missing.`);
  for (const screenshot of screenshots) {
    const screen = screenshot.replace(/\.png$/, '');
    assert.ok(page.includes(`docs-screenshot.html locale="${locale}" screen="${screen}"`), `${locale}: missing screenshot component ${screen}.`);
    for (const theme of ['light', 'dark']) {
      assert.ok(existsSync(join(docsRoot, 'screenshots', locale, `${screen}-${theme}.png`)), `${locale}: missing ${screen}-${theme}.png.`);
    }
    assert.ok(!readFileSync(join(docsRoot, 'screenshots', locale, `${screen}-light.png`)).equals(readFileSync(join(docsRoot, 'screenshots', locale, `${screen}-dark.png`))), `${locale}: ${screen} themes have identical images.`);
  }
  assert.ok(page.trim().endsWith('}})'), `${locale}: page should finish with a link to the main documentation.`);
}

for (const asset of ['assets/docs.css', 'assets/docs.js', '_includes/docs-screenshot.html']) {
  assert.ok(existsSync(join(docsRoot, asset)), `Missing documentation theme asset: ${asset}`);
}
const css = readFileSync(join(docsRoot, 'assets', 'docs.css'), 'utf8');
const js = readFileSync(join(docsRoot, 'assets', 'docs.js'), 'utf8');
assert.match(css, /prefers-color-scheme:\s*dark/, 'System dark-mode preference is not handled.');
assert.match(css, /data-doc-theme="dark"/, 'Manual dark theme is missing.');
assert.match(css, /data-doc-theme="light"/, 'Manual light theme is missing.');
assert.match(css, /table tbody tr:nth-child\(even\)[\s\S]*background:[^;]*docs-table-alt/, 'Dark and light table rows must use explicit theme colors.');
assert.match(js, /pure-erp\.docs-theme/, 'Theme choice is not persisted.');
assert.match(js, /window\.location\.assign/, 'Language selection does not navigate.');

console.log(`Documentation checks passed: pt-BR + ${locales.length} EU locales, screenshots, source references, roadmap and themes.`);
