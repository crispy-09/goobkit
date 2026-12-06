// Ported from Material Color Utilities 0.4.0, Copyright 2021 Google LLC,
// Apache-2.0; see ui/src/lib/mcu/LICENSE. The JavaScript this follows is
// vendored in ui/src/lib/mcu/quantize (quantizer_wu.js,
// quantizer_wsmeans.js, quantizer_map.js, quantizer_celebi.js,
// lab_point_provider.js), including GoobKit's one change: WSMeans draws from
// a fixed-seed LCG instead of Math.random.
//
// See mcu_cam16.go for why products are wrapped in float64(...): it keeps Go
// from fusing them into FMA instructions, which JavaScript never does.

package theme

import "math"

// colorCount is one entry of a quantiser result. Results are slices in the
// order the JavaScript Map would iterate them (insertion order), since that
// order decides ties in the scorer.
type colorCount struct {
	argb  uint32
	count int
}

// quantizeCelebi is QuantizerCelebi.quantize: Wu, then WSMeans seeded with
// Wu's colours.
func quantizeCelebi(pixels []uint32, maxColors int) []colorCount {
	wu := quantizeWu(pixels, maxColors)
	return quantizeWsmeans(pixels, wu, maxColors)
}

// ---------------------------------------------------------------------------
// Wu.

const (
	wuIndexBits  = 5
	wuSideLength = 33    // (1 << wuIndexBits) + 1
	wuTotalSize  = 35937 // wuSideLength^3
)

type wuDirection int

const (
	wuRed wuDirection = iota
	wuGreen
	wuBlue
)

type wuBox struct {
	r0, r1, g0, g1, b0, b1, vol int
}

type wuQuantizer struct {
	weights, momentsR, momentsG, momentsB, moments []float64
	cubes                                          []wuBox
}

func wuIndex(r, g, b int) int {
	return (r << (wuIndexBits * 2)) + (r << (wuIndexBits + 1)) + r + (g << wuIndexBits) + g + b
}

func quantizeWu(pixels []uint32, maxColors int) []uint32 {
	q := &wuQuantizer{}
	q.constructHistogram(pixels)
	q.computeMoments()
	resultCount := q.createBoxes(maxColors)
	return q.createResult(resultCount)
}

func (q *wuQuantizer) constructHistogram(pixels []uint32) {
	q.weights = make([]float64, wuTotalSize)
	q.momentsR = make([]float64, wuTotalSize)
	q.momentsG = make([]float64, wuTotalSize)
	q.momentsB = make([]float64, wuTotalSize)
	q.moments = make([]float64, wuTotalSize)
	// The JavaScript first counts pixels per colour (QuantizerMap) and then
	// adds count*value per colour. All of these sums are of integers far
	// below 2^53, so they are exact in any order, and adding pixel by pixel
	// gives the same values.
	const bitsToRemove = 8 - wuIndexBits
	for _, pixel := range pixels {
		if pixel>>24 < 255 {
			continue
		}
		red := int(pixel >> 16 & 255)
		green := int(pixel >> 8 & 255)
		blue := int(pixel & 255)
		index := wuIndex((red>>bitsToRemove)+1, (green>>bitsToRemove)+1, (blue>>bitsToRemove)+1)
		q.weights[index]++
		q.momentsR[index] += float64(red)
		q.momentsG[index] += float64(green)
		q.momentsB[index] += float64(blue)
		q.moments[index] += float64(red*red + green*green + blue*blue)
	}
}

func (q *wuQuantizer) computeMoments() {
	for r := 1; r < wuSideLength; r++ {
		var area, areaR, areaG, areaB, area2 [wuSideLength]float64
		for g := 1; g < wuSideLength; g++ {
			var line, lineR, lineG, lineB, line2 float64
			for b := 1; b < wuSideLength; b++ {
				index := wuIndex(r, g, b)
				line += q.weights[index]
				lineR += q.momentsR[index]
				lineG += q.momentsG[index]
				lineB += q.momentsB[index]
				line2 += q.moments[index]
				area[b] += line
				areaR[b] += lineR
				areaG[b] += lineG
				areaB[b] += lineB
				area2[b] += line2
				previousIndex := wuIndex(r-1, g, b)
				q.weights[index] = q.weights[previousIndex] + area[b]
				q.momentsR[index] = q.momentsR[previousIndex] + areaR[b]
				q.momentsG[index] = q.momentsG[previousIndex] + areaG[b]
				q.momentsB[index] = q.momentsB[previousIndex] + areaB[b]
				q.moments[index] = q.moments[previousIndex] + area2[b]
			}
		}
	}
}

func (q *wuQuantizer) createBoxes(maxColors int) int {
	q.cubes = make([]wuBox, maxColors)
	volumeVariance := make([]float64, maxColors)
	q.cubes[0] = wuBox{r1: wuSideLength - 1, g1: wuSideLength - 1, b1: wuSideLength - 1}
	generatedColorCount := maxColors
	next := 0
	for i := 1; i < maxColors; i++ {
		if q.cut(&q.cubes[next], &q.cubes[i]) {
			if q.cubes[next].vol > 1 {
				volumeVariance[next] = q.variance(&q.cubes[next])
			} else {
				volumeVariance[next] = 0
			}
			if q.cubes[i].vol > 1 {
				volumeVariance[i] = q.variance(&q.cubes[i])
			} else {
				volumeVariance[i] = 0
			}
		} else {
			volumeVariance[next] = 0
			i--
		}
		next = 0
		temp := volumeVariance[0]
		for j := 1; j <= i; j++ {
			if volumeVariance[j] > temp {
				temp = volumeVariance[j]
				next = j
			}
		}
		if temp <= 0 {
			generatedColorCount = i + 1
			break
		}
	}
	return generatedColorCount
}

func (q *wuQuantizer) createResult(colorCount int) []uint32 {
	var colors []uint32
	for i := 0; i < colorCount; i++ {
		cube := &q.cubes[i]
		weight := wuVolume(cube, q.weights)
		if weight > 0 {
			r := uint32(int64(jsRound(wuVolume(cube, q.momentsR) / weight)))
			g := uint32(int64(jsRound(wuVolume(cube, q.momentsG) / weight)))
			b := uint32(int64(jsRound(wuVolume(cube, q.momentsB) / weight)))
			colors = append(colors, 0xFF000000|(r&0xff)<<16|(g&0xff)<<8|b&0xff)
		}
	}
	return colors
}

func (q *wuQuantizer) variance(cube *wuBox) float64 {
	dr := wuVolume(cube, q.momentsR)
	dg := wuVolume(cube, q.momentsG)
	db := wuVolume(cube, q.momentsB)
	m := q.moments
	xx := m[wuIndex(cube.r1, cube.g1, cube.b1)] -
		m[wuIndex(cube.r1, cube.g1, cube.b0)] -
		m[wuIndex(cube.r1, cube.g0, cube.b1)] +
		m[wuIndex(cube.r1, cube.g0, cube.b0)] -
		m[wuIndex(cube.r0, cube.g1, cube.b1)] +
		m[wuIndex(cube.r0, cube.g1, cube.b0)] +
		m[wuIndex(cube.r0, cube.g0, cube.b1)] -
		m[wuIndex(cube.r0, cube.g0, cube.b0)]
	hypotenuse := float64(dr*dr) + float64(dg*dg) + float64(db*db)
	volume := wuVolume(cube, q.weights)
	return xx - hypotenuse/volume
}

func (q *wuQuantizer) cut(one, two *wuBox) bool {
	wholeR := wuVolume(one, q.momentsR)
	wholeG := wuVolume(one, q.momentsG)
	wholeB := wuVolume(one, q.momentsB)
	wholeW := wuVolume(one, q.weights)
	cutR, maxR := q.maximize(one, wuRed, one.r0+1, one.r1, wholeR, wholeG, wholeB, wholeW)
	cutG, maxG := q.maximize(one, wuGreen, one.g0+1, one.g1, wholeR, wholeG, wholeB, wholeW)
	cutB, maxB := q.maximize(one, wuBlue, one.b0+1, one.b1, wholeR, wholeG, wholeB, wholeW)
	var direction wuDirection
	if maxR >= maxG && maxR >= maxB {
		if cutR < 0 {
			return false
		}
		direction = wuRed
	} else if maxG >= maxR && maxG >= maxB {
		direction = wuGreen
	} else {
		direction = wuBlue
	}
	two.r1 = one.r1
	two.g1 = one.g1
	two.b1 = one.b1
	switch direction {
	case wuRed:
		one.r1 = cutR
		two.r0 = one.r1
		two.g0 = one.g0
		two.b0 = one.b0
	case wuGreen:
		one.g1 = cutG
		two.r0 = one.r0
		two.g0 = one.g1
		two.b0 = one.b0
	case wuBlue:
		one.b1 = cutB
		two.r0 = one.r0
		two.g0 = one.g0
		two.b0 = one.b1
	}
	one.vol = (one.r1 - one.r0) * (one.g1 - one.g0) * (one.b1 - one.b0)
	two.vol = (two.r1 - two.r0) * (two.g1 - two.g0) * (two.b1 - two.b0)
	return true
}

func (q *wuQuantizer) maximize(cube *wuBox, direction wuDirection, first, last int, wholeR, wholeG, wholeB, wholeW float64) (cut int, max float64) {
	bottomR := wuBottom(cube, direction, q.momentsR)
	bottomG := wuBottom(cube, direction, q.momentsG)
	bottomB := wuBottom(cube, direction, q.momentsB)
	bottomW := wuBottom(cube, direction, q.weights)
	max = 0.0
	cut = -1
	for i := first; i < last; i++ {
		halfR := bottomR + wuTop(cube, direction, i, q.momentsR)
		halfG := bottomG + wuTop(cube, direction, i, q.momentsG)
		halfB := bottomB + wuTop(cube, direction, i, q.momentsB)
		halfW := bottomW + wuTop(cube, direction, i, q.weights)
		if halfW == 0 {
			continue
		}
		tempNumerator := float64(halfR*halfR) + float64(halfG*halfG) + float64(halfB*halfB)
		tempDenominator := halfW
		temp := tempNumerator / tempDenominator
		halfR = wholeR - halfR
		halfG = wholeG - halfG
		halfB = wholeB - halfB
		halfW = wholeW - halfW
		if halfW == 0 {
			continue
		}
		tempNumerator = float64(halfR*halfR) + float64(halfG*halfG) + float64(halfB*halfB)
		tempDenominator = halfW
		temp += tempNumerator / tempDenominator
		if temp > max {
			max = temp
			cut = i
		}
	}
	return cut, max
}

func wuVolume(cube *wuBox, moment []float64) float64 {
	return moment[wuIndex(cube.r1, cube.g1, cube.b1)] -
		moment[wuIndex(cube.r1, cube.g1, cube.b0)] -
		moment[wuIndex(cube.r1, cube.g0, cube.b1)] +
		moment[wuIndex(cube.r1, cube.g0, cube.b0)] -
		moment[wuIndex(cube.r0, cube.g1, cube.b1)] +
		moment[wuIndex(cube.r0, cube.g1, cube.b0)] +
		moment[wuIndex(cube.r0, cube.g0, cube.b1)] -
		moment[wuIndex(cube.r0, cube.g0, cube.b0)]
}

func wuBottom(cube *wuBox, direction wuDirection, moment []float64) float64 {
	switch direction {
	case wuRed:
		return -moment[wuIndex(cube.r0, cube.g1, cube.b1)] +
			moment[wuIndex(cube.r0, cube.g1, cube.b0)] +
			moment[wuIndex(cube.r0, cube.g0, cube.b1)] -
			moment[wuIndex(cube.r0, cube.g0, cube.b0)]
	case wuGreen:
		return -moment[wuIndex(cube.r1, cube.g0, cube.b1)] +
			moment[wuIndex(cube.r1, cube.g0, cube.b0)] +
			moment[wuIndex(cube.r0, cube.g0, cube.b1)] -
			moment[wuIndex(cube.r0, cube.g0, cube.b0)]
	default:
		return -moment[wuIndex(cube.r1, cube.g1, cube.b0)] +
			moment[wuIndex(cube.r1, cube.g0, cube.b0)] +
			moment[wuIndex(cube.r0, cube.g1, cube.b0)] -
			moment[wuIndex(cube.r0, cube.g0, cube.b0)]
	}
}

func wuTop(cube *wuBox, direction wuDirection, position int, moment []float64) float64 {
	switch direction {
	case wuRed:
		return moment[wuIndex(position, cube.g1, cube.b1)] -
			moment[wuIndex(position, cube.g1, cube.b0)] -
			moment[wuIndex(position, cube.g0, cube.b1)] +
			moment[wuIndex(position, cube.g0, cube.b0)]
	case wuGreen:
		return moment[wuIndex(cube.r1, position, cube.b1)] -
			moment[wuIndex(cube.r1, position, cube.b0)] -
			moment[wuIndex(cube.r0, position, cube.b1)] +
			moment[wuIndex(cube.r0, position, cube.b0)]
	default:
		return moment[wuIndex(cube.r1, cube.g1, position)] -
			moment[wuIndex(cube.r1, cube.g0, position)] -
			moment[wuIndex(cube.r0, cube.g1, position)] +
			moment[wuIndex(cube.r0, cube.g0, position)]
	}
}

// ---------------------------------------------------------------------------
// WSMeans.

const (
	wsmeansMaxIterations       = 10
	wsmeansMinMovementDistance = 3.0
)

func labDistance(from, to *[3]float64) float64 {
	dL := from[0] - to[0]
	dA := from[1] - to[1]
	dB := from[2] - to[2]
	return float64(dL*dL) + float64(dA*dA) + float64(dB*dB)
}

// wsmeansRandom is GoobKit's fixed-seed LCG, identical to the JavaScript's
// (Math.imul is a wrapping 32-bit multiply).
type wsmeansRandom struct{ state int32 }

func (r *wsmeansRandom) next() float64 {
	r.state = (r.state*1103515245 + 12345) & 0x7fffffff
	return float64(r.state) / 0x80000000
}

func quantizeWsmeans(inputPixels []uint32, startingClusters []uint32, maxColors int) []colorCount {
	// Distinct colours in order of first appearance, as the JavaScript's Map.
	indexOf := make(map[uint32]int)
	var points [][3]float64
	var counts []int
	for _, inputPixel := range inputPixels {
		if i, ok := indexOf[inputPixel]; ok {
			counts[i]++
			continue
		}
		indexOf[inputPixel] = len(points)
		points = append(points, labFromArgb(inputPixel))
		counts = append(counts, 1)
	}
	pointCount := len(points)

	clusterCount := min(maxColors, pointCount)
	if len(startingClusters) > 0 {
		clusterCount = min(clusterCount, len(startingClusters))
	}

	rng := wsmeansRandom{state: 0x42688}

	clusters := make([][3]float64, 0, max(len(startingClusters), clusterCount))
	for _, c := range startingClusters {
		clusters = append(clusters, labFromArgb(c))
	}
	additionalClustersNeeded := clusterCount - len(clusters)
	if len(startingClusters) == 0 && additionalClustersNeeded > 0 {
		for i := 0; i < additionalClustersNeeded; i++ {
			l := float64(rng.next() * 100.0)
			a := float64(rng.next()*(100.0-(-100.0)+1)) + -100
			b := float64(rng.next()*(100.0-(-100.0)+1)) + -100
			clusters = append(clusters, [3]float64{l, a, b})
		}
	}

	clusterIndices := make([]int, pointCount)
	for i := range clusterIndices {
		clusterIndices[i] = int(float64(rng.next() * float64(clusterCount)))
	}

	// distanceToIndexMatrix[i][j] is the distance between clusters i and j.
	// The JavaScript also calls Array.prototype.sort() on each row without a
	// comparator, which compares the rows' objects as the identical string
	// "[object Object]" and so leaves every row as it is; nothing to port.
	// The diagonal keeps its initial distance of -1.
	distanceToIndexMatrix := make([][]float64, clusterCount)
	for i := range distanceToIndexMatrix {
		row := make([]float64, clusterCount)
		for j := range row {
			row[j] = -1
		}
		distanceToIndexMatrix[i] = row
	}

	pixelCountSums := make([]int, clusterCount)
	for iteration := 0; iteration < wsmeansMaxIterations; iteration++ {
		for i := 0; i < clusterCount; i++ {
			for j := i + 1; j < clusterCount; j++ {
				distance := labDistance(&clusters[i], &clusters[j])
				distanceToIndexMatrix[j][i] = distance
				distanceToIndexMatrix[i][j] = distance
			}
		}

		pointsMoved := 0
		for i := 0; i < pointCount; i++ {
			point := &points[i]
			previousClusterIndex := clusterIndices[i]
			previousDistance := labDistance(point, &clusters[previousClusterIndex])
			minimumDistance := previousDistance
			newClusterIndex := -1
			for j := 0; j < clusterCount; j++ {
				if distanceToIndexMatrix[previousClusterIndex][j] >= float64(4*previousDistance) {
					continue
				}
				distance := labDistance(point, &clusters[j])
				if distance < minimumDistance {
					minimumDistance = distance
					newClusterIndex = j
				}
			}
			if newClusterIndex != -1 {
				distanceChange := math.Abs(math.Sqrt(minimumDistance) - math.Sqrt(previousDistance))
				if distanceChange > wsmeansMinMovementDistance {
					pointsMoved++
					clusterIndices[i] = newClusterIndex
				}
			}
		}

		if pointsMoved == 0 && iteration != 0 {
			break
		}

		componentASums := make([]float64, clusterCount)
		componentBSums := make([]float64, clusterCount)
		componentCSums := make([]float64, clusterCount)
		for i := range pixelCountSums {
			pixelCountSums[i] = 0
		}
		for i := 0; i < pointCount; i++ {
			clusterIndex := clusterIndices[i]
			point := &points[i]
			count := float64(counts[i])
			pixelCountSums[clusterIndex] += counts[i]
			componentASums[clusterIndex] += float64(point[0] * count)
			componentBSums[clusterIndex] += float64(point[1] * count)
			componentCSums[clusterIndex] += float64(point[2] * count)
		}
		for i := 0; i < clusterCount; i++ {
			count := pixelCountSums[i]
			if count == 0 {
				clusters[i] = [3]float64{0, 0, 0}
				continue
			}
			c := float64(count)
			clusters[i] = [3]float64{componentASums[i] / c, componentBSums[i] / c, componentCSums[i] / c}
		}
	}

	var result []colorCount
	seen := make(map[uint32]bool)
	for i := 0; i < clusterCount; i++ {
		count := pixelCountSums[i]
		if count == 0 {
			continue
		}
		possibleNewCluster := argbFromLab(clusters[i][0], clusters[i][1], clusters[i][2])
		if seen[possibleNewCluster] {
			continue
		}
		seen[possibleNewCluster] = true
		result = append(result, colorCount{possibleNewCluster, count})
	}
	return result
}
