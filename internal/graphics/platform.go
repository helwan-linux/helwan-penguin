package graphics

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/helwan-linux/helwan-penguin/internal/world"
)

// DrawPlatform draws one platform with per-world texture and decoration.
func DrawPlatform(screen *ebiten.Image, p world.Platform, cameraX float64, worldNumber int) {
	if p.Broken {
		return
	}

	x := p.X - cameraX
	if x < -p.W || x > 960 {
		return
	}

	ground, top := platformColors(worldNumber)

	switch p.Kind {
	case world.PlatformIce:
		ground = color.RGBA{R: 120, G: 205, B: 238, A: 255}
		top = color.RGBA{R: 235, G: 250, B: 255, A: 255}
	case world.PlatformMoving:
		ground = color.RGBA{R: 130, G: 160, B: 180, A: 255}
		top = color.RGBA{R: 255, G: 220, B: 100, A: 255}
	case world.PlatformCrumbling:
		ground = color.RGBA{R: 155, G: 105, B: 65, A: 255}
		top = color.RGBA{R: 235, G: 165, B: 85, A: 255}
	case world.PlatformConveyor:
		ground = color.RGBA{R: 95, G: 105, B: 115, A: 255}
		top = color.RGBA{R: 245, G: 185, B: 55, A: 255}
	}

	// A crumbling platform shakes once it has been stepped on.
	if p.Kind == world.PlatformCrumbling && p.CrumbleTimer > 0 {
		x += math.Sin(animFrame*2.2) * 1.6
	}

	// Body with a darker lower half so tall platforms read as solid ground.
	rect(screen, x, p.Y, p.W, p.H, ground)
	rect(screen, x, p.Y+36, p.W, p.H, withAlpha(color.RGBA{0, 0, 0, 255}, 0.18))
	rect(screen, x, p.Y+90, p.W, p.H, withAlpha(color.RGBA{0, 0, 0, 255}, 0.22))

	// Brick / strata lines.
	line := withAlpha(color.RGBA{0, 0, 0, 255}, 0.16)
	for yy := p.Y + 18; yy < p.Y+110 && yy < 540; yy += 18 {
		rect(screen, x, yy, p.W, 1, line)
	}
	for xx := 0.0; xx < p.W; xx += 26 {
		off := 0.0
		if int(xx/26)%2 == 1 {
			off = 9
		}
		for yy := p.Y + 6; yy < p.Y+104 && yy < 540; yy += 36 {
			rect(screen, x+xx+off, yy, 1, 12, line)
		}
	}

	// Lit left edge, shaded right edge.
	rect(screen, x, p.Y, 2, math.Min(p.H, 110), withAlpha(color.RGBA{255, 255, 255, 255}, 0.18))
	rect(screen, x+p.W-2, p.Y, 2, math.Min(p.H, 110), withAlpha(color.RGBA{0, 0, 0, 255}, 0.25))

	// Top surface.
	rect(screen, x, p.Y, p.W, 6, top)
	rect(screen, x, p.Y, p.W, 2, withAlpha(color.RGBA{255, 255, 255, 255}, 0.35))

	decoratePlatform(screen, p, x, worldNumber, top)

	switch p.Kind {
	case world.PlatformConveyor:
		// Moving chevrons show the direction of travel.
		off := math.Mod(animFrame*0.8, 16)
		for xx := off - 16; xx < p.W; xx += 16 {
			if xx > 0 && xx < p.W-6 {
				rect(screen, x+xx, p.Y+1, 5, 4, color.RGBA{90, 60, 10, 220})
			}
		}
	case world.PlatformMoving:
		rect(screen, x+4, p.Y+8, 6, 3, color.RGBA{60, 70, 85, 255})
		rect(screen, x+p.W-10, p.Y+8, 6, 3, color.RGBA{60, 70, 85, 255})
	case world.PlatformCrumbling:
		cr := color.RGBA{60, 35, 20, 255}
		for i := 0.0; i < p.W-14; i += 34 {
			rect(screen, x+i+8, p.Y+8, 2, 12, cr)
			rect(screen, x+i+10, p.Y+18, 8, 2, cr)
		}
	}
}

// decoratePlatform adds small details on top of a platform for each world.
func decoratePlatform(screen *ebiten.Image, p world.Platform, x float64, worldNumber int, top color.RGBA) {
	switch worldNumber {
	case 1:
		// Snow bumps.
		for xx := 6.0; xx < p.W-6; xx += 15 {
			circle(screen, x+xx, p.Y, 4+math.Mod(xx*0.37, 3), color.RGBA{245, 252, 255, 255})
		}
	case 2:
		// Grass tufts.
		for xx := 5.0; xx < p.W-5; xx += 9 {
			h := 5 + math.Mod(xx*1.7, 5)
			rect(screen, x+xx, p.Y-h, 2, h, color.RGBA{110, 190, 70, 255})
		}
	case 3:
		// Cooling lava veins.
		for xx := 10.0; xx < p.W-10; xx += 30 {
			c := 0.5 + 0.5*math.Sin(animFrame*0.08+xx)
			rect(screen, x+xx, p.Y+10, 10, 2, withAlpha(color.RGBA{255, 140, 40, 255}, c))
		}
	case 4:
		// Sand ripples.
		for xx := 8.0; xx < p.W-18; xx += 30 {
			rect(screen, x+xx, p.Y+11, 14, 2, color.RGBA{225, 180, 100, 255})
		}
	case 8:
		// Glowing cracks of shadow.
		for xx := 10.0; xx < p.W-10; xx += 38 {
			glow(screen, x+xx, p.Y+3, 11, color.RGBA{90, 220, 255, 255}, 0.5)
		}
	case 9:
		// Embers glowing in the rock.
		for xx := 8.0; xx < p.W-8; xx += 24 {
			c := 0.5 + 0.5*math.Sin(animFrame*0.1+xx)
			circle(screen, x+xx, p.Y+14+math.Mod(xx, 7), 2, withAlpha(color.RGBA{255, 140, 30, 255}, c))
		}
	case 10:
		// Candle stubs and cobwebs.
		for xx := 18.0; xx < p.W-10; xx += 70 {
			rect(screen, x+xx, p.Y-8, 4, 8, color.RGBA{235, 225, 200, 255})
			flick := 1 + 0.25*math.Sin(animFrame*0.3+xx)
			glow(screen, x+xx+2, p.Y-12, 14*flick, color.RGBA{255, 190, 70, 255}, 0.7)
			circle(screen, x+xx+2, p.Y-11, 2.4*flick, color.RGBA{255, 235, 150, 255})
		}
	case 11:
		// Coral and seaweed.
		for xx := 10.0; xx < p.W-10; xx += 26 {
			h := 8 + math.Mod(xx*1.3, 9)
			sway := math.Sin(animFrame*0.05+xx) * 2
			rect(screen, x+xx+sway, p.Y-h, 2, h, color.RGBA{255, 120, 150, 255})
			circle(screen, x+xx+sway+1, p.Y-h, 3, color.RGBA{255, 190, 205, 255})
		}
	case 12:
		// Circuit traces with travelling pulses.
		trace := color.RGBA{40, 170, 120, 255}
		rect(screen, x+6, p.Y+14, p.W-12, 2, trace)
		pulse := math.Mod(animFrame*1.4+p.X*0.3, p.W)
		glow(screen, x+pulse, p.Y+15, 9, color.RGBA{110, 255, 190, 255}, 0.9)
		for xx := 14.0; xx < p.W-10; xx += 32 {
			rect(screen, x+xx, p.Y+16, 2, 10, trace)
			circle(screen, x+xx+1, p.Y+28, 2.2, color.RGBA{110, 255, 190, 255})
		}
	}
	_ = top
}

func platformColors(worldNumber int) (color.RGBA, color.RGBA) {
	switch worldNumber {
	case 2:
		return color.RGBA{R: 58, G: 105, B: 62, A: 255},
			color.RGBA{R: 145, G: 205, B: 105, A: 255}
	case 3:
		return color.RGBA{R: 105, G: 49, B: 45, A: 255},
			color.RGBA{R: 255, G: 125, B: 55, A: 255}
	case 4:
		return color.RGBA{R: 194, G: 151, B: 83, A: 255},
			color.RGBA{R: 255, G: 220, B: 135, A: 255}
	case 5:
		return color.RGBA{R: 65, G: 75, B: 91, A: 255},
			color.RGBA{R: 105, G: 205, B: 220, A: 255}
	case 6:
		return color.RGBA{R: 65, G: 48, B: 105, A: 255},
			color.RGBA{R: 165, G: 125, B: 255, A: 255}
	case 7:
		return color.RGBA{R: 70, G: 35, B: 55, A: 255},
			color.RGBA{R: 255, G: 90, B: 130, A: 255}
	case 8:
		return color.RGBA{R: 38, G: 40, B: 82, A: 255},
			color.RGBA{R: 105, G: 205, B: 255, A: 255}
	case 9:
		return color.RGBA{R: 60, G: 34, B: 32, A: 255},
			color.RGBA{R: 255, G: 120, B: 40, A: 255}
	case 10:
		return color.RGBA{R: 62, G: 40, B: 52, A: 255},
			color.RGBA{R: 190, G: 150, B: 95, A: 255}
	case 11:
		return color.RGBA{R: 20, G: 82, B: 112, A: 255},
			color.RGBA{R: 105, G: 235, B: 215, A: 255}
	case 12:
		return color.RGBA{R: 14, G: 36, B: 38, A: 255},
			color.RGBA{R: 75, G: 255, B: 170, A: 255}
	default:
		return color.RGBA{R: 116, G: 173, B: 194, A: 255},
			color.RGBA{R: 245, G: 252, B: 255, A: 255}
	}
}
