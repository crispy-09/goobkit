// Picture → seed colour, as Material does it: scale down, quantise to 128 colours (Wu, then k-means), score by how
// much of the picture each hue covers and how colourful it is. The same steps as go/theme's SeedFromImage.
import { QuantizerCelebi } from './mcu/quantize/quantizer_celebi.js'
import { Score } from './mcu/score/score.js'

/**
 * The seed of a list of ARGB pixels (numbers), or null when nothing in them is colourful enough to be one
 * (a grey or black-and-white picture). Pixels that aren't fully opaque are skipped.
 */
export function seedFromPixels(argb) {
  const opaque = []
  for (const p of argb) if (p >>> 24 === 255) opaque.push(p >>> 0)
  if (opaque.length === 0) return null
  const quantized = QuantizerCelebi.quantize(opaque, 128)
  const [best] = Score.score(quantized, { desired: 1, fallbackColorARGB: 0, filter: true })
  if (!best) return null
  return '#' + (best & 0xffffff).toString(16).padStart(6, '0')
}

const MAX = 128

/**
 * The seed colour of a picture: an image URL, an <img>, an ImageBitmap or a canvas. Resolves to "#rrggbb", or null
 * when the picture has no colour to speak of or can't be read (another origin without CORS taints the canvas).
 */
export async function seedFromImage(source) {
  let img = source
  if (typeof source === 'string') {
    img = new Image()
    img.crossOrigin = 'anonymous'
    img.decoding = 'async'
    img.src = source
    try {
      await img.decode()
    } catch {
      return null
    }
  }
  const w = img.naturalWidth || img.videoWidth || img.width
  const h = img.naturalHeight || img.videoHeight || img.height
  if (!w || !h) return null
  const scale = Math.min(1, MAX / Math.max(w, h))
  const cw = Math.max(1, Math.round(w * scale))
  const ch = Math.max(1, Math.round(h * scale))
  const canvas = typeof OffscreenCanvas !== 'undefined' ? new OffscreenCanvas(cw, ch) : Object.assign(document.createElement('canvas'), { width: cw, height: ch })
  const ctx = canvas.getContext('2d', { willReadFrequently: true })
  ctx.imageSmoothingQuality = 'high'
  ctx.drawImage(img, 0, 0, cw, ch)
  let data
  try {
    data = ctx.getImageData(0, 0, cw, ch).data
  } catch {
    return null // a canvas tainted by a picture from another origin
  }
  const px = new Array(cw * ch)
  for (let i = 0, j = 0; i < data.length; i += 4, j++) px[j] = ((data[i + 3] << 24) | (data[i] << 16) | (data[i + 1] << 8) | data[i + 2]) >>> 0
  return seedFromPixels(px)
}
