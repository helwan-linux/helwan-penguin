package graphics

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	darkW = 1920
	darkH = 1080
)

var darkImage *ebiten.Image

// darkOverlay builds (once) a big black image with a soft round hole in the
// middle. It is moved so the hole follows the penguin.
func darkOverlay() *ebiten.Image {
	if darkImage != nil {
		return darkImage
	}
	img := image.NewRGBA(image.Rect(0, 0, darkW, darkH))
	const inner, outer = 230.0, 560.0
	for y := 0; y < darkH; y++ {
		for x := 0; x < darkW; x++ {
			d := math.Hypot(float64(x-darkW/2), float64(y-darkH/2))
			t := clamp01((d - inner) / (outer - inner))
			t = t * t * (3 - 2*t)
			img.SetRGBA(x, y, color.RGBA{R: uint8(6 * t), G: 0, B: uint8(16 * t), A: uint8(255 * t)})
		}
	}
	darkImage = ebiten.NewImageFromImage(img)
	return darkImage
}

// DrawWorldOverlay adds the final atmosphere layer of a world: darkness in
// the ghost worlds, water tint in the abyss and scanlines in the core.
// px, py is the penguin's centre on screen.
func DrawWorldOverlay(screen *ebiten.Image, worldNumber, stage int, px, py, frame float64) {
	switch worldNumber {
	case 8, 10:
		strength := 0.42
		if worldNumber == 10 {
			strength = 0.62 + 0.04*float64(stage)
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(px-darkW/2, py-darkH/2)
		op.ColorScale.ScaleAlpha(float32(strength))
		screen.DrawImage(darkOverlay(), op)

	case 11:
		rect(screen, 0, 0, 960, 540, color.RGBA{4, 40, 70, 60})

	case 12:
		for y := 0.0; y < 540; y += 4 {
			rect(screen, 0, y, 960, 1, color.RGBA{0, 0, 0, 34})
		}
		if int(frame)%480 < 7 {
			y := float64((int(frame)/480*97)%480) + 20
			rect(screen, 0, y, 960, 10, color.RGBA{30, 255, 200, 38})
			rect(screen, 12, y+3, 960, 3, color.RGBA{255, 60, 200, 30})
		}
	}
}

// DrawDamageFlash tints the screen red for a moment after a hit.
func DrawDamageFlash(screen *ebiten.Image, strength float64) {
	if strength <= 0 {
		return
	}
	rect(screen, 0, 0, 960, 540, color.RGBA{255, 30, 30, uint8(90 * clamp01(strength))})
}
