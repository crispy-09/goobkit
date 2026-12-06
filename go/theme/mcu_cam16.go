// Ported from Material Color Utilities 0.4.0, Copyright 2021 Google LLC,
// Apache-2.0; see ui/src/lib/mcu/LICENSE. The JavaScript this follows is
// vendored in ui/src/lib/mcu (hct/cam16.js, hct/viewing_conditions.js,
// utils/color_utils.js, utils/math_utils.js).
//
// The arithmetic is written to give bit-for-bit the same float64 values as
// the JavaScript running in Node/V8, because ties and thresholds in the
// quantisers and the scorer can turn a one-ulp difference into a different
// seed colour. Three things matter for that:
//
//   - Fused multiply-add. Go may fuse x*y+z into one FMA instruction on arm64
//     (and on amd64 with GOAMD64=v3); JavaScript never does. Every product
//     that feeds an addition or subtraction is therefore wrapped in an
//     explicit float64(...) conversion, which the Go spec guarantees rounds
//     and prevents fusion. Keep that when editing.
//   - Constant folding. Go folds constant expressions such as 1.0/2.4 with
//     exact arithmetic; JavaScript divides the two float64 values. Such
//     constants are computed at run time from float64 variables here.
//   - Library functions. Go's math.Pow, math.Atan2 and math.Cos are not the
//     functions V8 uses. V8's Math.atan2 and Math.cos are fdlibm (ported
//     below as jsAtan2 and jsCos). V8's Math.pow is the C library's pow,
//     which on macOS is correctly rounded in practice; jsPow computes a
//     correctly rounded pow with double-double arithmetic. (The C library
//     differs between platforms, so the JavaScript itself can differ in the
//     last bit between macOS, Linux and Windows; a correctly rounded pow is
//     the best common target.)

package theme

import "math"

// ---------------------------------------------------------------------------
// JavaScript Math semantics.

// jsRound is JavaScript's Math.round: halves round towards +Infinity.
func jsRound(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	f := math.Floor(x)
	if x-f >= 0.5 {
		f++
	}
	if f == 0 && math.Signbit(x) {
		return math.Copysign(0, -1)
	}
	return f
}

// jsDouble pins a constant to float64 so that expressions using it are
// evaluated at run time with float64 rounding, as JavaScript does.
func jsDouble(x float64) float64 { return x }

// ---------------------------------------------------------------------------
// pow: correctly rounded via double-double arithmetic.

type dd struct{ hi, lo float64 }

func twoSum(a, b float64) (float64, float64) {
	s := a + b
	bb := s - a
	return s, (a - (s - bb)) + (b - bb)
}

func quickTwoSum(a, b float64) (float64, float64) {
	s := a + b
	return s, b - (s - a)
}

func twoProd(a, b float64) (float64, float64) {
	p := float64(a * b)
	return p, math.FMA(a, b, -p)
}

func ddAdd(x, y dd) dd {
	s, e := twoSum(x.hi, y.hi)
	t, f := twoSum(x.lo, y.lo)
	e += t
	s, e = quickTwoSum(s, e)
	e += f
	s, e = quickTwoSum(s, e)
	return dd{s, e}
}

func ddMul(x, y dd) dd {
	p, e := twoProd(x.hi, y.hi)
	e += float64(x.hi*y.lo) + float64(x.lo*y.hi)
	p, e = quickTwoSum(p, e)
	return dd{p, e}
}

func ddMulF(x dd, y float64) dd {
	p, e := twoProd(x.hi, y)
	e += float64(x.lo * y)
	p, e = quickTwoSum(p, e)
	return dd{p, e}
}

func ddDiv(x, y dd) dd {
	q1 := x.hi / y.hi
	r := ddAdd(x, ddMulF(y, -q1))
	q2 := r.hi / y.hi
	r = ddAdd(r, ddMulF(y, -q2))
	q3 := r.hi / y.hi
	q1, q2 = quickTwoSum(q1, q2)
	return ddAdd(dd{q1, q2}, dd{q3, 0})
}

func ddDivF(x dd, y float64) dd { return ddDiv(x, dd{y, 0}) }

// ln 2 to about 160 bits, as three float64 parts.
var (
	ln2Hi = math.Float64frombits(0x3FE62E42FEFA39EF)
	ln2Md = math.Float64frombits(0x3C7ABC9E3B39803F)
	ln2Lo = math.Float64frombits(0x3907B57A079A1934)
)

// ddLogSlow returns ln(x) for finite x > 0, to about 100 bits, by the atanh
// series without tables. It only builds the tables for ddLog and ddExpDD.
func ddLogSlow(x float64) dd {
	m, e := math.Frexp(x) // x = m * 2^e, m in [0.5, 1)
	if m < math.Sqrt2/2 {
		m *= 2
		e--
	}
	// m in [sqrt(1/2), sqrt(2)); ln m = 2 atanh(s), s = (m-1)/(m+1).
	num := dd{m - 1, 0} // exact
	dh, dl := twoSum(m, 1)
	s := ddDiv(num, dd{dh, dl})
	s2 := ddMul(s, s)
	sum := s
	term := s
	for k := 3; k <= 61; k += 2 {
		term = ddMul(term, s2)
		if math.Abs(term.hi) < 1e-40 {
			break
		}
		sum = ddAdd(sum, ddDivF(term, float64(k)))
	}
	return ddAdd(ddMulF(sum, 2), ddLn2Times(e))
}

// ddLn2Times returns e*ln(2).
func ddLn2Times(e int) dd {
	if e == 0 {
		return dd{}
	}
	fe := float64(e)
	return ddAdd(ddMulF(dd{ln2Hi, ln2Md}, fe), dd{float64(ln2Lo * fe), 0})
}

// ddExpSlow returns exp(r) for |r| <= 0.36 by squaring, without tables.
func ddExpSlow(r dd) dd {
	const sq = 10
	r = dd{math.Ldexp(r.hi, -sq), math.Ldexp(r.lo, -sq)}
	em1 := r
	term := r
	for n := 2; n <= 12; n++ {
		term = ddDivF(ddMul(term, r), float64(n))
		em1 = ddAdd(em1, term)
	}
	for range sq {
		em1 = ddMul(em1, ddAdd(dd{2, 0}, em1)) // expm1(2r) = expm1(r) * (2 + expm1(r))
	}
	return ddAdd(dd{1, 0}, em1)
}

const (
	logTableStep = 128 // ddLog splits m = c * (1+...), c a multiple of 1/128
	logTableMin  = -38 // c from 1 - 38/128 ...
	logTableMax  = 54  // ... to 1 + 54/128, covering [sqrt(1/2), sqrt(2))
	expTableStep = 64  // ddExpDD splits r = j/64 + r'
	expTableMax  = 23  // |j| <= 23 since |r| <= ln(2)/2
)

var (
	logTable    [logTableMax - logTableMin + 1]dd // ln(1 + j/128)
	expTable    [2*expTableMax + 1]dd             // exp(j/64)
	invOdd      [16]dd                            // 1/k for odd k < 16
	invFact     [13]dd                            // 1/n!
	powTablesOK = func() bool {
		for j := logTableMin; j <= logTableMax; j++ {
			logTable[j-logTableMin] = ddLogSlow(1 + float64(j)/logTableStep)
		}
		for j := -expTableMax; j <= expTableMax; j++ {
			expTable[j+expTableMax] = ddExpSlow(dd{float64(j) / expTableStep, 0})
		}
		for k := 1; k < len(invOdd); k += 2 {
			invOdd[k] = ddDiv(dd{1, 0}, dd{float64(k), 0})
		}
		f := dd{1, 0}
		for n := range invFact {
			if n > 0 {
				f = ddMulF(f, float64(n))
			}
			invFact[n] = ddDiv(dd{1, 0}, f)
		}
		return true
	}()
)

// ddLog returns ln(x) for finite x > 0, to about 100 bits.
func ddLog(x float64) dd {
	m, e := math.Frexp(x) // x = m * 2^e, m in [0.5, 1)
	if m < math.Sqrt2/2 {
		m *= 2
		e--
	}
	// m = c * (1+s)/(1-s) with c = 1 + j/128 and |s| < 0.0029, so
	// ln m = ln c + 2 atanh(s), s = (m-c)/(m+c).
	j := int(math.Round((m - 1) * logTableStep))
	c := 1 + float64(j)/logTableStep
	dh, dl := twoSum(m, c)
	s := ddDiv(dd{m - c, 0}, dd{dh, dl}) // m-c is exact
	s2 := ddMul(s, s)
	// atanh(s) = s (1 + s2/3 + s2^2/5 + ... + s2^7/15)
	sum := invOdd[15]
	for k := 13; k >= 1; k -= 2 {
		sum = ddAdd(ddMul(sum, s2), invOdd[k])
	}
	sum = ddMul(sum, s)
	r := ddAdd(logTable[j-logTableMin], ddMulF(sum, 2))
	return ddAdd(ddLn2Times(e), r)
}

// ddExp returns exp(z) rounded to float64, for z well inside the float64
// range (no overflow or underflow handling beyond returning Inf/0).
func ddExp(z dd) float64 {
	if z.hi > 709.8 {
		return math.Inf(1)
	}
	if z.hi < -745.2 {
		return 0
	}
	k := math.Round(z.hi / ln2Hi)
	// r = z - k*ln2, with ln2 in three parts; |r| <= ln(2)/2.
	r := ddAdd(z, ddMulF(dd{ln2Hi, ln2Md}, -k))
	r = ddAdd(r, dd{float64(-k * ln2Lo), 0})
	// r = j/64 + r', |r'| <= 1/128; exp(r) = exp(j/64) exp(r').
	j := int(math.Round(r.hi * expTableStep))
	r = ddAdd(r, dd{-float64(j) / expTableStep, 0})
	// expm1(r') by Taylor's series to r'^12/12!.
	em1 := invFact[12]
	for n := 11; n >= 1; n-- {
		em1 = ddAdd(ddMul(em1, r), invFact[n])
	}
	em1 = ddMul(em1, r)
	t := expTable[j+expTableMax]
	v := ddAdd(t, ddMul(t, em1))
	return math.Ldexp(v.hi+v.lo, int(k))
}

// jsPow is Math.pow for the arguments the colour code uses (x >= 0 or
// integral y). It is correctly rounded except in vanishingly rare
// hard-to-round cases.
func jsPow(x, y float64) float64 {
	switch {
	case math.IsNaN(y):
		return math.NaN()
	case y == 0:
		return 1
	case math.IsNaN(x):
		return math.NaN()
	case y == 1:
		return x
	case y == 2:
		return x * x
	case y == 0.5 && !math.IsInf(x, 0):
		return math.Sqrt(x + 0)
	case x == 1:
		return 1
	case x == 0, math.IsInf(x, 0), math.IsInf(y, 0):
		return math.Pow(x, y) // exact special values, same as ECMAScript except ±1**±Inf (handled above)
	case x < 0:
		if y != math.Trunc(y) {
			return math.NaN()
		}
		r := jsPow(-x, y)
		if math.Mod(y, 2) != 0 {
			return -r
		}
		return r
	}
	return ddExp(ddMulF(ddLog(x), y))
}

// ---------------------------------------------------------------------------
// fdlibm atan2 and cos, as in V8's src/base/ieee754.cc.

func fma(x, y, z float64) float64 { return math.FMA(x, y, z) }

func highWord(x float64) int32 { return int32(math.Float64bits(x) >> 32) }
func lowWord(x float64) uint32 { return uint32(math.Float64bits(x)) }

var atanHi = [4]float64{
	4.63647609000806093515e-01,
	7.85398163397448278999e-01,
	9.82793723247329054082e-01,
	1.57079632679489655800e+00,
}

var atanLo = [4]float64{
	2.26987774529616870924e-17,
	3.06161699786838301793e-17,
	1.39033110312309984516e-17,
	6.12323399573676603587e-17,
}

var aT = [11]float64{
	3.33333333333329318027e-01,
	-1.99999999998764832476e-01,
	1.42857142725034663711e-01,
	-1.11111104054623557880e-01,
	9.09088713343650656196e-02,
	-7.69187620504482999495e-02,
	6.66107313738753120669e-02,
	-5.83357013379057348645e-02,
	4.97687799461593236017e-02,
	-3.65315727442169155270e-02,
	1.62858201153657823623e-02,
}

func fdlibmAtan(x float64) float64 {
	hx := highWord(x)
	ix := hx & 0x7FFFFFFF
	var id int
	if ix >= 0x44100000 {
		if math.IsNaN(x) {
			return x + x
		}
		if hx > 0 {
			return atanHi[3] + atanLo[3]
		}
		return -atanHi[3] - atanLo[3]
	}
	if ix < 0x3FDC0000 {
		if ix < 0x3E400000 {
			return x
		}
		id = -1
	} else {
		x = math.Abs(x)
		if ix < 0x3FF30000 {
			if ix < 0x3FE60000 {
				id = 0
				x = fma(2.0, x, -1) / (2.0 + x)
			} else {
				id = 1
				x = (x - 1) / (x + 1)
			}
		} else {
			if ix < 0x40038000 {
				id = 2
				x = (x - 1.5) / fma(1.5, x, 1)
			} else {
				id = 3
				x = -1.0 / x
			}
		}
	}
	z := float64(x * x)
	w := float64(z * z)
	s1 := float64(z * fma(w, fma(w, fma(w, fma(w, fma(w, aT[10], aT[8]), aT[6]), aT[4]), aT[2]), aT[0]))
	s2 := float64(w * fma(w, fma(w, fma(w, fma(w, aT[9], aT[7]), aT[5]), aT[3]), aT[1]))
	if id < 0 {
		return fma(-x, s1+s2, x)
	}
	z = atanHi[id] - (fma(x, s1+s2, -atanLo[id]) - x)
	if hx < 0 {
		return -z
	}
	return z
}

// jsAtan2 is V8's Math.atan2 (fdlibm e_atan2.c).
func jsAtan2(y, x float64) float64 {
	const (
		piO4 = 7.8539816339744827900e-01
		piO2 = 1.5707963267948965580e+00
		pi   = 3.1415926535897931160e+00
		piLo = 1.2246467991473531772e-16
		tiny = 1.0e-300
	)
	if math.IsNaN(x) || math.IsNaN(y) {
		return x + y
	}
	if x == 1 {
		return fdlibmAtan(y)
	}
	hx, lx := highWord(x), lowWord(x)
	hy, ly := highWord(y), lowWord(y)
	ix := hx & 0x7FFFFFFF
	iy := hy & 0x7FFFFFFF
	m := ((hy >> 31) & 1) | ((hx >> 30) & 2)
	if (uint32(iy) | ly) == 0 {
		switch m {
		case 0, 1:
			return y
		case 2:
			return jsDouble(pi) + tiny
		default:
			return -jsDouble(pi) - tiny
		}
	}
	if (uint32(ix) | lx) == 0 {
		if hy < 0 {
			return -jsDouble(piO2) - tiny
		}
		return jsDouble(piO2) + tiny
	}
	if ix == 0x7FF00000 {
		if iy == 0x7FF00000 {
			switch m {
			case 0:
				return jsDouble(piO4) + tiny
			case 1:
				return -jsDouble(piO4) - tiny
			case 2:
				return float64(3.0*jsDouble(piO4)) + tiny
			default:
				return float64(-3.0*jsDouble(piO4)) - tiny
			}
		}
		switch m {
		case 0:
			return 0
		case 1:
			return math.Copysign(0, -1)
		case 2:
			return jsDouble(pi) + tiny
		default:
			return -jsDouble(pi) - tiny
		}
	}
	if iy == 0x7FF00000 {
		if hy < 0 {
			return -jsDouble(piO2) - tiny
		}
		return jsDouble(piO2) + tiny
	}
	var z float64
	k := (iy - ix) >> 20
	if k > 60 {
		z = jsDouble(piO2) + float64(0.5*jsDouble(piLo))
		m &= 1
	} else if hx < 0 && k < -60 {
		z = 0
	} else {
		z = fdlibmAtan(math.Abs(y / x))
	}
	switch m {
	case 0:
		return z
	case 1:
		return -z
	case 2:
		return jsDouble(pi) - (z - jsDouble(piLo))
	default:
		return (z - jsDouble(piLo)) - jsDouble(pi)
	}
}

func kernelCos(x, y float64) float64 {
	const (
		C1 = 4.16666666666666019037e-02
		C2 = -1.38888888888741095749e-03
		C3 = 2.48015872894767294178e-05
		C4 = -2.75573143513906633035e-07
		C5 = 2.08757232129817482790e-09
		C6 = -1.13596475577881948265e-11
	)
	ix := highWord(x) & 0x7FFFFFFF
	if ix < 0x3E400000 {
		if int(x) == 0 {
			return 1
		}
	}
	z := float64(x * x)
	r := float64(z * fma(z, fma(z, fma(z, fma(z, fma(z, C6, C5), C4), C3), C2), C1))
	if ix < 0x3FD33333 {
		return 1 - fma(0.5, z, -fma(z, r, -float64(x*y)))
	}
	var qx float64
	if ix > 0x3FE90000 {
		qx = 0.28125
	} else {
		qx = math.Float64frombits(uint64(uint32(ix-0x00200000)) << 32)
	}
	iz := fma(0.5, z, -qx)
	a := 1 - qx
	return a - (iz - fma(z, r, -float64(x*y)))
}

func kernelSin(x, y float64, iy int) float64 {
	const (
		S1 = -1.66666666666666324348e-01
		S2 = 8.33333333332248946124e-03
		S3 = -1.98412698298579493134e-04
		S4 = 2.75573137070700676789e-06
		S5 = -2.50507602534068634195e-08
		S6 = 1.58969099521155010221e-10
	)
	ix := highWord(x) & 0x7FFFFFFF
	if ix < 0x3E400000 {
		if int(x) == 0 {
			return x
		}
	}
	z := float64(x * x)
	v := float64(z * x)
	r := fma(z, fma(z, fma(z, fma(z, S6, S5), S4), S3), S2)
	if iy == 0 {
		return fma(v, fma(z, r, S1), x)
	}
	return x - fma(-v, S1, fma(z, fma(0.5, y, -float64(v*r)), -y))
}

var npio2HW = [32]int32{
	0x3FF921FB, 0x400921FB, 0x4012D97C, 0x401921FB, 0x401F6A7A, 0x4022D97C,
	0x4025FDBB, 0x402921FB, 0x402C463A, 0x402F6A7A, 0x4031475C, 0x4032D97C,
	0x40346B9C, 0x4035FDBB, 0x40378FDB, 0x403921FB, 0x403AB41B, 0x403C463A,
	0x403DD85A, 0x403F6A7A, 0x40407E4C, 0x4041475C, 0x4042106C, 0x4042D97C,
	0x4043A28C, 0x40446B9C, 0x404534AC, 0x4045FDBB, 0x4046C6CB, 0x40478FDB,
	0x404858EB, 0x404921FB,
}

// remPio2 is fdlibm's __ieee754_rem_pio2 for |x| <= 2^19*(pi/2), which is
// far beyond anything the colour code passes; larger arguments panic.
func remPio2(x float64) (int, float64, float64) {
	const (
		invpio2 = 6.36619772367581382433e-01
		pio2_1  = 1.57079632673412561417e+00
		pio2_1t = 6.07710050650619224932e-11
		pio2_2  = 6.07710050630396597660e-11
		pio2_2t = 2.02226624879595063154e-21
		pio2_3  = 2.02226624871116645580e-21
		pio2_3t = 8.47842766036889956997e-32
	)
	hx := highWord(x)
	ix := hx & 0x7FFFFFFF
	if ix <= 0x3FE921FB {
		return 0, x, 0
	}
	if ix < 0x4002D97C {
		if hx > 0 {
			z := x - pio2_1
			if ix != 0x3FF921FB {
				y0 := z - pio2_1t
				return 1, y0, (z - y0) - pio2_1t
			}
			z -= pio2_2
			y0 := z - pio2_2t
			return 1, y0, (z - y0) - pio2_2t
		}
		z := x + pio2_1
		if ix != 0x3FF921FB {
			y0 := z + pio2_1t
			return -1, y0, (z - y0) + pio2_1t
		}
		z += pio2_2
		y0 := z + pio2_2t
		return -1, y0, (z - y0) + pio2_2t
	}
	if ix > 0x413921FB {
		panic("theme: remPio2 argument out of range")
	}
	t := math.Abs(x)
	n := int32(fma(t, invpio2, 0.5))
	fn := float64(n)
	r := fma(-fn, pio2_1, t)
	w := float64(fn * pio2_1t)
	var y0 float64
	if n < 32 && ix != npio2HW[n-1] {
		y0 = r - w
	} else {
		j := ix >> 20
		y0 = r - w
		i := j - ((highWord(y0) >> 20) & 0x7FF)
		if i > 16 {
			t = r
			w = float64(fn * pio2_2)
			r = t - w
			w = fma(fn, pio2_2t, -((t - r) - w))
			y0 = r - w
			i = j - ((highWord(y0) >> 20) & 0x7FF)
			if i > 49 {
				t = r
				w = float64(fn * pio2_3)
				r = t - w
				w = fma(fn, pio2_3t, -((t - r) - w))
				y0 = r - w
			}
		}
	}
	y1 := (r - y0) - w
	if hx < 0 {
		return int(-n), -y0, -y1
	}
	return int(n), y0, y1
}

// jsCos is V8's Math.cos (fdlibm s_cos.c).
func jsCos(x float64) float64 {
	ix := highWord(x) & 0x7FFFFFFF
	if ix <= 0x3FE921FB {
		return kernelCos(x, 0)
	}
	if ix >= 0x7FF00000 {
		return x - x
	}
	n, y0, y1 := remPio2(x)
	switch n & 3 {
	case 0:
		return kernelCos(y0, y1)
	case 1:
		return -kernelSin(y0, y1, 1)
	case 2:
		return -kernelCos(y0, y1)
	default:
		return kernelSin(y0, y1, 1)
	}
}

// ---------------------------------------------------------------------------
// Colour conversions (utils/color_utils.js).

var srgbToXYZ = [3][3]float64{
	{0.41233895, 0.35762064, 0.18051042},
	{0.2126, 0.7152, 0.0722},
	{0.01932141, 0.11916382, 0.95034478},
}

var xyzToSRGB = [3][3]float64{
	{3.2413774792388685, -1.5376652402851851, -0.49885366846268053},
	{-0.9691452513005321, 1.8758853451067872, 0.04156585616912061},
	{0.05562093689691305, -0.20395524564742123, 1.0571799111220335},
}

var whitePointD65 = [3]float64{95.047, 100.0, 108.883}

// linearizedTable[c] is linearized(c) for every 8-bit channel value.
var linearizedTable = func() (t [256]float64) {
	for i := range t {
		t[i] = linearizedCompute(i)
	}
	return t
}()

func linearizedCompute(component int) float64 {
	normalized := float64(component) / 255.0
	if normalized <= 0.040449936 {
		return float64(normalized/12.92) * 100.0
	}
	return float64(jsPow((normalized+0.055)/1.055, 2.4) * 100.0)
}

func linearized(component uint32) float64 { return linearizedTable[component&255] }

func delinearized(component float64) uint32 {
	normalized := component / 100.0
	var d float64
	if normalized <= 0.0031308 {
		d = float64(normalized * 12.92)
	} else {
		d = float64(1.055*jsPow(normalized, 1.0/jsDouble(2.4))) - 0.055
	}
	v := jsRound(float64(d * 255.0))
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint32(v)
}

func labF(t float64) float64 {
	e := 216.0 / 24389.0
	kappa := 24389.0 / 27.0
	if t > e {
		return jsPow(t, 1.0/3.0)
	}
	return (float64(kappa*t) + 16) / 116
}

func labInvf(ft float64) float64 {
	e := 216.0 / 24389.0
	kappa := 24389.0 / 27.0
	ft3 := float64(float64(ft*ft) * ft)
	if ft3 > e {
		return ft3
	}
	return (float64(116*ft) - 16) / kappa
}

func argbFromRGB(r, g, b uint32) uint32 {
	return 0xFF000000 | (r&255)<<16 | (g&255)<<8 | b&255
}

func argbFromXYZ(x, y, z float64) uint32 {
	m := &xyzToSRGB
	linearR := float64(m[0][0]*x) + float64(m[0][1]*y) + float64(m[0][2]*z)
	linearG := float64(m[1][0]*x) + float64(m[1][1]*y) + float64(m[1][2]*z)
	linearB := float64(m[2][0]*x) + float64(m[2][1]*y) + float64(m[2][2]*z)
	return argbFromRGB(delinearized(linearR), delinearized(linearG), delinearized(linearB))
}

// labFromArgb is utils.labFromArgb: CIE L*a*b* of an sRGB colour.
func labFromArgb(argb uint32) [3]float64 {
	linearR := linearized(argb >> 16)
	linearG := linearized(argb >> 8)
	linearB := linearized(argb)
	m := &srgbToXYZ
	x := float64(m[0][0]*linearR) + float64(m[0][1]*linearG) + float64(m[0][2]*linearB)
	y := float64(m[1][0]*linearR) + float64(m[1][1]*linearG) + float64(m[1][2]*linearB)
	z := float64(m[2][0]*linearR) + float64(m[2][1]*linearG) + float64(m[2][2]*linearB)
	fx := labF(x / whitePointD65[0])
	fy := labF(y / whitePointD65[1])
	fz := labF(z / whitePointD65[2])
	l := float64(116.0*fy) - 16
	a := float64(500.0 * (fx - fy))
	b := float64(200.0 * (fy - fz))
	return [3]float64{l, a, b}
}

// argbFromLab is utils.argbFromLab.
func argbFromLab(l, a, b float64) uint32 {
	fy := (l + 16.0) / 116.0
	fx := a/500.0 + fy
	fz := fy - b/200.0
	x := float64(labInvf(fx) * whitePointD65[0])
	y := float64(labInvf(fy) * whitePointD65[1])
	z := float64(labInvf(fz) * whitePointD65[2])
	return argbFromXYZ(x, y, z)
}

// ---------------------------------------------------------------------------
// CAM16 (hct/cam16.js), hue and chroma only.

// The default viewing conditions (ViewingConditions.DEFAULT), as the exact
// float64 values the JavaScript computes; deriving them here would need
// exp, cbrt and pow to agree to the last bit as well. seed_test.go checks
// them against the JavaScript.
var (
	vcAw     = math.Float64frombits(0x403DFB22A1D39E7A)
	vcNbb    = math.Float64frombits(0x3FF0454D0BEB0AE3)
	vcNcb    = math.Float64frombits(0x3FF0454D0BEB0AE3)
	vcC      = math.Float64frombits(0x3FE6147AE147AE14)
	vcNc     = math.Float64frombits(0x3FF0000000000000)
	vcFl     = math.Float64frombits(0x3FD8DCE150C59E4E)
	vcZ      = math.Float64frombits(0x3FFE8BF563B27DD2)
	vcRgbD   = [3]float64{math.Float64frombits(0x3FF056BE6E4BF7A2), math.Float64frombits(0x3FEF8FD53A35EE39), math.Float64frombits(0x3FEDE30125DA3645)}
	vcAlphaK = math.Float64frombits(0x3FEC453E51603F63) // Math.pow(1.64 - Math.pow(0.29, n), 0.73)
)

func signum(x float64) float64 {
	switch {
	case x < 0:
		return -1
	case x == 0:
		return 0
	}
	return 1
}

func sanitizeDegreesDouble(degrees float64) float64 {
	degrees = math.Mod(degrees, 360.0)
	if degrees < 0 {
		degrees = degrees + 360.0
	}
	return degrees
}

func sanitizeDegreesInt(degrees int) int {
	degrees = degrees % 360
	if degrees < 0 {
		degrees += 360
	}
	return degrees
}

// cam16HueChroma is Cam16.fromInt(argb).hue and .chroma (which is also
// Hct.fromInt(argb).hue and .chroma).
func cam16HueChroma(argb uint32) (hue, chroma float64) {
	redL := linearized(argb >> 16)
	greenL := linearized(argb >> 8)
	blueL := linearized(argb)
	x := float64(0.41233895*redL) + float64(0.35762064*greenL) + float64(0.18051042*blueL)
	y := float64(0.2126*redL) + float64(0.7152*greenL) + float64(0.0722*blueL)
	z := float64(0.01932141*redL) + float64(0.11916382*greenL) + float64(0.95034478*blueL)
	rC := float64(0.401288*x) + float64(0.650173*y) - float64(0.051461*z)
	gC := float64(-0.250268*x) + float64(1.204414*y) + float64(0.045854*z)
	bC := float64(-0.002079*x) + float64(0.048952*y) + float64(0.953127*z)
	rD := float64(vcRgbD[0] * rC)
	gD := float64(vcRgbD[1] * gC)
	bD := float64(vcRgbD[2] * bC)
	rAF := jsPow(float64(vcFl*math.Abs(rD))/100.0, 0.42)
	gAF := jsPow(float64(vcFl*math.Abs(gD))/100.0, 0.42)
	bAF := jsPow(float64(vcFl*math.Abs(bD))/100.0, 0.42)
	rA := float64(float64(signum(rD)*400.0)*rAF) / (rAF + 27.13)
	gA := float64(float64(signum(gD)*400.0)*gAF) / (gAF + 27.13)
	bA := float64(float64(signum(bD)*400.0)*bAF) / (bAF + 27.13)
	a := (float64(11.0*rA) + float64(-12.0*gA) + bA) / 11.0
	b := (rA + gA - float64(2.0*bA)) / 9.0
	u := (float64(20.0*rA) + float64(20.0*gA) + float64(21.0*bA)) / 20.0
	p2 := (float64(40.0*rA) + float64(20.0*gA) + bA) / 20.0
	atan2 := jsAtan2(b, a)
	atanDegrees := float64(atan2*180.0) / math.Pi
	hue = sanitizeDegreesDouble(atanDegrees)
	ac := float64(p2 * vcNbb)
	j := float64(100.0 * jsPow(ac/vcAw, float64(vcC*vcZ)))
	huePrime := hue
	if hue < 20.14 {
		huePrime = hue + 360
	}
	eHue := float64(0.25 * (jsCos(float64(huePrime*math.Pi)/180.0+2.0) + 3.8))
	p1 := float64(float64(float64(jsDouble(50000.0/13.0)*eHue)*vcNc) * vcNcb)
	t := float64(p1*math.Sqrt(float64(a*a)+float64(b*b))) / (u + 0.305)
	alpha := float64(jsPow(t, 0.9) * vcAlphaK)
	chroma = float64(alpha * math.Sqrt(j/100.0))
	return hue, chroma
}
