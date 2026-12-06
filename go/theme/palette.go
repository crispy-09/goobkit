// Ported from ui/src/lib/palette.js (paletteFromSeed: the accent and accent text for light and dark, with or
// without the tint) and from the parts of Material Color Utilities 0.4.0 it uses (Copyright 2021 Google LLC,
// Apache-2.0; hct/hct_solver.js, hct/hct.js, utils/color_utils.js, utils/math_utils.js, vendored in
// ui/src/lib/mcu), for contracts/theme.md, "Apps that can't run the palette code".
//
// The aim is the same hex values as the JavaScript for every seed, so the arithmetic follows the same rules as
// mcu_cam16.go (read its header): every product that feeds a sum is wrapped in float64(...) so Go can't fuse it,
// constants that JavaScript divides at run time are divided at run time here (jsDouble), and pow, sin, cos and
// atan2 are the JavaScript engine's (jsPow, jsSin, jsCos, jsAtan2). palette_test.go compares the result with
// vectors made by the JavaScript (testdata/derived_vectors.json, made by testdata/derived_js.mjs).

package theme

import (
	"fmt"
	"math"
	"strconv"
)

// ---------------------------------------------------------------------------
// fdlibm sin (V8's Math.sin), next to jsCos in mcu_cam16.go.

func jsSin(x float64) float64 {
	ix := highWord(x) & 0x7FFFFFFF
	if ix <= 0x3FE921FB {
		return kernelSin(x, 0, 0)
	}
	if ix >= 0x7FF00000 {
		return x - x
	}
	n, y0, y1 := remPio2(x)
	switch n & 3 {
	case 0:
		return kernelSin(y0, y1, 1)
	case 1:
		return kernelCos(y0, y1)
	case 2:
		return -kernelSin(y0, y1, 1)
	default:
		return -kernelCos(y0, y1)
	}
}

// ---------------------------------------------------------------------------
// HCT (hct/hct.js, hct/hct_solver.js).

type hct struct{ hue, chroma, tone float64 }

func lstarFromArgb(argb uint32) float64 {
	r, g, b := linearized(argb>>16), linearized(argb>>8), linearized(argb)
	y := float64(0.2126*r) + float64(0.7152*g) + float64(0.0722*b)
	return float64(116.0*labF(y/100.0)) - 16.0
}

func hctFromInt(argb uint32) hct {
	h, c := cam16HueChroma(argb)
	return hct{h, c, lstarFromArgb(argb)}
}

func yFromLstar(lstar float64) float64 { return float64(100.0 * labInvf((lstar+16.0)/116.0)) }

func argbFromLstar(lstar float64) uint32 {
	c := delinearized(yFromLstar(lstar))
	return argbFromRGB(c, c, c)
}

func argbFromLinrgb(l [3]float64) uint32 {
	return argbFromRGB(delinearized(l[0]), delinearized(l[1]), delinearized(l[2]))
}

func matrixMultiply(row [3]float64, m *[3][3]float64) [3]float64 {
	return [3]float64{
		float64(row[0]*m[0][0]) + float64(row[1]*m[0][1]) + float64(row[2]*m[0][2]),
		float64(row[0]*m[1][0]) + float64(row[1]*m[1][1]) + float64(row[2]*m[1][2]),
		float64(row[0]*m[2][0]) + float64(row[1]*m[2][1]) + float64(row[2]*m[2][2]),
	}
}

var (
	scaledDiscountFromLinrgb = [3][3]float64{
		{0.001200833568784504, 0.002389694492170889, 0.0002795742885861124},
		{0.0005891086651375999, 0.0029785502573438758, 0.0003270666104008398},
		{0.00010146692491640572, 0.0005364214359186694, 0.0032979401770712076},
	}
	linrgbFromScaledDiscount = [3][3]float64{
		{1373.2198709594231, -1100.4251190754821, -7.278681089101213},
		{-271.815969077903, 559.6580465940733, -32.46047482791194},
		{1.9622899599665666, -57.173814538844006, 308.7233197812385},
	}
	yFromLinrgb = [3]float64{0.2126, 0.7152, 0.0722}
)

var criticalPlanes = [255]float64{
	0.015176349177441876, 0.045529047532325624, 0.07588174588720938, 0.10623444424209313,
	0.13658714259697685, 0.16693984095186062, 0.19729253930674434, 0.2276452376616281,
	0.2579979360165119, 0.28835063437139563, 0.3188300904430532, 0.350925934958123,
	0.3848314933096426, 0.42057480301049466, 0.458183274052838, 0.4976837250274023,
	0.5391024159806381, 0.5824650784040898, 0.6277969426914107, 0.6751227633498623,
	0.7244668422128921, 0.775853049866786, 0.829304845476233, 0.8848452951698498,
	0.942497089126609, 1.0022825574869039, 1.0642236851973577, 1.1283421258858297,
	1.1946592148522128, 1.2631959812511864, 1.3339731595349034, 1.407011200216447,
	1.4823302800086415, 1.5599503113873272, 1.6398909516233677, 1.7221716113234105,
	1.8068114625156377, 1.8938294463134073, 1.9832442801866852, 2.075074464868551,
	2.1693382909216234, 2.2660538449872063, 2.36523901573795, 2.4669114995532007,
	2.5710888059345764, 2.6777882626779785, 2.7870270208169257, 2.898822059350997,
	3.0131901897720907, 3.1301480604002863, 3.2497121605402226, 3.3718988244681087,
	3.4967242352587946, 3.624204428461639, 3.754355295633311, 3.887192587735158,
	4.022731918402185, 4.160988767090289, 4.301978482107941, 4.445716283538092,
	4.592217266055746, 4.741496401646282, 4.893568542229298, 5.048448422192488,
	5.20615066083972, 5.3666897647573375, 5.5300801301023865, 5.696336044816294,
	5.865471690767354, 6.037501145825082, 6.212438385869475, 6.390297286737924,
	6.571091626112461, 6.7548350853498045, 6.941541251256611, 7.131223617812143,
	7.323895587840543, 7.5195704746346665, 7.7182615035334345, 7.919981813454504,
	8.124744458384042, 8.332562408825165, 8.543448553206703, 8.757415699253682,
	8.974476575321063, 9.194643831691977, 9.417930041841839, 9.644347703669503,
	9.873909240696694, 10.106627003236781, 10.342513269534024, 10.58158024687427,
	10.8238400726681, 11.069304815507364, 11.317986476196008, 11.569896988756009,
	11.825048221409341, 12.083451977536606, 12.345119996613247, 12.610063955123938,
	12.878295467455942, 13.149826086772048, 13.42466730586372, 13.702830557985108,
	13.984327217668513, 14.269168601521828, 14.55736596900856, 14.848930523210871,
	15.143873411576273, 15.44220572664832, 15.743938506781891, 16.04908273684337,
	16.35764934889634, 16.66964922287304, 16.985093187232053, 17.30399201960269,
	17.62635644741625, 17.95219714852476, 18.281524751807332, 18.614349837764564,
	18.95068293910138, 19.290534541298456, 19.633915083172692, 19.98083495742689,
	20.331304511189067, 20.685334046541502, 21.042933821039977, 21.404114048223256,
	21.76888489811322, 22.137256497705877, 22.50923893145328, 22.884842241736916,
	23.264076429332462, 23.6469514538663, 24.033477234264016, 24.42366364919083,
	24.817520537484558, 25.21505769858089, 25.61628489293138, 26.021211842414342,
	26.429848230738664, 26.842203703840827, 27.258287870275353, 27.678110301598522,
	28.10168053274597, 28.529008062403893, 28.96010235337422, 29.39497283293396,
	29.83362889318845, 30.276079891419332, 30.722335150426627, 31.172403958865512,
	31.62629557157785, 32.08401920991837, 32.54558406207592, 33.010999283389665,
	33.4802739966603, 33.953417292456834, 34.430438229418264, 34.911345834551085,
	35.39614910352207, 35.88485700094671, 36.37747846067349, 36.87402238606382,
	37.37449765026789, 37.87891309649659, 38.38727753828926, 38.89959975977785,
	39.41588851594697, 39.93615253289054, 40.460400508064545, 40.98864111053629,
	41.520882981230194, 42.05713473317016, 42.597404951718396, 43.141702194811224,
	43.6900349931913, 44.24241185063697, 44.798841244188324, 45.35933162437017,
	45.92389141541209, 46.49252901546552, 47.065252796817916, 47.64207110610409,
	48.22299226451468, 48.808024568002054, 49.3971762874833, 49.9904556690408,
	50.587870934119984, 51.189430279724725, 51.79514187861014, 52.40501387947288,
	53.0190544071392, 53.637271562750364, 54.259673423945976, 54.88626804504493,
	55.517063457223934, 56.15206766869424, 56.79128866487574, 57.43473440856916,
	58.08241284012621, 58.734331877617365, 59.39049941699807, 60.05092333227251,
	60.715611475655585, 61.38457167773311, 62.057811747619894, 62.7353394731159,
	63.417162620860914, 64.10328893648692, 64.79372614476921, 65.48848194977529,
	66.18756403501224, 66.89098006357258, 67.59873767827808, 68.31084450182222,
	69.02730813691093, 69.74813616640164, 70.47333615344107, 71.20291564160104,
	71.93688215501312, 72.67524319850172, 73.41800625771542, 74.16517879925733,
	74.9167682708136, 75.67278210128072, 76.43322770089146, 77.1981124613393,
	77.96744375590167, 78.74122893956174, 79.51947534912904, 80.30219030335869,
	81.08938110306934, 81.88105503125999, 82.67721935322541, 83.4778813166706,
	84.28304815182372, 85.09272707154808, 85.90692527145302, 86.72564993000343,
	87.54890820862819, 88.3767072518277, 89.2090541872801, 90.04595612594655,
	90.88742016217518, 91.73345337380438, 92.58406282226491, 93.43925555268066,
	94.29903859396902, 95.16341895893969, 96.03240364439274, 96.9059996312159,
	97.78421388448044, 98.6670533535366, 99.55452497210776,
}

func sanitizeRadians(angle float64) float64 { return math.Mod(angle+math.Pi*8, math.Pi*2) }

func trueDelinearized(c float64) float64 {
	normalized := c / 100.0
	var d float64
	if normalized <= 0.0031308 {
		d = float64(normalized * 12.92)
	} else {
		d = float64(1.055*jsPow(normalized, 1.0/jsDouble(2.4))) - 0.055
	}
	return float64(d * 255.0)
}

func chromaticAdaptation(c float64) float64 {
	af := jsPow(math.Abs(c), 0.42)
	return float64(float64(signum(c)*400.0)*af) / (af + 27.13)
}

func hueOf(linrgb [3]float64) float64 {
	sd := matrixMultiply(linrgb, &scaledDiscountFromLinrgb)
	rA, gA, bA := chromaticAdaptation(sd[0]), chromaticAdaptation(sd[1]), chromaticAdaptation(sd[2])
	a := (float64(11.0*rA) + float64(-12.0*gA) + bA) / 11.0
	b := (rA + gA - float64(2.0*bA)) / 9.0
	return jsAtan2(b, a)
}

func areInCyclicOrder(a, b, c float64) bool {
	return sanitizeRadians(b-a) < sanitizeRadians(c-a)
}

func intercept(source, mid, target float64) float64 { return (mid - source) / (target - source) }

func lerpPoint(s [3]float64, t float64, g [3]float64) [3]float64 {
	return [3]float64{
		s[0] + float64((g[0]-s[0])*t),
		s[1] + float64((g[1]-s[1])*t),
		s[2] + float64((g[2]-s[2])*t),
	}
}

func setCoordinate(s [3]float64, coord float64, t [3]float64, axis int) [3]float64 {
	return lerpPoint(s, intercept(s[axis], coord, t[axis]), t)
}

func isBounded(x float64) bool { return 0.0 <= x && x <= 100.0 }

func nthVertex(y float64, n int) [3]float64 {
	none := [3]float64{-1, -1, -1}
	kR, kG, kB := yFromLinrgb[0], yFromLinrgb[1], yFromLinrgb[2]
	coordA, coordB := 100.0, 100.0
	if n%4 <= 1 {
		coordA = 0.0
	}
	if n%2 == 0 {
		coordB = 0.0
	}
	switch {
	case n < 4:
		g, b := coordA, coordB
		r := (y - float64(g*kG) - float64(b*kB)) / kR
		if isBounded(r) {
			return [3]float64{r, g, b}
		}
	case n < 8:
		b, r := coordA, coordB
		g := (y - float64(r*kR) - float64(b*kB)) / kG
		if isBounded(g) {
			return [3]float64{r, g, b}
		}
	default:
		r, g := coordA, coordB
		b := (y - float64(r*kR) - float64(g*kG)) / kB
		if isBounded(b) {
			return [3]float64{r, g, b}
		}
	}
	return none
}

func bisectToSegment(y, targetHue float64) (left, right [3]float64) {
	left = [3]float64{-1, -1, -1}
	right = left
	var leftHue, rightHue float64
	initialized, uncut := false, true
	for n := 0; n < 12; n++ {
		mid := nthVertex(y, n)
		if mid[0] < 0 {
			continue
		}
		midHue := hueOf(mid)
		if !initialized {
			left, right, leftHue, rightHue = mid, mid, midHue, midHue
			initialized = true
			continue
		}
		if uncut || areInCyclicOrder(leftHue, midHue, rightHue) {
			uncut = false
			if areInCyclicOrder(leftHue, targetHue, midHue) {
				right, rightHue = mid, midHue
			} else {
				left, leftHue = mid, midHue
			}
		}
	}
	return left, right
}

func midpoint(a, b [3]float64) [3]float64 {
	return [3]float64{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2, (a[2] + b[2]) / 2}
}

func bisectToLimit(y, targetHue float64) [3]float64 {
	left, right := bisectToSegment(y, targetHue)
	leftHue := hueOf(left)
	for axis := 0; axis < 3; axis++ {
		if left[axis] == right[axis] {
			continue
		}
		var lPlane, rPlane float64
		if left[axis] < right[axis] {
			lPlane = math.Floor(trueDelinearized(left[axis]) - 0.5)
			rPlane = math.Ceil(trueDelinearized(right[axis]) - 0.5)
		} else {
			lPlane = math.Ceil(trueDelinearized(left[axis]) - 0.5)
			rPlane = math.Floor(trueDelinearized(right[axis]) - 0.5)
		}
		for i := 0; i < 8; i++ {
			if math.Abs(rPlane-lPlane) <= 1 {
				break
			}
			mPlane := math.Floor((lPlane + rPlane) / 2.0)
			mid := setCoordinate(left, criticalPlanes[int(mPlane)], right, axis)
			midHue := hueOf(mid)
			if areInCyclicOrder(leftHue, targetHue, midHue) {
				right, rPlane = mid, mPlane
			} else {
				left, leftHue, lPlane = mid, midHue, mPlane
			}
		}
	}
	return midpoint(left, right)
}

func inverseChromaticAdaptation(adapted float64) float64 {
	abs := math.Abs(adapted)
	base := math.Max(0, float64(27.13*abs)/(400.0-abs))
	return float64(signum(adapted) * jsPow(base, 1.0/jsDouble(0.42)))
}

func findResultByJ(hueRadians, chroma, y float64) uint32 {
	j := float64(math.Sqrt(y) * 11.0)
	tInnerCoeff := 1 / vcAlphaK
	eHue := float64(0.25 * (jsCos(hueRadians+2.0) + 3.8))
	p1 := float64(float64(float64(eHue*jsDouble(50000.0/13.0))*vcNc) * vcNcb)
	hSin, hCos := jsSin(hueRadians), jsCos(hueRadians)
	for round := 0; round < 5; round++ {
		jNormalized := j / 100.0
		alpha := 0.0
		if !(chroma == 0.0 || j == 0.0) {
			alpha = chroma / math.Sqrt(jNormalized)
		}
		t := jsPow(float64(alpha*tInnerCoeff), 1.0/jsDouble(0.9))
		ac := float64(vcAw * jsPow(jNormalized, 1.0/vcC/vcZ))
		p2 := ac / vcNbb
		gamma := float64(float64(23.0*(p2+0.305))*t) /
			(float64(23.0*p1) + float64(float64(11*t)*hCos) + float64(float64(108.0*t)*hSin))
		a := float64(gamma * hCos)
		b := float64(gamma * hSin)
		rA := (float64(460.0*p2) + float64(451.0*a) + float64(288.0*b)) / 1403.0
		gA := (float64(460.0*p2) - float64(891.0*a) - float64(261.0*b)) / 1403.0
		bA := (float64(460.0*p2) - float64(220.0*a) - float64(6300.0*b)) / 1403.0
		linrgb := matrixMultiply([3]float64{inverseChromaticAdaptation(rA), inverseChromaticAdaptation(gA),
			inverseChromaticAdaptation(bA)}, &linrgbFromScaledDiscount)
		if linrgb[0] < 0 || linrgb[1] < 0 || linrgb[2] < 0 {
			return 0
		}
		fnj := float64(yFromLinrgb[0]*linrgb[0]) + float64(yFromLinrgb[1]*linrgb[1]) + float64(yFromLinrgb[2]*linrgb[2])
		if fnj <= 0 {
			return 0
		}
		if round == 4 || math.Abs(fnj-y) < 0.002 {
			if linrgb[0] > 100.01 || linrgb[1] > 100.01 || linrgb[2] > 100.01 {
				return 0
			}
			return argbFromLinrgb(linrgb)
		}
		j = j - float64(float64((fnj-y)*j)/float64(2*fnj))
	}
	return 0
}

// hctSolve is Hct.from(hue, chroma, tone).toInt().
func hctSolve(hueDegrees, chroma, lstar float64) uint32 {
	if chroma < 0.0001 || lstar < 0.0001 || lstar > 99.9999 {
		return argbFromLstar(lstar)
	}
	hueDegrees = sanitizeDegreesDouble(hueDegrees)
	hueRadians := float64(hueDegrees/180) * math.Pi
	y := yFromLstar(lstar)
	if exact := findResultByJ(hueRadians, chroma, y); exact != 0 {
		return exact
	}
	return argbFromLinrgb(bisectToLimit(y, hueRadians))
}

// ---------------------------------------------------------------------------
// Contrast and mixing (ui/src/lib/contrast.js), on "#rrggbb" strings as the JavaScript does.

func rgbOf(h string) [3]float64 {
	var c [3]float64
	for i := range c {
		v, _ := strconv.ParseUint(h[1+2*i:3+2*i], 16, 8)
		c[i] = float64(v) / 255
	}
	return c
}

func hexOfRGB(c [3]float64) string {
	var v [3]int
	for i, x := range c {
		v[i] = int(jsRound(math.Max(0, math.Min(255, x))))
	}
	return fmt.Sprintf("#%02x%02x%02x", v[0], v[1], v[2])
}

func luminance(h string) float64 {
	c := rgbOf(h)
	var l [3]float64
	for i, v := range c {
		if v <= 0.03928 {
			l[i] = v / 12.92
		} else {
			l[i] = jsPow((v+0.055)/1.055, 2.4)
		}
	}
	return float64(0.2126*l[0]) + float64(0.7152*l[1]) + float64(0.0722*l[2])
}

func contrast(a, b string) float64 {
	x, y := luminance(a), luminance(b)
	if y > x {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}

type rgba struct{ r, g, b, a float64 }

// over is an rgba overlay drawn over a colour.
func over(o rgba, ground string) string {
	g := rgbOf(ground)
	ov := [3]float64{o.r, o.g, o.b}
	var out [3]float64
	for i := range out {
		out[i] = float64(float64(g[i]*255)*(1-o.a)) + float64(ov[i]*o.a)
	}
	return hexOfRGB(out)
}

// darken is color-mix(in srgb, c p%, #000).
func darken(h string, p float64) string {
	c := rgbOf(h)
	for i := range c {
		c[i] = float64(c[i]*255*p) / 100
	}
	return hexOfRGB(c)
}

// mix is color-mix(in srgb, a p%, b).
func mix(a, b string, p float64) string {
	x, y := rgbOf(a), rgbOf(b)
	var out [3]float64
	for i := range out {
		out[i] = float64((float64(x[i]*p) + float64(y[i]*(100-p))) * 2.55)
	}
	return hexOfRGB(out)
}

// ---------------------------------------------------------------------------
// paletteFromSeed's accent and accent text (ui/src/lib/palette.js).

type palette map[string]string

var baseLight = palette{
	"bg": "#ffffff", "surface": "#f2f2f4", "raised": "#ffffff", "separator": "#dedee2", "fill": "#e9e9eb", "field": "#ffffff",
	"text": "#1c1c1e", "text-2": "#646469", "placeholder": "#67676c", "switch-off": "#8a8a8e",
	"accent": "#006ff0", "accent-text": "#0062d5",
}
var baseDark = palette{
	"bg": "#1e1e1e", "surface": "#262628", "raised": "#2c2c2e", "separator": "#38383a", "fill": "#3b3b3d", "field": "#2c2c2e",
	"text": "#f5f5f7", "text-2": "#aaaaaf", "placeholder": "#a3a3a7", "switch-off": "#76767a",
	"accent": "#006ff0", "accent-text": "#58a6ff",
}
var (
	hoverLight = rgba{0, 0, 0, 0.045}
	hoverDark  = rgba{255, 255, 255, 0.06}
)

var (
	grounds  = []string{"bg", "surface", "raised"}
	neutrals = []string{"bg", "surface", "raised", "separator", "fill", "field"}
)

const (
	hoverMix  = 90
	activeMix = 82
)

func (p palette) with(o palette) palette {
	c := make(palette, len(p)+len(o))
	for k, v := range p {
		c[k] = v
	}
	for k, v := range o {
		c[k] = v
	}
	return c
}

// passes is check(v).length === 0: every contrast rule holds.
func passes(v palette, hover rgba) bool {
	need := func(fg, bg string, min float64) bool { return contrast(fg, bg) >= min }
	var hovered []string
	for _, g := range grounds {
		hovered = append(hovered, over(hover, v[g]))
	}
	for _, f := range []string{v["accent"], darken(v["accent"], hoverMix), darken(v["accent"], activeMix)} {
		if !need("#ffffff", f, 4.5) {
			return false
		}
	}
	for _, g := range grounds {
		if !need(v["accent"], v[g], 3) {
			return false
		}
	}
	var all []string
	for _, g := range grounds {
		all = append(all, v[g])
	}
	all = append(all, hovered...)
	for _, g := range all {
		if !need(v["accent-text"], g, 4.5) {
			return false
		}
	}
	for _, t := range []string{"text", "text-2"} {
		for _, g := range []string{v["bg"], v["surface"], v["raised"], v["fill"], v["field"]} {
			if !need(v[t], g, 4.5) {
				return false
			}
		}
	}
	for _, g := range []string{v["field"], v["bg"], v["surface"], v["raised"]} {
		if !need(v["placeholder"], g, 4.5) {
			return false
		}
	}
	for _, g := range hovered {
		if !need(v["placeholder"], g, 4.5) || !need(v["text-2"], g, 4.5) {
			return false
		}
	}
	for _, g := range grounds {
		if !need(v["switch-off"], v[g], 3) {
			return false
		}
	}
	return need(v["text"], mix(v["accent"], v["bg"], 12), 4.5) && need(v["accent-text"], mix(v["accent"], v["fill"], 18), 3)
}

// tonesRange is range(from, to, step) of palette.js, with the same accumulated float steps.
func tonesRange(from, to, step float64) []float64 {
	var out []float64
	if from >= to {
		for t := from; t >= to; t -= step {
			out = append(out, t)
		}
	} else {
		for t := from; t <= to; t += step {
			out = append(out, t)
		}
	}
	return out
}

func hexOfArgb(argb uint32) string { return fmt.Sprintf("#%06x", argb&0xffffff) }

func argbOfHex(h string) uint32 {
	v, _ := strconv.ParseUint(h[1:], 16, 32)
	return 0xff000000 | uint32(v)
}

func hctFind(hue, chroma float64, tones []float64, ok func(string) bool) (string, bool) {
	for _, c := range []float64{chroma, float64(chroma * 0.75), float64(chroma * 0.5), float64(chroma * 0.25), 0} {
		for _, t := range tones {
			h := hexOfArgb(hctSolve(hue, c, t))
			if ok(h) {
				return h, true
			}
		}
	}
	return "", false
}

func tinted(base palette, light bool, hue, chroma float64) palette {
	out := palette{}
	for _, n := range neutrals {
		out[n] = hexOfArgb(hctSolve(hue, chroma, hctFromInt(argbOfHex(base[n])).tone))
	}
	if light {
		out["bg"] = mix(out["surface"], "#ffffff", 30)
	}
	return out
}

// accentsFor is forTheme(theme, seed, tint) of palette.js, reduced to the two colours that vary: accent, accent-text.
func accentsFor(light bool, seed string, tint bool) (accent, accentText string) {
	base, hover := baseDark, hoverDark
	if light {
		base, hover = baseLight, hoverLight
	}
	s := hctFromInt(argbOfHex(seed))
	v := base.with(nil)
	if tint && s.chroma >= 4 {
		nc := math.Min(s.chroma/10, 4)
		for _, c := range []float64{nc, nc / 2} {
			t := tinted(base, light, s.hue, c)
			if passes(v.with(t), hover) {
				v = v.with(t)
				break
			}
		}
	}
	accentOk := func(h string) bool {
		t := v.with(palette{"accent": h})
		if contrast("#ffffff", h) < 4.5 {
			return false
		}
		for _, f := range []string{darken(h, hoverMix), darken(h, activeMix)} {
			if contrast("#ffffff", f) < 4.5 {
				return false
			}
		}
		for _, g := range grounds {
			if contrast(h, t[g]) < 3 {
				return false
			}
		}
		return contrast(t["text"], mix(h, t["bg"], 12)) >= 4.5
	}
	var accentTones, textTones []float64
	textChroma := s.chroma
	if light {
		accentTones = tonesRange(math.Min(50, math.Max(30, s.tone)), 15, 0.25)
		textTones = tonesRange(math.Min(46, math.Max(25, s.tone)), 5, 0.25)
	} else {
		accentTones = tonesRange(51, 45, 0.05)
		textTones = tonesRange(math.Max(72, math.Min(85, s.tone)), 99, 0.25)
		textChroma = math.Min(s.chroma, 48) // light text on dark glares when fully saturated
	}
	if h, ok := hctFind(s.hue, s.chroma, accentTones, accentOk); ok {
		v["accent"] = h
	} else {
		v["accent"] = base["accent"]
	}
	if h, ok := hctFind(s.hue, textChroma, textTones, func(h string) bool {
		return passes(v.with(palette{"accent-text": h}), hover)
	}); ok {
		v["accent-text"] = h
	} else {
		v["accent-text"] = base["accent-text"]
	}
	return v["accent"], v["accent-text"]
}

// OnAccent is --on-accent: text and icons on the accent fill. It is white in every theme, whatever the seed (the
// accent is chosen so that white reads on it).
const OnAccent = "#ffffff"

// Colours are the derived colours of one appearance.
type Colours struct {
	Accent     string `json:"accent"`
	AccentText string `json:"accentText"`
	OnAccent   string `json:"onAccent"`
}

// Derived is theme.json's `derived` block: what paletteFromSeed makes of For (with or without Tint), for light
// and dark.
type Derived struct {
	For   string  `json:"for"`
	Tint  bool    `json:"tint"`
	Light Colours `json:"light"`
	Dark  Colours `json:"dark"`
}

// Derive makes the derived block for a seed ("#rrggbb" in any case); ok is false when seed isn't a colour. The
// values are the ones the JavaScript paletteFromSeed makes (palette_test.go checks that against its output).
func Derive(seed string, tint bool) (d Derived, ok bool) {
	seed = NormalizeHex(seed)
	if seed == "" {
		return d, false
	}
	d.For, d.Tint = seed, tint
	d.Light.Accent, d.Light.AccentText = accentsFor(true, seed, tint)
	d.Dark.Accent, d.Dark.AccentText = accentsFor(false, seed, tint)
	d.Light.OnAccent, d.Dark.OnAccent = OnAccent, OnAccent
	return d, true
}
