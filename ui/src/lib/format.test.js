import { test } from 'node:test'
import assert from 'node:assert/strict'
import { formatTime, snap, formatShortcut } from './format.js'
import { place } from './position.js'

test('formatTime', () => {
  assert.equal(formatTime(0), '0:00')
  assert.equal(formatTime(75.9), '1:15')
  assert.equal(formatTime(3725), '1:02:05')
  assert.equal(formatTime(-3), '0:00')
  assert.equal(formatTime(NaN), '0:00')
})

test('snap clamps and snaps to the step grid', () => {
  assert.equal(snap(12, 0, 10, 1), 10)
  assert.equal(snap(-1, 0, 10, 1), 0)
  assert.equal(snap(0.1 + 0.2, 0, 1, 0.1), 0.3)
  assert.equal(snap(7, 1, 10, 3), 7)
  assert.equal(snap(8.6, 1, 10, 3), 10)
  assert.equal(snap(10, 1, 11, 3), 10)
  assert.equal(snap(11, 1, 11, 3), 10) // 11 is off the grid 1,4,7,10 and above it rounds back down
})

test('formatShortcut', () => {
  assert.equal(formatShortcut('Mod+Shift+F', 'mac'), '⇧⌘F')
  assert.equal(formatShortcut('Mod+Shift+F', 'other'), 'Ctrl+Shift+F')
  assert.equal(formatShortcut('Mod+,', 'mac'), '⌘,')
  assert.equal(formatShortcut('', 'mac'), '')
})

test('place keeps a box inside the viewport', () => {
  const vp = { vw: 400, vh: 300 }
  // context menu near the bottom-right corner opens left and moves up
  assert.deepEqual(place({ x: 390, y: 290 }, 100, 80, vp), { x: 290, y: 214 })
  // picker below its anchor
  const r = { left: 10, top: 10, right: 110, bottom: 40, width: 100, height: 30 }
  assert.deepEqual(place(r, 100, 50, vp), { x: 10, y: 44 })
  // flips above when there is no room below
  const low = { left: 10, top: 250, right: 110, bottom: 280, width: 100, height: 30 }
  assert.deepEqual(place(low, 100, 50, vp), { x: 10, y: 196 })
})
