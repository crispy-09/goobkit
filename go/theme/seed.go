package theme

import (
	"fmt"
	"image"
)

// seedMaxSide is the longest side, in pixels, SeedFromImage scales a picture
// down to before looking for its seed colour.
const seedMaxSide = 128

// SeedFromPixels finds the seed colour of a picture the way Material Color
// Utilities' sourceColorFromImage does: pixels that are not fully opaque are
// skipped, the rest are quantised to at most 128 colours (Wu, then WSMeans)
// and the colours are scored for how common and how colourful they are. The
// pixels are 0xAARRGGBB values in any order (row by row, as an image).
//
// It returns the best colour as lower-case "#rrggbb". ok is false when the
// picture has no opaque pixels or nothing in it is colourful enough (where
// Material Color Utilities would fall back to Google blue).
//
// This is an exact port of the JavaScript in ui/src/lib/mcu (with its fixed
// random seed), so the same pixels give the same seed in Go and in
// JavaScript. The JavaScript's Math.pow comes from the platform's C library
// and its Math.cos and Math.atan2 from V8's fdlibm compiled for the
// platform; this port matches V8 on Apple Silicon (correctly rounded pow,
// fdlibm with fused multiply-adds) bit for bit except for rare last-bit
// differences in pow, which can only change the result when two candidate
// colours are tied to within that last bit.
func SeedFromPixels(argb []uint32) (seed string, ok bool) {
	pixels := make([]uint32, 0, len(argb))
	for _, p := range argb {
		if p>>24 < 255 {
			continue
		}
		pixels = append(pixels, p)
	}
	if len(pixels) == 0 {
		return "", false
	}
	ranked := scoreColors(quantizeCelebi(pixels, 128), 1)
	if len(ranked) == 0 {
		return "", false
	}
	return fmt.Sprintf("#%06x", ranked[0]&0xFFFFFF), true
}

// SeedFromImage finds the seed colour of img with SeedFromPixels, after
// scaling it down so that its longer side is at most 128 pixels.
//
// The scaling is an area average (box filter) of premultiplied 8-bit RGBA in
// integer arithmetic, so it is deterministic. The JavaScript seedFromImage
// scales with a canvas instead, whose resampling differs slightly between
// browsers, so Go and JavaScript give the same seed for the same picture
// only when they are fed the same pixels; a few pixels differing can,
// rarely, change the result. The quantise and score steps themselves are
// identical (see SeedFromPixels).
func SeedFromImage(img image.Image) (string, bool) {
	return SeedFromPixels(scaledARGB(img, seedMaxSide))
}

// pixelReader returns a function giving the premultiplied 8-bit RGBA of the
// pixel at (x, y), using concrete types for the common image kinds so that
// reading a large picture does not allocate per pixel. Every path gives
// the same values as img.At(x, y).RGBA() >> 8.
func pixelReader(img image.Image) func(x, y int) (r, g, b, a uint32) {
	switch m := img.(type) {
	case *image.RGBA:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			i := m.PixOffset(x, y)
			s := m.Pix[i : i+4 : i+4]
			return uint32(s[0]), uint32(s[1]), uint32(s[2]), uint32(s[3])
		}
	case *image.NRGBA:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			r, g, b, a := m.NRGBAAt(x, y).RGBA()
			return r >> 8, g >> 8, b >> 8, a >> 8
		}
	case *image.YCbCr:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			r, g, b, a := m.YCbCrAt(x, y).RGBA()
			return r >> 8, g >> 8, b >> 8, a >> 8
		}
	case *image.Gray:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			v := uint32(m.GrayAt(x, y).Y)
			return v, v, v, 255
		}
	default:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			r, g, b, a := img.At(x, y).RGBA()
			return r >> 8, g >> 8, b >> 8, a >> 8
		}
	}
}

// scaledARGB returns img's pixels as 0xAARRGGBB, row by row, area-averaged
// down so that the longer side is at most maxSide.
func scaledARGB(img image.Image, maxSide int) []uint32 {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	at := pixelReader(img)
	longer := max(w, h)
	if longer <= maxSide {
		out := make([]uint32, 0, w*h)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				out = append(out, toARGB(at(x, y)))
			}
		}
		return out
	}
	dw := max(1, (w*maxSide+longer/2)/longer)
	dh := max(1, (h*maxSide+longer/2)/longer)

	// Destination pixel X covers source columns [X*w/dw, (X+1)*w/dw). In
	// units of 1/dw of a source pixel the overlaps are integers: source
	// column i spans [i*dw, (i+1)*dw), destination X spans [X*w, (X+1)*w),
	// and since dw <= w a source column overlaps at most two destination
	// columns. Rows likewise. Every destination pixel then weighs a total
	// of w*h, and all the sums are exact.
	type split struct {
		first    int    // first destination index the source pixel falls in
		w0, w1   uint64 // its overlap with first and with first+1
		spansTwo bool
	}
	splits := func(n, dn int) []split {
		s := make([]split, n)
		for i := range s {
			start, end := i*dn, (i+1)*dn
			d := start / n
			boundary := (d + 1) * n
			if end <= boundary {
				s[i] = split{first: d, w0: uint64(dn)}
			} else {
				s[i] = split{first: d, w0: uint64(boundary - start), w1: uint64(end - boundary), spansTwo: true}
			}
		}
		return s
	}
	xs := splits(w, dw)
	ys := splits(h, dh)

	row := make([]uint64, dw*4)        // one source row, averaged horizontally
	acc := make([]uint64, (dh+1)*dw*4) // destination sums (one spare row)
	for sy := 0; sy < h; sy++ {
		clear(row)
		for sx := 0; sx < w; sx++ {
			r, g, b, a := at(bounds.Min.X+sx, bounds.Min.Y+sy)
			sp := xs[sx]
			o := sp.first * 4
			row[o] += uint64(r) * sp.w0
			row[o+1] += uint64(g) * sp.w0
			row[o+2] += uint64(b) * sp.w0
			row[o+3] += uint64(a) * sp.w0
			if sp.spansTwo {
				row[o+4] += uint64(r) * sp.w1
				row[o+5] += uint64(g) * sp.w1
				row[o+6] += uint64(b) * sp.w1
				row[o+7] += uint64(a) * sp.w1
			}
		}
		sp := ys[sy]
		o := sp.first * dw * 4
		for i, v := range row {
			acc[o+i] += v * sp.w0
		}
		if sp.spansTwo {
			o += dw * 4
			for i, v := range row {
				acc[o+i] += v * sp.w1
			}
		}
	}

	total := uint64(w) * uint64(h)
	out := make([]uint32, dw*dh)
	for i := range out {
		s := acc[i*4 : i*4+4]
		r := uint32((s[0] + total/2) / total)
		g := uint32((s[1] + total/2) / total)
		b := uint32((s[2] + total/2) / total)
		a := uint32((s[3] + total/2) / total)
		out[i] = toARGB(r, g, b, a)
	}
	return out
}

// toARGB packs premultiplied 8-bit RGBA as straight 0xAARRGGBB.
func toARGB(r, g, b, a uint32) uint32 {
	if a != 255 && a != 0 {
		r = min(255, (r*255+a/2)/a)
		g = min(255, (g*255+a/2)/a)
		b = min(255, (b*255+a/2)/a)
	}
	return a<<24 | r<<16 | g<<8 | b
}
