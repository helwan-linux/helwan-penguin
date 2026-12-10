package graphics

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Ghost moods.
const (
	moodNormal = iota
	moodAngry
	moodShy
	moodDizzy
)

// GhostStyle describes how a ghost is drawn.
type GhostStyle struct {
	Body, Head color.RGBA
	Alpha      float64
	Look       float64 // -1..1: where the eyes are looking
	Mood       int
	Phase      float64
}

// DrawGhostEx draws a ghost whose top-left hitbox corner is x, y.
func DrawGhostEx(screen *ebiten.Image, x, y, width, height float64, st GhostStyle) {
	if width <= 0 || height <= 0 {
		return
	}
	if st.Alpha <= 0 {
		return
	}

	body := withAlpha(st.Body, st.Alpha)
	head := withAlpha(st.Head, st.Alpha)
	w, h := width, height

	// Ground shadow.
	circle(screen, x+w*0.5, y+h*0.97, w*0.36, color.RGBA{0, 0, 0, uint8(40 * st.Alpha)})

	// Body: round head, straight sides, wavy hem.
	circle(screen, x+w*0.5, y+h*0.34, w*0.48, body)
	rect(screen, x+w*0.02, y+h*0.34, w*0.96, h*0.46, body)

	for i := 0; i < 3; i++ {
		wave := math.Sin(animFrame*0.15+st.Phase+float64(i)*1.7) * h * 0.035
		circle(screen, x+w*(0.2+0.3*float64(i)), y+h*0.80+wave, w*0.18, body)
	}

	// Highlight.
	circle(screen, x+w*0.34, y+h*0.2, math.Max(1.2, w*0.1), head)
	circle(screen, x+w*0.5, y+h*0.17, math.Max(1, w*0.07), withAlpha(st.Head, st.Alpha*0.7))

	eyeY := y + h*0.43
	eyeR := math.Max(1.6, w*0.085)
	look := st.Look * eyeR * 0.45

	switch st.Mood {
	case moodShy:
		// Hands cover the eyes, cheeks glow.
		for _, ex := range []float64{0.35, 0.65} {
			circle(screen, x+w*ex, eyeY, eyeR*1.9, head)
			circle(screen, x+w*ex, eyeY, eyeR*1.2, withAlpha(st.Body, st.Alpha*0.8))
		}
		rect(screen, x+w*0.42, y+h*0.6, w*0.16, 1.5, withAlpha(color.RGBA{45, 20, 40, 255}, st.Alpha))

	case moodDizzy:
		for _, ex := range []float64{0.35, 0.65} {
			circle(screen, x+w*ex, eyeY, eyeR*1.6, withAlpha(color.RGBA{255, 255, 255, 255}, st.Alpha))
			a := animFrame*0.3 + ex*7
			circle(screen, x+w*ex+math.Cos(a)*eyeR*0.6, eyeY+math.Sin(a)*eyeR*0.6,
				eyeR*0.55, withAlpha(color.RGBA{25, 30, 55, 255}, st.Alpha))
		}
		rect(screen, x+w*0.4, y+h*0.6, w*0.2, 2, withAlpha(color.RGBA{45, 20, 40, 255}, st.Alpha))

	default:
		for _, ex := range []float64{0.35, 0.65} {
			circle(screen, x+w*ex, eyeY, eyeR*1.7, withAlpha(color.RGBA{250, 250, 255, 255}, st.Alpha))
			circle(screen, x+w*ex+look, eyeY, eyeR*1.0, withAlpha(color.RGBA{25, 30, 55, 255}, st.Alpha))
			circle(screen, x+w*ex+look+eyeR*0.3, eyeY-eyeR*0.35, eyeR*0.38, withAlpha(color.RGBA{255, 255, 255, 255}, st.Alpha))
		}

		if st.Mood == moodAngry {
			dark := withAlpha(color.RGBA{30, 15, 40, 255}, st.Alpha)
			// Slanted brows built from three short rects each.
			for k := 0.0; k < 3; k++ {
				rect(screen, x+w*0.22+k*w*0.06, eyeY-eyeR*2.9+k*eyeR*0.7, w*0.08, eyeR*0.9, dark)
				rect(screen, x+w*0.78-w*0.08-k*w*0.06, eyeY-eyeR*2.9+k*eyeR*0.7, w*0.08, eyeR*0.9, dark)
			}
			rect(screen, x+w*0.38, y+h*0.58, w*0.24, math.Max(2, h*0.06), dark)
			rect(screen, x+w*0.42, y+h*0.58, w*0.04, math.Max(2, h*0.06)+1.5, withAlpha(color.RGBA{255, 255, 255, 255}, st.Alpha))
			rect(screen, x+w*0.54, y+h*0.58, w*0.04, math.Max(2, h*0.06)+1.5, withAlpha(color.RGBA{255, 255, 255, 255}, st.Alpha))
		} else {
			circle(screen, x+w*0.5, y+h*0.58, math.Max(1, w*0.035), withAlpha(color.RGBA{45, 20, 40, 255}, st.Alpha))
			// Cheeks.
			cheek := withAlpha(color.RGBA{255, 130, 170, 170}, st.Alpha)
			circle(screen, x+w*0.21, y+h*0.55, math.Max(1, w*0.045), cheek)
			circle(screen, x+w*0.79, y+h*0.55, math.Max(1, w*0.045), cheek)
		}
	}
}

// DrawGhost draws a plain ghost (kept for simple callers).
func DrawGhost(screen *ebiten.Image, x, y, width, height float64, body, head color.RGBA) {
	DrawGhostEx(screen, x, y, width, height, GhostStyle{Body: body, Head: head, Alpha: 1})
}
