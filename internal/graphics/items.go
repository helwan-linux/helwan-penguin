package graphics

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/helwan-linux/helwan-penguin/internal/world"
)

// PowerupColor is the signature colour of each power-up.
func PowerupColor(kind world.PowerupKind) color.RGBA {
	switch kind {
	case world.PowerupShield:
		return color.RGBA{R: 70, G: 170, B: 255, A: 255}
	case world.PowerupDoubleJump:
		return color.RGBA{R: 90, G: 235, B: 130, A: 255}
	case world.PowerupSpeed:
		return color.RGBA{R: 255, G: 205, B: 60, A: 255}
	default:
		return color.RGBA{R: 255, G: 80, B: 110, A: 255}
	}
}

// DrawHeart draws a small heart centred on x, y.
func DrawHeart(screen *ebiten.Image, x, y, size float64, c color.RGBA) {
	circle(screen, x-size*0.27, y-size*0.12, size*0.31, c)
	circle(screen, x+size*0.27, y-size*0.12, size*0.31, c)
	triangleDown(screen, x, y-size*0.12, size*0.98, size*0.62, c)
}

// drawPowerupIcon draws the symbol of a power-up inside its bubble.
func drawPowerupIcon(screen *ebiten.Image, kind world.PowerupKind, x, y, s float64) {
	white := color.RGBA{255, 255, 255, 255}

	switch kind {
	case world.PowerupShield:
		rect(screen, x-s*0.32, y-s*0.36, s*0.64, s*0.34, white)
		triangleDown(screen, x, y-s*0.06, s*0.64, s*0.44, white)
	case world.PowerupDoubleJump:
		triangleUp(screen, x, y-s*0.42, s*0.62, s*0.34, white)
		triangleUp(screen, x, y-s*0.02, s*0.62, s*0.34, white)
	case world.PowerupSpeed:
		rect(screen, x-s*0.06, y-s*0.42, s*0.22, s*0.3, white)
		rect(screen, x-s*0.22, y-s*0.14, s*0.44, s*0.14, white)
		rect(screen, x-s*0.16, y-s*0.02, s*0.22, s*0.4, white)
	case world.PowerupLife:
		DrawHeart(screen, x, y+s*0.04, s*0.9, white)
	}
}

// DrawPowerup draws a floating power-up bubble.
func DrawPowerup(screen *ebiten.Image, p world.Powerup, cameraX float64) {
	if p.Taken {
		return
	}

	x := p.X - cameraX
	if x < -40 || x > 1000 {
		return
	}

	y := p.Y + math.Sin(animFrame*0.07+p.X*0.01)*4
	c := PowerupColor(p.Kind)

	glow(screen, x, y, 34, c, 0.7)
	circle(screen, x, y, 15, withAlpha(c, 0.55))
	circle(screen, x, y, 12.5, withAlpha(c, 0.9))
	circle(screen, x-4, y-5, 3, color.RGBA{255, 255, 255, 190})
	drawPowerupIcon(screen, p.Kind, x, y, 24)
}

// DrawCheckpoint draws the flag at the middle of a level.
func DrawCheckpoint(screen *ebiten.Image, cp world.Checkpoint, cameraX float64) {
	if !cp.Enabled {
		return
	}

	x := cp.X - cameraX
	if x < -50 || x > 1010 {
		return
	}

	pole := color.RGBA{190, 195, 205, 255}
	flag := color.RGBA{120, 130, 145, 255}
	if cp.Active {
		flag = color.RGBA{70, 220, 120, 255}
		glow(screen, x+10, cp.Y-46, 34, flag, 0.55)
	}

	rect(screen, x-2, cp.Y-62, 4, 62, pole)
	circle(screen, x, cp.Y-63, 4, color.RGBA{255, 225, 110, 255})

	// Waving flag made of vertical strips.
	for i := 0; i < 14; i++ {
		wave := math.Sin(animFrame*0.15+float64(i)*0.5) * 2.5
		h := 22.0 - float64(i)*0.9
		rect(screen, x+2+float64(i), cp.Y-58+wave, 1.4, h, flag)
	}
}

// DrawGoalGlow adds a pulsing aura behind the trophy.
func drawGoalGlow(screen *ebiten.Image, x, y float64) {
	pulse := 0.7 + 0.3*math.Sin(animFrame*0.06)
	glow(screen, x, y, 60*pulse, color.RGBA{255, 210, 70, 255}, 0.55)
}

func projectileColors(kind world.ProjectileKind) (core, edge color.RGBA) {
	switch kind {
	case world.ProjectileFire:
		return color.RGBA{255, 220, 90, 255}, color.RGBA{255, 100, 30, 255}
	case world.ProjectileWater:
		return color.RGBA{200, 240, 255, 255}, color.RGBA{50, 170, 255, 255}
	case world.ProjectileSpirit:
		return color.RGBA{235, 215, 255, 255}, color.RGBA{150, 90, 255, 255}
	case world.ProjectileBubble:
		return color.RGBA{225, 255, 255, 255}, color.RGBA{80, 220, 235, 255}
	case world.ProjectilePlasma:
		return color.RGBA{220, 255, 220, 255}, color.RGBA{40, 235, 120, 255}
	case world.ProjectileOrb:
		return color.RGBA{255, 210, 245, 255}, color.RGBA{225, 60, 190, 255}
	default:
		return color.RGBA{255, 255, 255, 255}, color.RGBA{150, 200, 245, 255}
	}
}

// ProjectileColor returns the main colour of a projectile (for particles).
func ProjectileColor(kind world.ProjectileKind) color.RGBA {
	_, edge := projectileColors(kind)
	return edge
}

// DrawProjectile draws a player or hostile projectile.
func DrawProjectile(screen *ebiten.Image, p world.Projectile, cameraX float64) {
	if !p.Active {
		return
	}

	x := p.X - cameraX
	if x < -30 || x > 990 {
		return
	}

	core, edge := projectileColors(p.Kind)
	cx, cy := x+p.Width/2, p.Y+p.Height/2

	switch p.Kind {
	case world.ProjectileOrb:
		pulse := 1 + 0.18*math.Sin(animFrame*0.4+p.X*0.05)
		glow(screen, cx, cy, 22*pulse, edge, 0.8)
		circle(screen, cx, cy, 7.5*pulse, edge)
		circle(screen, cx, cy, 4.2*pulse, core)

	case world.ProjectileBubble:
		glow(screen, cx, cy, 20, edge, 0.5)
		circle(screen, cx, cy, 8, withAlpha(edge, 0.55))
		circle(screen, cx-2.5, cy-2.5, 2.4, color.RGBA{255, 255, 255, 230})

	case world.ProjectileSnow:
		glow(screen, cx, cy, 18, edge, 0.4)
		circle(screen, cx, cy, 6.5, core)
		circle(screen, cx+1.5, cy+1.5, 3, edge)

	case world.ProjectilePlasma:
		dir := 1.0
		if p.VX < 0 {
			dir = -1
		}
		glow(screen, cx, cy, 24, edge, 0.7)
		rect(screen, cx-9, cy-2.5, 18, 5, edge)
		rect(screen, cx-6, cy-1.2, 12, 2.4, core)
		circle(screen, cx+dir*9, cy, 3.5, core)

	default: // fire, water, spirit
		glow(screen, cx, cy, 24, edge, 0.7)
		circle(screen, cx, cy, 7.5, edge)
		circle(screen, cx, cy, 4.5, core)
	}
}

// DrawShieldAura draws the protective bubble around the penguin.
func DrawShieldAura(screen *ebiten.Image, px, py float64) {
	cx, cy := px+15, py+20
	c := color.RGBA{90, 190, 255, 255}
	glow(screen, cx, cy, 42, c, 0.55)
	circle(screen, cx, cy, 28, withAlpha(c, 0.18))
	for i := 0; i < 14; i++ {
		a := animFrame*0.05 + float64(i)*2*math.Pi/14
		circle(screen, cx+math.Cos(a)*27, cy+math.Sin(a)*27, 1.6, color.RGBA{225, 245, 255, 235})
	}
}
