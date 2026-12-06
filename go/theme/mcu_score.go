// Ported from Material Color Utilities 0.4.0, Copyright 2021 Google LLC,
// Apache-2.0; see ui/src/lib/mcu/LICENSE. The JavaScript this follows is
// vendored in ui/src/lib/mcu/score/score.js.
//
// See mcu_cam16.go for why products are wrapped in float64(...).

package theme

import (
	"math"
	"sort"
)

const (
	scoreTargetChroma            = 48.0 // A1 chroma
	scoreWeightProportion        = 0.7
	scoreWeightChromaAbove       = 0.3
	scoreWeightChromaBelow       = 0.1
	scoreCutoffChroma            = 5.0
	scoreCutoffExcitedProportion = 0.01
)

type scoreHct struct {
	argb        uint32
	hue, chroma float64
}

// scoreColors is Score.score with filter on. It returns up to desired
// colours, best first, or nil where the JavaScript would fall back to its
// fallback colour (nothing colourful enough).
func scoreColors(colorsToPopulation []colorCount, desired int) []uint32 {
	colorsHct := make([]scoreHct, 0, len(colorsToPopulation))
	// Index 360 is reachable when a hue rounds up to exactly 360.0; the
	// JavaScript array then grows, and the loops below ignore it there too.
	var huePopulation [361]int
	populationSum := 0
	for _, cp := range colorsToPopulation {
		hue, chroma := cam16HueChroma(cp.argb)
		colorsHct = append(colorsHct, scoreHct{cp.argb, hue, chroma})
		huePopulation[int(math.Floor(hue))] += cp.count
		populationSum += cp.count
	}

	var hueExcitedProportions [360]float64
	for hue := 0; hue < 360; hue++ {
		proportion := float64(huePopulation[hue]) / float64(populationSum)
		for i := hue - 14; i < hue+16; i++ {
			neighborHue := sanitizeDegreesInt(i)
			hueExcitedProportions[neighborHue] += proportion
		}
	}

	type scored struct {
		hct   scoreHct
		score float64
	}
	var scoredHct []scored
	for _, hct := range colorsHct {
		hue := sanitizeDegreesInt(int(jsRound(hct.hue)))
		proportion := hueExcitedProportions[hue]
		if hct.chroma < scoreCutoffChroma || proportion <= scoreCutoffExcitedProportion {
			continue
		}
		proportionScore := float64(float64(proportion*100.0) * scoreWeightProportion)
		chromaWeight := scoreWeightChromaAbove
		if hct.chroma < scoreTargetChroma {
			chromaWeight = scoreWeightChromaBelow
		}
		chromaScore := float64((hct.chroma - scoreTargetChroma) * chromaWeight)
		scoredHct = append(scoredHct, scored{hct, proportionScore + chromaScore})
	}
	// Array.prototype.sort is stable; higher scores first.
	sort.SliceStable(scoredHct, func(i, j int) bool { return scoredHct[i].score > scoredHct[j].score })

	var chosenColors []scoreHct
	for differenceDegrees := 90; differenceDegrees >= 15; differenceDegrees-- {
		chosenColors = chosenColors[:0]
		for _, s := range scoredHct {
			duplicateHue := false
			for _, chosen := range chosenColors {
				if hueDifferenceDegrees(s.hct.hue, chosen.hue) < float64(differenceDegrees) {
					duplicateHue = true
					break
				}
			}
			if !duplicateHue {
				chosenColors = append(chosenColors, s.hct)
			}
			if len(chosenColors) >= desired {
				break
			}
		}
		if len(chosenColors) >= desired {
			break
		}
	}

	if len(chosenColors) == 0 {
		return nil
	}
	colors := make([]uint32, len(chosenColors))
	for i, c := range chosenColors {
		colors[i] = c.argb
	}
	return colors
}

// hueDifferenceDegrees is math_utils differenceDegrees.
func hueDifferenceDegrees(a, b float64) float64 {
	return 180.0 - math.Abs(math.Abs(a-b)-180.0)
}
