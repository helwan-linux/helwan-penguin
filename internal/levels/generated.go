package levels

import (
	"math"
	"math/rand"
)

// Hard-mode player physics. A layout that is reachable with these numbers
// is reachable in every difficulty (see player.SetDifficulty).
const (
	hardJump    = 10.0
	hardGravity = 0.55
	hardSpeed   = 3.2
	playerWidth = 30.0
)

// MaxGap returns the widest edge-to-edge gap a hard-mode player can cross when
// the next platform is `rise` pixels higher (negative values mean lower).
// It returns 0 when the platform is too high to reach at all.
func MaxGap(rise float64) float64 {
	disc := hardJump*hardJump - 2*hardGravity*rise
	if disc < 0 {
		return 0
	}
	airtime := (hardJump + math.Sqrt(disc)) / hardGravity
	return playerWidth + airtime*hardSpeed
}

type worldStyle struct {
	count            int     // platforms in stage 1
	extraPerStage    float64 // platforms added each stage
	minW, maxW       float64 // platform width range in stage 1
	shrinkPerStage   float64 // width removed each stage
	gapStart, gapEnd float64 // fraction of MaxGap used (stage 1 -> stage 5)
	maxRise, maxDrop float64
	minY, maxY       float64
}

var generatedStyles = map[int]worldStyle{
	// Haunted Mansion: roomy platforms, calm vertical changes.
	10: {count: 10, extraPerStage: 0.8, minW: 120, maxW: 175, shrinkPerStage: 8,
		gapStart: 0.34, gapEnd: 0.52, maxRise: 44, maxDrop: 70, minY: 190, maxY: 415},
	// Drowned Abyss: floaty gravity allows bigger vertical swings.
	11: {count: 10, extraPerStage: 0.9, minW: 105, maxW: 150, shrinkPerStage: 8,
		gapStart: 0.38, gapEnd: 0.58, maxRise: 54, maxDrop: 90, minY: 160, maxY: 420},
	// Helwan Core: narrow platforms, long jumps, the final exam.
	12: {count: 12, extraPerStage: 1.0, minW: 90, maxW: 130, shrinkPerStage: 7,
		gapStart: 0.42, gapEnd: 0.64, maxRise: 52, maxDrop: 85, minY: 165, maxY: 420},
}

// generateRoute builds a deterministic platform route for worlds 10-12.
func generateRoute(worldNumber, stage int) []PlatformSpec {
	style, ok := generatedStyles[worldNumber]
	if !ok {
		style = generatedStyles[10]
	}

	rng := rand.New(rand.NewSource(int64(worldNumber)*7919 + int64(stage)*104729 + 13))
	progress := float64(stage-1) / float64(StagesPerWorld-1)

	count := style.count + int(math.Round(style.extraPerStage*float64(stage-1)))
	gapFraction := style.gapStart + (style.gapEnd-style.gapStart)*progress
	shrink := style.shrinkPerStage * float64(stage-1)

	specs := make([]PlatformSpec, 0, count+2)

	// A generous start platform at ground level.
	specs = append(specs, PlatformSpec{X: 0, Y: 438, W: 240})
	x := 240.0
	y := 438.0

	for i := 0; i < count; i++ {
		// Pick the vertical step first; the gap depends on it.
		step := -style.maxRise + rng.Float64()*(style.maxRise+style.maxDrop)
		// Prefer gentle changes: pull large steps toward zero half the time.
		if rng.Intn(2) == 0 {
			step *= 0.5
		}
		ny := y + step
		if ny < style.minY {
			ny = style.minY + rng.Float64()*20
		}
		if ny > style.maxY {
			ny = style.maxY - rng.Float64()*20
		}
		// Never climb further than the safe rise.
		if y-ny > style.maxRise {
			ny = y - style.maxRise
		}

		rise := y - ny
		limit := MaxGap(rise) * gapFraction
		minGap := math.Max(48, limit*0.55)
		gap := minGap + rng.Float64()*math.Max(0, limit-minGap)

		width := style.minW + rng.Float64()*(style.maxW-style.minW) - shrink
		if width < 72 {
			width = 72
		}

		x += gap
		specs = append(specs, PlatformSpec{
			X: math.Round(x),
			Y: math.Round(ny),
			W: math.Round(width),
		})
		x += width
		y = ny
	}

	// Final platform: back on the ground, wide enough for the goal / boss.
	rise := y - 438.0
	limit := MaxGap(rise) * gapFraction
	gap := math.Max(48, limit*0.8)
	if rise < 0 {
		gap = math.Max(48, MaxGap(0)*gapFraction*0.8)
	}
	specs = append(specs, PlatformSpec{X: math.Round(x + gap), Y: 438, W: 400})

	return specs
}
