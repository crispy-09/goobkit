// Regenerates testdata/derived_vectors.json: what the JavaScript paletteFromSeed (ui/src/lib/palette.js) makes of
// a few hundred seeds, with and without tint, for light and dark. palette_test.go holds go/theme's Derive to it.
//
//   node testdata/derived_js.mjs            (from go/theme; writes the file next to this script)
//   node testdata/derived_js.mjs out.json   (somewhere else, as the test does to check the file is current)
//
// The seeds are fixed (some hand-picked edge cases, the rest from a seeded generator), so the file only changes
// when the JavaScript's output does.

import { writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
import { paletteFromSeed } from '../../../ui/src/lib/palette.js';

const edge = [
  '#000000', '#ffffff', '#808080', '#767676', '#1c1c1e', '#f2f2f4', '#ff0000', '#00ff00', '#0000ff', '#ffff00',
  '#00ffff', '#ff00ff', '#ffd700', '#ffeb3b', '#fdd835', '#6750a4', '#006ff0', '#0a84ff', '#34c759', '#ff9500',
  '#ff3b30', '#8e8e93', '#030303', '#fcfcfc', '#6d5e0f', '#3a6ea5', '#0d8090', '#2e7d4f', '#5856d6', '#9b3fd0',
  '#c2185b', '#d0451b', '#b07d12', '#6b7280', '#7f7f80', '#807f7f', '#0f0f10', '#e8e8ea',
];

// mulberry32: a small seeded generator, so the seeds never change.
let a = 0x6f6f62;
const rand = () => {
  a = (a + 0x6d2b79f5) | 0;
  let t = Math.imul(a ^ (a >>> 15), 1 | a);
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
};
const hex2 = (n) => n.toString(16).padStart(2, '0');
const seeds = [...edge];
// the hue wheel at full and half chroma, then random colours (some dull, some bright)
for (let h = 0; h < 360; h += 15) {
  for (const [r, g, b] of [[1, 0, 0], [0.5, 0.2, 0.2]]) {
    const k = h / 60, x = 1 - Math.abs((k % 2) - 1);
    const [R, G, B] = [[1, x, 0], [x, 1, 0], [0, 1, x], [0, x, 1], [x, 0, 1], [1, 0, x]][Math.floor(k) % 6];
    const m = r === 1 ? 0 : 0.35;
    seeds.push('#' + [R, G, B].map((c) => hex2(Math.round((m + c * (1 - m)) * 255))).join(''));
  }
}
while (seeds.length < 400) {
  const r = Math.floor(rand() * 256), g = Math.floor(rand() * 256), b = Math.floor(rand() * 256);
  seeds.push('#' + hex2(r) + hex2(g) + hex2(b));
}

const out = [];
for (const seed of [...new Set(seeds)]) {
  for (const tint of [true, false]) {
    const p = paletteFromSeed(seed, { tint });
    out.push({
      seed, tint,
      light: { accent: p.light.accent, accentText: p.light['accent-text'] },
      dark: { accent: p.dark.accent, accentText: p.dark['accent-text'] },
    });
  }
}
const file = process.argv[2] ?? join(dirname(fileURLToPath(import.meta.url)), 'derived_vectors.json');
writeFileSync(file, JSON.stringify(out, null, 0).replace(/\},\{"seed"/g, '},\n{"seed"') + '\n');
console.log(`${out.length} vectors -> ${file}`);
