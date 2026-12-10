package graphics

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/helwan-linux/helwan-penguin/internal/world"
)

// DrawCollectible draws a bobbing, twinkling star coin.
func DrawCollectible(screen *ebiten.Image, c world.Collectible, cameraX float64) {
	if c.Taken {
		return
	}

	x := c.X - cameraX
	if x < -30 || x > 990 {
		return
	}

	t := animFrame*0.08 + c.X*0.013
	y := c.Y + math.Sin(t)*3

	gold := color.RGBA{R: 255, G: 194, B: 40, A: 255}
	light := color.RGBA{R: 255, G: 238, B: 140, A: 255}

	glow(screen, x, y, 20, gold, 0.5)
	circle(screen, x, y, 9, gold)
	circle(screen, x, y, 6, light)
	circle(screen, x-2, y-2, 2, color.RGBA{255, 255, 255, 255})

	// Twinkle.
	k := 0.5 + 0.5*math.Sin(t*1.7)
	rect(screen, x-0.8, y-9-6*k, 1.6, 12*k+2, color.RGBA{255, 250, 210, 220})
	rect(screen, x-9-6*k, y-0.8, 12*k+2, 1.6, color.RGBA{255, 250, 210, 220})
}
