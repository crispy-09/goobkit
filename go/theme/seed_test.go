package theme

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"os/exec"
	"strconv"
	"testing"
)

// ---------------------------------------------------------------------------
// Fixtures: pictures generated in code, as ARGB pixels.

type seedFixture struct {
	name string
	argb []uint32
	// wantNone: the picture has nothing colourful (ok must be false).
	wantNone bool
}

const fixtureSide = 128

func solid(c uint32, n int) []uint32 {
	p := make([]uint32, n)
	for i := range p {
		p[i] = 0xFF000000 | c
	}
	return p
}

// split fills the first frac of the picture (row by row) with a, the rest
// with b.
func split(a, b uint32, frac float64) []uint32 {
	n := fixtureSide * fixtureSide
	p := make([]uint32, n)
	cut := int(float64(n) * frac)
	for i := range p {
		if i < cut {
			p[i] = 0xFF000000 | a
		} else {
			p[i] = 0xFF000000 | b
		}
	}
	return p
}

func rgb(r, g, b float64) uint32 {
	cl := func(v float64) uint32 { return uint32(math.Max(0, math.Min(255, math.Round(v)))) }
	return 0xFF000000 | cl(r)<<16 | cl(g)<<8 | cl(b)
}

// hsv converts h in [0,360), s and v in [0,1] to ARGB.
func hsv(h, s, v float64) uint32 {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return rgb((r+m)*255, (g+m)*255, (b+m)*255)
}

func picture(f func(x, y int) uint32) []uint32 {
	p := make([]uint32, 0, fixtureSide*fixtureSide)
	for y := 0; y < fixtureSide; y++ {
		for x := 0; x < fixtureSide; x++ {
			p = append(p, f(x, y))
		}
	}
	return p
}

func seedFixtures() []seedFixture {
	n := fixtureSide * fixtureSide
	var fs []seedFixture
	add := func(name string, p []uint32, none bool) { fs = append(fs, seedFixture{name, p, none}) }

	for _, c := range []uint32{0xFF0000, 0x00FF00, 0x0000FF, 0xFF8800, 0x8A2BE2, 0x008080, 0xFFFF00, 0xFFD700, 0xE91E63, 0x3F51B5, 0x795548, 0x4285F4, 0x6750A4, 0x2E7D32} {
		add(fmt.Sprintf("solid %06x", c), solid(c, n), false)
	}
	add("1 pixel", solid(0x00BCD4, 1), false)
	add("3 pixels", []uint32{0xFFFF0000, 0xFF00FF00, 0xFF0000FF}, false)

	add("split blue/orange 70/30", split(0x1565C0, 0xFF9800, 0.7), false)
	add("split red/green 70/30", split(0xD32F2F, 0x388E3C, 0.7), false)
	add("split grey/teal 70/30", split(0x9E9E9E, 0x009688, 0.7), false)
	add("split yellow/purple 70/30", split(0xFFEB3B, 0x7B1FA2, 0.7), false)
	add("split white/pink 70/30", split(0xFFFFFF, 0xF48FB1, 0.7), false)
	add("split navy/sand 30/70", split(0x1A237E, 0xD7CCC8, 0.3), false)

	add("gradient hue sweep", picture(func(x, y int) uint32 { return hsv(float64(x)*360/fixtureSide, 0.9, 0.9) }), false)
	add("gradient red to blue", picture(func(x, y int) uint32 {
		t := float64(x) / (fixtureSide - 1)
		return rgb(255*(1-t), 0, 255*t)
	}), false)
	add("gradient black to orange", picture(func(x, y int) uint32 {
		t := float64(y) / (fixtureSide - 1)
		return rgb(255*t, 136*t, 0)
	}), false)
	add("gradient 2d", picture(func(x, y int) uint32 { return rgb(float64(x)*2, 128, float64(y)*2) }), false)
	add("gradient sky", picture(func(x, y int) uint32 {
		t := float64(y) / (fixtureSide - 1)
		return rgb(40+180*t, 90+130*t, 200+50*t)
	}), false)

	r := rand.New(rand.NewPCG(1, 2))
	for i, hue := range []float64{210, 25, 120, 300, 55} {
		add(fmt.Sprintf("noise dominant hue %v", hue), picture(func(x, y int) uint32 {
			if r.Float64() < 0.6 {
				return hsv(hue+r.NormFloat64()*8, 0.55+0.35*r.Float64(), 0.4+0.5*r.Float64())
			}
			return hsv(r.Float64()*360, r.Float64()*0.5, r.Float64())
		}), false)
		_ = i
	}
	add("noise uniform", picture(func(x, y int) uint32 { return 0xFF000000 | r.Uint32()&0xFFFFFF }), false)
	add("noise low chroma", picture(func(x, y int) uint32 {
		v := 100 + r.Float64()*60
		return rgb(v+r.Float64()*6, v+r.Float64()*6, v+r.Float64()*6)
	}), true)

	// A photo-like picture: soft blobs of colour over a gradient.
	type blob struct {
		x, y, rad float64
		c         [3]float64
	}
	var blobs []blob
	for range 7 {
		blobs = append(blobs, blob{r.Float64() * fixtureSide, r.Float64() * fixtureSide, 10 + r.Float64()*35,
			[3]float64{r.Float64() * 255, r.Float64() * 255, r.Float64() * 255}})
	}
	add("blobs", picture(func(x, y int) uint32 {
		c := [3]float64{30 + float64(y), 40 + float64(y)/2, 60}
		for _, b := range blobs {
			d := math.Hypot(float64(x)-b.x, float64(y)-b.y)
			w := math.Exp(-d * d / (2 * b.rad * b.rad))
			for k := range c {
				c[k] = c[k]*(1-w) + b.c[k]*w
			}
		}
		return rgb(c[0]+r.NormFloat64()*3, c[1]+r.NormFloat64()*3, c[2]+r.NormFloat64()*3)
	}), false)

	add("grey", solid(0x808080, n), true)
	add("black", solid(0x000000, n), true)
	add("white", solid(0xFFFFFF, n), true)
	add("grey ramp", picture(func(x, y int) uint32 { v := float64(x+y) / 2 * 255 / 127; return rgb(v, v, v) }), true)
	add("transparent", make([]uint32, n), true)
	add("semi-transparent red over opaque blue", picture(func(x, y int) uint32 {
		if x < 96 {
			return 0x80FF0000
		}
		return 0xFF1E88E5
	}), false)
	add("yellow", solid(0xFFEB3B, n), false)
	add("yellow mustard noise", picture(func(x, y int) uint32 {
		return rgb(220+r.Float64()*30, 180+r.Float64()*40, 20+r.Float64()*40)
	}), false)

	big := make([]uint32, 400*300)
	for i := range big {
		x, y := i%400, i/400
		big[i] = hsv(float64(x)*0.3+float64(y)*0.2+r.NormFloat64()*10, 0.3+0.6*float64(y)/300, 0.3+0.7*float64(x)/400)
	}
	add("400x300 field", big, false)
	return fs
}

// ---------------------------------------------------------------------------
// Running the JavaScript.

type jsReference struct {
	Seeds     []string          `json:"seeds"`
	Quantized [][][2]int64      `json:"quantized"`
	Hct       [][2]string       `json:"hct"`
	Lab       [][3]string       `json:"lab"`
	Viewing   map[string]string `json:"viewing"`
}

func runJS(t *testing.T, fixtures [][]uint32, colors []uint32) *jsReference {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not on PATH; skipping the comparison with the JavaScript")
	}
	in, err := json.Marshal(map[string]any{"fixtures": fixtures, "colors": colors})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "testdata/seed_js.mjs")
	cmd.Stdin = bytes.NewReader(in)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("node testdata/seed_js.mjs: %v\n%s", err, stderr.String())
	}
	var ref jsReference
	if err := json.Unmarshal(out, &ref); err != nil {
		t.Fatal(err)
	}
	return &ref
}

func bitsFloat(t *testing.T, s string) float64 {
	t.Helper()
	u, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		t.Fatal(err)
	}
	return math.Float64frombits(u)
}

func TestSeedFromPixelsMatchesJS(t *testing.T) {
	fixtures := seedFixtures()
	pixels := make([][]uint32, len(fixtures))
	for i, f := range fixtures {
		pixels[i] = f.argb
	}
	ref := runJS(t, pixels, nil)
	if len(ref.Seeds) != len(fixtures) {
		t.Fatalf("JavaScript returned %d seeds for %d fixtures", len(ref.Seeds), len(fixtures))
	}
	matched := 0
	for i, f := range fixtures {
		seed, ok := SeedFromPixels(f.argb)
		want := ref.Seeds[i]
		if ok != (want != "") || seed != want {
			t.Errorf("%s: Go %q (ok=%v), JavaScript %q", f.name, seed, ok, want)
		} else {
			matched++
		}
		if f.wantNone && ok {
			t.Errorf("%s: got seed %s, want none", f.name, seed)
		}
		if !f.wantNone && !ok {
			t.Errorf("%s: got no seed", f.name)
		}

		// The quantiser output too, entry for entry and in order.
		var opaque []uint32
		for _, p := range f.argb {
			if p>>24 == 255 {
				opaque = append(opaque, p)
			}
		}
		if len(opaque) == 0 {
			continue
		}
		got := quantizeCelebi(opaque, 128)
		wantQ := ref.Quantized[i]
		same := len(got) == len(wantQ)
		for j := 0; same && j < len(got); j++ {
			same = int64(got[j].argb) == wantQ[j][0] && int64(got[j].count) == wantQ[j][1]
		}
		if !same {
			t.Errorf("%s: quantised colours differ: Go %d entries, JavaScript %d", f.name, len(got), len(wantQ))
		}
	}
	t.Logf("%d of %d fixtures give exactly the JavaScript's seed", matched, len(fixtures))
}

func TestCam16MatchesJS(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	colors := []uint32{0xFF000000, 0xFFFFFFFF, 0xFF808080, 0xFFFF0000, 0xFF00FF00, 0xFF0000FF}
	for range 5000 {
		colors = append(colors, 0xFF000000|r.Uint32()&0xFFFFFF)
	}
	ref := runJS(t, nil, colors)

	vc := map[string]float64{
		"aw": vcAw, "nbb": vcNbb, "ncb": vcNcb, "c": vcC, "nc": vcNc, "fl": vcFl, "z": vcZ,
		"rgbD0": vcRgbD[0], "rgbD1": vcRgbD[1], "rgbD2": vcRgbD[2], "alphaK": vcAlphaK,
	}
	for name, v := range vc {
		if want := bitsFloat(t, ref.Viewing[name]); v != want {
			t.Errorf("viewing conditions %s: Go %v, JavaScript %v", name, v, want)
		}
	}

	hueBad, chromaBad, labBad := 0, 0, 0
	for i, c := range colors {
		hue, chroma := cam16HueChroma(c)
		if hue != bitsFloat(t, ref.Hct[i][0]) {
			hueBad++
		}
		if chroma != bitsFloat(t, ref.Hct[i][1]) {
			chromaBad++
		}
		lab := labFromArgb(c)
		for k := range 3 {
			if lab[k] != bitsFloat(t, ref.Lab[i][k]) {
				labBad++
				break
			}
		}
	}
	// Math.pow is the platform C library's, which is not always correctly
	// rounded, so a last-bit difference now and then is expected; anything
	// more than that is a porting error.
	limit := len(colors) / 100
	t.Logf("%d colours: hue differs in %d, chroma in %d, L*a*b* in %d (last bit)", len(colors), hueBad, chromaBad, labBad)
	if hueBad > limit || chromaBad > limit || labBad > limit {
		t.Errorf("too many differences from the JavaScript")
	}
}

// Values printed by the JavaScript's Hct.fromInt (hue, chroma as float64 bits).
var hctReference = []struct {
	argb        uint32
	hue, chroma uint64
}{
	{0xFFFF0000, 0x403B6881714D807C, 0x405C56E7A08700C9}, // hue 27.408225137158738 chroma 113.35788739379781
	{0xFF00FF00, 0x4061C47A01F30858, 0x405B1A3E6E7B0160}, // hue 142.13989350764564 chroma 108.41006052028888
	{0xFF0000FF, 0x4071AC9C622C19E8, 0x4055CEC3AF6D190B}, // hue 282.78817956187277 chroma 87.23069368032536
	{0xFFFFFF00, 0x405BC345DEFF62CE, 0x4052E09B71FA1E40}, // hue 111.05113959255252 chroma 75.50948762345888
	{0xFF4285F4, 0x40709FAB9A77825A, 0x404F22723CFDA239}, // hue 265.97939535792614 chroma 62.26911127457101
	{0xFF6750A4, 0x4072AFB22A21970E, 0x4047EDA2A8005456}, // hue 298.980997210704 chroma 47.8565263749703
	{0xFF808080, 0x406A2FCD6B47E5C6, 0x3FFE561AC2CEA006}, // hue 209.49382556955806 chroma 1.8960216149953353
	{0xFF000000, 0x0000000000000000, 0x0000000000000000}, // hue 0 chroma 0
	{0xFFFFFFFF, 0x406A2FBE21CB62F1, 0x4006F3C8BA96EFE2}, // hue 209.49195947383808 chroma 2.8690352036773996
	{0xFFE91E63, 0x4020B3AA4FECBF1C, 0x40573AA7EF07FC00}, // hue 8.350908754014704 chroma 92.91649986057018
}

func TestCam16Reference(t *testing.T) {
	for _, h := range hctReference {
		hue, chroma := cam16HueChroma(h.argb)
		if math.Float64bits(hue) != h.hue || math.Float64bits(chroma) != h.chroma {
			t.Errorf("%08x: hue %v chroma %v, want %v %v", h.argb, hue, chroma,
				math.Float64frombits(h.hue), math.Float64frombits(h.chroma))
		}
	}
}

func TestJSRound(t *testing.T) {
	for _, c := range []struct{ in, want float64 }{
		{0.5, 1}, {1.5, 2}, {2.5, 3}, {-0.5, 0}, {-1.5, -1}, {-2.5, -2}, {2.4999, 2}, {-2.6, -3}, {0.49999999999999994, 0},
	} {
		if got := jsRound(c.in); got != c.want {
			t.Errorf("jsRound(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestWsmeansRandom(t *testing.T) {
	// First values of the JavaScript generator:
	// let s = 0x42688; s = (Math.imul(s, 1103515245) + 12345) & 0x7fffffff; ...
	r := wsmeansRandom{state: 0x42688}
	want := []int32{447875105, 1187886150, 111625735}
	for i, w := range want {
		r.next()
		if r.state != w {
			t.Fatalf("step %d: state %d, want %d", i, r.state, w)
		}
	}
}

// ---------------------------------------------------------------------------
// SeedFromImage.

func testImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := hsv(200+40*float64(x)/float64(w), 0.3+0.6*float64(y)/float64(h), 0.4+0.5*float64(x)/float64(w))
			img.SetRGBA(x, y, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
		}
	}
	return img
}

func TestSeedFromImage(t *testing.T) {
	// A solid picture stays solid when scaled, whatever its size and type.
	for _, size := range []image.Point{{128, 128}, {4000, 3000}, {333, 1001}, {1, 1}} {
		img := image.NewNRGBA(image.Rect(10, 20, 10+size.X, 20+size.Y))
		for i := 0; i < len(img.Pix); i += 4 {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = 0xE9, 0x1E, 0x63, 0xFF
		}
		px := scaledARGB(img, seedMaxSide)
		if max(size.X, size.Y) > seedMaxSide {
			wantW := (size.X*seedMaxSide + max(size.X, size.Y)/2) / max(size.X, size.Y)
			wantH := (size.Y*seedMaxSide + max(size.X, size.Y)/2) / max(size.X, size.Y)
			if len(px) != wantW*wantH {
				t.Errorf("%v: %d pixels, want %dx%d", size, len(px), wantW, wantH)
			}
		}
		for _, p := range px {
			if p != 0xFFE91E63 {
				t.Fatalf("%v: pixel %08x, want ffe91e63", size, p)
			}
		}
		seed, ok := SeedFromImage(img)
		want, _ := SeedFromPixels([]uint32{0xFFE91E63})
		if !ok || seed != want {
			t.Errorf("%v: seed %q %v, want %q", size, seed, ok, want)
		}
	}

	// A 128x128 picture is used as it is.
	img := testImage(128, 128)
	px := scaledARGB(img, seedMaxSide)
	var direct []uint32
	for y := 0; y < 128; y++ {
		for x := 0; x < 128; x++ {
			c := img.RGBAAt(x, y)
			direct = append(direct, 0xFF000000|uint32(c.R)<<16|uint32(c.G)<<8|uint32(c.B))
		}
	}
	if !slicesEqual(px, direct) {
		t.Error("128x128 picture was changed by scaling")
	}

	// Scaling averages: two columns of black and white become grey.
	bw := image.NewGray(image.Rect(0, 0, 256, 2))
	for x := 0; x < 256; x++ {
		v := uint8(0)
		if x%2 == 1 {
			v = 255
		}
		bw.SetGray(x, 0, color.Gray{v})
		bw.SetGray(x, 1, color.Gray{v})
	}
	for _, p := range scaledARGB(bw, seedMaxSide) {
		if p != 0xFF808080 {
			t.Fatalf("averaged pixel %08x, want ff808080", p)
		}
	}

	// Same answer every time.
	big := testImage(4000, 3000)
	a, okA := SeedFromImage(big)
	b, okB := SeedFromImage(big)
	if a != b || okA != okB || !okA {
		t.Errorf("SeedFromImage not deterministic or found nothing: %q %v, %q %v", a, okA, b, okB)
	}
}

func slicesEqual(a, b []uint32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func BenchmarkSeedFromImage128(b *testing.B) {
	img := testImage(128, 128)
	for b.Loop() {
		SeedFromImage(img)
	}
}

func BenchmarkSeedFromImage4000x3000(b *testing.B) {
	img := testImage(4000, 3000)
	for b.Loop() {
		SeedFromImage(img)
	}
}
