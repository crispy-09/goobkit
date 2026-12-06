# Vendored: Material Color Utilities (subset)

From `@material/material-color-utilities` 0.4.0 (Apache-2.0, see `LICENSE`; each file keeps its licence header): HCT and CAM16 (`hct/`, `utils/`), the image quantisers (`quantize/`) and `score/`. Vendored rather than depended on, so an app that uses `@goobkit/ui` through a `file:` link needs no extra package of its own, and so only these files are shipped.

One change: `quantize/quantizer_wsmeans.js` uses a fixed-seed generator (an LCG, seed `0x42688`) instead of `Math.random`, so the same picture always gives the same seed colour, in every app and in the Go port (`go/theme`). Source maps were dropped.
