package graphics

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	glyphWidth  = 6
	glyphHeight = 16
)

var textCache = map[string]*ebiten.Image{}

// textImage renders a string once with the built-in debug font and keeps it.
func textImage(text string) *ebiten.Image {
	if img, ok := textCache[text]; ok {
		return img
	}
	if len(textCache) > 300 {
		textCache = map[string]*ebiten.Image{}
	}
	w := len(text)*glyphWidth + 2
	if w < 2 {
		w = 2
	}
	img := ebiten.NewImage(w, glyphHeight)
	ebitenutil.DebugPrintAt(img, text, 0, 0)
	textCache[text] = img
	return img
}

// TextWidth returns the width in pixels of a string at a given scale.
func TextWidth(text string, scale float64) float64 {
	return float64(len(text)*glyphWidth) * scale
}

// DrawText draws scaled, coloured text with its top-left corner at x, y.
func DrawText(screen *ebiten.Image, text string, x, y, scale float64, c color.Color) {
	if text == "" {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterNearest
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	screen.DrawImage(textImage(text), op)
}

// DrawTextShadow draws text with a dark drop shadow.
func DrawTextShadow(screen *ebiten.Image, text string, x, y, scale float64, c color.Color) {
	DrawText(screen, text, x+scale, y+scale, scale, color.RGBA{0, 0, 0, 170})
	DrawText(screen, text, x, y, scale, c)
}

// DrawTextCentered draws text centred horizontally around cx.
func DrawTextCentered(screen *ebiten.Image, text string, cx, y, scale float64, c color.Color) {
	DrawTextShadow(screen, text, cx-TextWidth(text, scale)/2, y, scale, c)
}
