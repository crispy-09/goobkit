// Reference for seed_test.go: runs the vendored JavaScript Material Color
// Utilities on fixtures the Go test generates.
//
// stdin:  {"fixtures": [[argb, ...], ...], "colors": [argb, ...]}
// stdout: {"seeds": ["#rrggbb" or "", ...],
//          "quantized": [[[argb, count], ...], ...],
//          "hct": [["<hue float64 bits>", "<chroma float64 bits>"], ...],
//          "lab": [["<L bits>", "<a bits>", "<b bits>"], ...],
//          "viewing": {"<name>": "<float64 bits>", ...}}
// A seed is "" when MCU would use its fallback colour (nothing colourful
// enough) or there are no opaque pixels. Float64 values are hex bit patterns
// so the comparison is exact.

import { readFileSync } from 'node:fs';
import { QuantizerCelebi } from '../../../ui/src/lib/mcu/quantize/quantizer_celebi.js';
import { Score } from '../../../ui/src/lib/mcu/score/score.js';
import { Hct } from '../../../ui/src/lib/mcu/hct/hct.js';
import { ViewingConditions } from '../../../ui/src/lib/mcu/hct/viewing_conditions.js';
import { labFromArgb } from '../../../ui/src/lib/mcu/utils/color_utils.js';

const view = new DataView(new ArrayBuffer(8));
const bits = (x) => {
  view.setFloat64(0, x);
  return view.getBigUint64(0).toString(16).padStart(16, '0');
};

const input = JSON.parse(readFileSync(0, 'utf8'));
const FALLBACK = -1; // never a real ARGB result

const seeds = [];
const quantized = [];
for (const fixture of input.fixtures ?? []) {
  // As sourceColorFromImage: only fully opaque pixels.
  const pixels = fixture.filter((p) => (p >>> 24) === 255);
  if (pixels.length === 0) {
    seeds.push('');
    quantized.push([]);
    continue;
  }
  const result = QuantizerCelebi.quantize(pixels, 128);
  quantized.push([...result.entries()].map(([argb, count]) => [argb >>> 0, count]));
  const ranked = Score.score(result, { desired: 1, fallbackColorARGB: FALLBACK, filter: true });
  const top = ranked[0];
  seeds.push(top === FALLBACK ? '' : '#' + ((top >>> 0) & 0xffffff).toString(16).padStart(6, '0'));
}

const hct = (input.colors ?? []).map((argb) => {
  const h = Hct.fromInt(argb);
  return [bits(h.hue), bits(h.chroma)];
});
const lab = (input.colors ?? []).map((argb) => labFromArgb(argb).map(bits));

const vc = ViewingConditions.DEFAULT;
const viewing = {
  aw: bits(vc.aw), nbb: bits(vc.nbb), ncb: bits(vc.ncb), c: bits(vc.c), nc: bits(vc.nc),
  fl: bits(vc.fl), z: bits(vc.z),
  rgbD0: bits(vc.rgbD[0]), rgbD1: bits(vc.rgbD[1]), rgbD2: bits(vc.rgbD[2]),
  alphaK: bits(Math.pow(1.64 - Math.pow(0.29, vc.n), 0.73)),
};

process.stdout.write(JSON.stringify({ seeds, quantized, hct, lab, viewing }));
