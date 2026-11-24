// Builds internal/web/assets/vendor/lucide/sprite.svg from an unpacked
// lucide-static package: only the icons listed in icons.txt next to the
// sprite (the design guide's Iconography catalogue plus the interface
// icons the components use). Each icon becomes <symbol id="<name>">.
//
//   npm pack lucide-static@<version> && tar -xzf lucide-static-<version>.tgz
//   node scripts/lucide-sprite.mjs package
//
// Record the version in internal/web/assets/vendor/README.md.
import { readFileSync, writeFileSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const pkg = process.argv[2];
if (!pkg) { console.error('usage: node scripts/lucide-sprite.mjs <unpacked lucide-static package dir>'); process.exit(2); }
const out = join(dirname(fileURLToPath(import.meta.url)), '../internal/web/assets/vendor/lucide');
const names = readFileSync(join(out, 'icons.txt'), 'utf8').split('\n')
  .map(l => l.replace(/#.*/, '').trim()).filter(Boolean);
const version = JSON.parse(readFileSync(join(pkg, 'package.json'), 'utf8')).version;
let body = '';
for (const n of [...new Set(names)].sort()) {
  const svg = readFileSync(join(pkg, 'icons', n + '.svg'), 'utf8');
  const inner = svg.replace(/<!--[\s\S]*?-->/g, '').replace(/^[\s\S]*?<svg[^>]*>/, '').replace(/<\/svg>\s*$/, '').trim()
    .replace(/\s*\n\s*/g, '');
  if (/<script|on\w+=|href=/i.test(inner)) throw new Error(n + ': unexpected content');
  body += `<symbol id="${n}" viewBox="0 0 24 24"><g fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${inner}</g></symbol>\n`;
}
writeFileSync(join(out, 'sprite.svg'),
  `<svg xmlns="http://www.w3.org/2000/svg"><!-- Lucide ${version} (ISC), icons listed in icons.txt; built by scripts/lucide-sprite.mjs -->\n${body}</svg>\n`);
console.log(`${names.length} icons from lucide-static ${version}`);
