package graphics

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// animFrame is the global animation clock, set once per frame by the game.
var animFrame float64

// SetFrame sets the animation clock used by animated drawing code.
func SetFrame(frame float64) { animFrame = frame }

// withAlpha scales a colour by alpha (colours are premultiplied).
func withAlpha(c color.RGBA, a float64) color.RGBA {
	if a >= 1 {
		return c
	}
	if a <= 0 {
		return color.RGBA{}
	}
	return color.RGBA{
		R: uint8(float64(c.R) * a),
		G: uint8(float64(c.G) * a),
		B: uint8(float64(c.B) * a),
		A: uint8(float64(c.A) * a),
	}
}

// glow draws a soft glow made of stacked translucent circles.
func glow(s *ebiten.Image, x, y, radius float64, c color.RGBA, strength float64) {
	for i := 0; i < 4; i++ {
		t := float64(i+1) / 4
		r := radius * (1.05 - t*0.75)
		a := strength * t * 0.35
		vector.DrawFilledCircle(s, float32(x), float32(y), float32(r),
			withAlpha(c, a), false)
	}
}

func rect(s *ebiten.Image, x, y, w, h float64, c color.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	vector.DrawFilledRect(s, float32(x), float32(y), float32(w), float32(h), c, false)
}

func circle(s *ebiten.Image, x, y, r float64, c color.Color) {
	if r <= 0 {
		return
	}
	vector.DrawFilledCircle(s, float32(x), float32(y), float32(r), c, true)
}

// triangleUp draws an upward-pointing triangle from horizontal slices.
func triangleUp(s *ebiten.Image, cx, top, w, h float64, c color.Color) {
	slices := int(math.Max(3, math.Min(18, h)))
	for i := 0; i < slices; i++ {
		t := float64(i+1) / float64(slices)
		sw := w * t
		rect(s, cx-sw/2, top+h*float64(i)/float64(slices), sw, h/float64(slices)+1, c)
	}
}

// triangleDown draws a downward-pointing triangle from horizontal slices.
func triangleDown(s *ebiten.Image, cx, top, w, h float64, c color.Color) {
	slices := int(math.Max(3, math.Min(18, h)))
	for i := 0; i < slices; i++ {
		t := 1 - float64(i)/float64(slices)
		sw := w * t
		rect(s, cx-sw/2, top+h*float64(i)/float64(slices), sw, h/float64(slices)+1, c)
	}
}

func lerpColor(a, b color.RGBA, t float64) color.RGBA {
	t = math.Max(0, math.Min(1, t))
	return color.RGBA{
		R: uint8(float64(a.R)*(1-t) + float64(b.R)*t),
		G: uint8(float64(a.G)*(1-t) + float64(b.G)*t),
		B: uint8(float64(a.B)*(1-t) + float64(b.B)*t),
		A: 255,
	}
}

// wrap returns x wrapped into [-margin, period-margin).
func wrap(x, period, margin float64) float64 {
	return math.Mod(math.Mod(x, period)+period, period) - margin
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

var whitePixelImage *ebiten.Image

// whitePixel returns a small white image used as the source of triangle fills.
func whitePixel() *ebiten.Image {
	if whitePixelImage == nil {
		whitePixelImage = ebiten.NewImage(3, 3)
		whitePixelImage.Fill(color.White)
	}
	return whitePixelImage
}

// Fade scales a colour by alpha, keeping it premultiplied.
func Fade(c color.RGBA, a float64) color.RGBA { return withAlpha(c, a) }
