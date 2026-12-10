package graphics

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/helwan-linux/helwan-penguin/internal/world"
)

type enemyPalette struct{ body, head color.RGBA }

func ghostPalette(e world.Enemy) enemyPalette {
	switch e.GhostKind {
	case world.GhostShy:
		return enemyPalette{color.RGBA{150, 185, 245, 255}, color.RGBA{225, 240, 255, 255}}
	case world.GhostBlinker:
		return enemyPalette{color.RGBA{35, 165, 170, 255}, color.RGBA{125, 245, 235, 255}}
	case world.GhostShooter:
		return enemyPalette{color.RGBA{205, 85, 60, 255}, color.RGBA{255, 175, 115, 255}}
	case world.GhostBoss:
		switch e.BossVariant {
		case 11:
			return enemyPalette{color.RGBA{20, 105, 165, 255}, color.RGBA{110, 225, 255, 255}}
		case 12:
			return enemyPalette{color.RGBA{15, 140, 85, 255}, color.RGBA{110, 255, 170, 255}}
		}
		return enemyPalette{color.RGBA{95, 40, 150, 255}, color.RGBA{190, 120, 255, 255}}
	}
	if e.Boss {
		return enemyPalette{color.RGBA{90, 35, 145, 255}, color.RGBA{180, 105, 255, 255}}
	}
	return enemyPalette{color.RGBA{115, 55, 175, 255}, color.RGBA{190, 135, 255, 255}}
}

func basicPalette(e world.Enemy) enemyPalette {
	switch e.Kind {
	case world.EnemyRunner:
		return enemyPalette{color.RGBA{215, 75, 45, 255}, color.RGBA{250, 115, 55, 255}}
	case world.EnemyFlyer:
		return enemyPalette{color.RGBA{45, 125, 190, 255}, color.RGBA{75, 185, 235, 255}}
	case world.EnemyArmored:
		return enemyPalette{color.RGBA{85, 95, 105, 255}, color.RGBA{155, 165, 175, 255}}
	}
	return enemyPalette{color.RGBA{190, 55, 65, 255}, color.RGBA{220, 75, 80, 255}}
}

// DrawEnemy draws any enemy, ghost, boss or stone.
func DrawEnemy(screen *ebiten.Image, e world.Enemy, cameraX float64) {
	if !e.Active {
		return
	}

	x := e.X - cameraX
	if x < -e.Width-40 || x > 1000 {
		return
	}

	// Classic ghosts are completely invisible while intangible.
	if e.Ghost && e.Invisible && e.GhostKind != world.GhostBlinker {
		return
	}

	// The green stone left by a defeated world-nine ghost.
	if e.Stone {
		drawStone(screen, x, e)
		return
	}

	var pal enemyPalette
	if e.Ghost {
		pal = ghostPalette(e)
	} else {
		pal = basicPalette(e)
	}

	if e.HitFlash > 0 {
		pal = enemyPalette{color.RGBA{255, 255, 255, 255}, color.RGBA{255, 240, 120, 255}}
	}

	alpha := e.Alpha
	if alpha <= 0 {
		alpha = 1
	}

	style := GhostStyle{Body: pal.body, Head: pal.head, Alpha: alpha, Phase: e.Phase}
	ex, ey := x, e.Y

	if e.Direction != 0 {
		style.Look = e.Direction
	}

	switch {
	case e.GhostKind == world.GhostShy && e.Ghost:
		if e.Frozen {
			style.Mood = moodShy
		} else {
			style.Mood = moodAngry
		}
	case e.GhostKind == world.GhostBlinker && e.Ghost:
		if e.Invisible {
			// Warning: a faint ghost with a ring shows where it will appear.
			pulse := 0.5 + 0.5*math.Sin(animFrame*0.5)
			style.Alpha = 0.18 + 0.12*pulse
			cx, cy := x+e.Width/2, e.Y+e.Height/2
			glow(screen, cx, cy, e.Width*1.1, pal.head, 0.6*alpha)
		}
		style.Mood = moodNormal
	case e.GhostKind == world.GhostShooter && e.Ghost:
		style.Mood = moodAngry
		if e.Cooldown > 0 && e.Cooldown < 32 {
			r := float64(32-e.Cooldown) / 32 * 6
			mx := x + e.Width*0.5 + e.Direction*e.Width*0.1
			glow(screen, mx, e.Y+e.Height*0.62, 18, color.RGBA{225, 60, 190, 255}, 0.8)
			circle(screen, mx, e.Y+e.Height*0.62, r, color.RGBA{255, 210, 245, 255})
		}
	case e.GhostKind == world.GhostBoss && e.Ghost:
		style.Mood = moodAngry
		switch e.Mode {
		case world.BossModeTelegraph:
			// Shake and flash before the dive.
			ex += math.Sin(animFrame*2.4) * 3
			if int(animFrame)%6 < 3 {
				style.Body = color.RGBA{255, 90, 90, 255}
			}
			DrawText(screen, "!", x+e.Width/2-8, e.Y-34, 3, color.RGBA{255, 80, 80, 255})
		case world.BossModeStunned:
			style.Mood = moodDizzy
		}
		pulse := 0.8 + 0.2*math.Sin(animFrame*0.08)
		glow(screen, ex+e.Width/2, e.Y+e.Height/2, e.Width*1.15*pulse, pal.head, 0.55)
	case e.Boss:
		style.Mood = moodAngry
		glow(screen, ex+e.Width/2, e.Y+e.Height/2, e.Width*1.05, pal.head, 0.4)
	case !e.Ghost:
		style.Mood = moodAngry
	}

	DrawGhostEx(screen, ex, ey, e.Width, e.Height, style)

	// Extras for non-ghost kinds.
	if !e.Ghost {
		switch e.Kind {
		case world.EnemyArmored:
			metal := color.RGBA{175, 185, 200, 255}
			rect(screen, ex+e.Width*0.12, ey+e.Height*0.04, e.Width*0.76, e.Height*0.2, metal)
			rect(screen, ex+e.Width*0.44, ey-2, e.Width*0.12, e.Height*0.14, color.RGBA{225, 230, 240, 255})
		case world.EnemyFlyer:
			flap := math.Sin(animFrame*0.35+e.Phase) * 6
			wing := color.RGBA{190, 235, 255, 200}
			circle(screen, ex-3, ey+e.Height*0.35-flap*0.4, 7, wing)
			circle(screen, ex+e.Width+3, ey+e.Height*0.35-flap*0.4, 7, wing)
		}
	}

	if e.Boss && !e.Ghost {
		drawCrown(screen, ex+e.Width/2, ey+e.Height*0.02)
	}
	if e.GhostKind == world.GhostBoss && e.Ghost {
		drawCrown(screen, ex+e.Width/2, ey-2)
		if e.Mode == world.BossModeStunned {
			for i := 0; i < 3; i++ {
				a := animFrame*0.18 + float64(i)*2.09
				circle(screen, ex+e.Width/2+math.Cos(a)*e.Width*0.4, ey-10+math.Sin(a)*4, 3.2, color.RGBA{255, 230, 90, 255})
			}
		}
	}

	// Small health bar for damaged enemies (bosses use the HUD bar).
	if !e.Boss && e.MaxHealth > 1 && e.Health < e.MaxHealth && e.Health > 0 {
		bw := e.Width
		rect(screen, ex, ey-9, bw, 4, color.RGBA{20, 20, 30, 200})
		rect(screen, ex, ey-9, bw*float64(e.Health)/float64(e.MaxHealth), 4, color.RGBA{255, 90, 90, 255})
	}
}

func drawCrown(screen *ebiten.Image, cx, top float64) {
	gold := color.RGBA{255, 205, 50, 255}
	rect(screen, cx-14, top-2, 28, 7, gold)
	for i := -1; i <= 1; i++ {
		triangleUp(screen, cx+float64(i)*10, top-11, 9, 10, gold)
		circle(screen, cx+float64(i)*10, top-12, 2, color.RGBA{255, 90, 110, 255})
	}
}

func drawStone(screen *ebiten.Image, x float64, e world.Enemy) {
	rect(screen, x, e.Y, e.Width, e.Height, color.RGBA{25, 145, 55, 255})
	if e.Width > 8 && e.Height > 8 {
		rect(screen, x+4, e.Y+4, e.Width-8, e.Height-8, color.RGBA{100, 220, 100, 255})
	}
	glow(screen, x+e.Width/2, e.Y+e.Height/2, 26, color.RGBA{60, 255, 100, 255}, 0.45)
	ebitenutil.DebugPrintAt(screen, "!", int(x+e.Width/2-3), int(e.Y-14))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}

	if n < 0 {
		return "-" + itoa(-n)
	}

	var b [20]byte
	i := len(b)

	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}

	return string(b[i:])
}
