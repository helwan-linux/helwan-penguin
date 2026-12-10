package graphics

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/helwan-linux/helwan-penguin/internal/player"
)

// HUDData is everything the heads-up display shows.
type HUDData struct {
	World, Level, TotalLevels int
	WorldName                 string
	Attempts, MaxAttempts     int
	Stars, Score, Combo       int
	SaveError                 string
	Weapon                    string
	Muted                     bool

	Shield           bool
	DoubleJumpFrames int
	SpeedFrames      int

	Progress float64 // 0..1 through the level

	ShowBoss        bool
	BossName        string
	BossHP, BossMax int
	Difficulty      string
}

func panel(screen *ebiten.Image, x, y, w, h float64, accent color.RGBA) {
	rect(screen, x, y, w, h, color.RGBA{8, 12, 24, 190})
	rect(screen, x, y, w, 2, accent)
	rect(screen, x, y+h-1, w, 1, withAlpha(accent, 0.4))
}

func timerBar(screen *ebiten.Image, x, y float64, frames, max int, c color.RGBA) {
	rect(screen, x, y, 40, 4, color.RGBA{0, 0, 0, 160})
	rect(screen, x, y, 40*clamp01(float64(frames)/float64(max)), 4, c)
}

// DrawHUD draws the top bar, power-up timers, boss bar and progress bar.
func DrawHUD(screen *ebiten.Image, d HUDData) {
	accent := color.RGBA{90, 200, 255, 255}

	// Left panel: world and attempts.
	panel(screen, 10, 10, 330, 54, accent)
	DrawTextShadow(screen, "WORLD "+itoa(d.World)+" - "+d.WorldName, 20, 15, 1, color.RGBA{255, 255, 255, 255})
	DrawText(screen, "LEVEL "+itoa(d.Level)+"/"+itoa(d.TotalLevels)+"  "+d.Difficulty, 20, 31, 1, color.RGBA{170, 190, 215, 255})

	// Attempts as hearts (more than 10 shown as a number).
	if d.MaxAttempts <= 10 {
		for i := 0; i < d.MaxAttempts; i++ {
			c := color.RGBA{70, 70, 90, 255}
			if i < d.Attempts {
				c = color.RGBA{255, 80, 110, 255}
			}
			DrawHeart(screen, 25+float64(i)*19, 55, 14, c)
		}
	} else {
		DrawHeart(screen, 25, 55, 14, color.RGBA{255, 80, 110, 255})
		DrawText(screen, "x"+itoa(d.Attempts), 36, 47, 1, color.RGBA{255, 255, 255, 255})
	}

	// Right panel: stars and score.
	panel(screen, 760, 10, 190, 44, color.RGBA{255, 200, 60, 255})
	circle(screen, 778, 28, 8, color.RGBA{255, 194, 40, 255})
	circle(screen, 778, 28, 5, color.RGBA{255, 238, 140, 255})
	DrawTextShadow(screen, "x "+itoa(d.Stars), 792, 21, 1, color.RGBA{255, 255, 255, 255})
	DrawTextShadow(screen, "SCORE "+itoa(d.Score), 850-float64(len(itoa(d.Score)))*3, 21, 1, color.RGBA{255, 230, 140, 255})
	if d.Combo > 1 {
		DrawTextShadow(screen, "COMBO x"+itoa(d.Combo), 800, 37, 1, color.RGBA{255, 140, 60, 255})
	}

	// Active power-ups.
	px := 14.0
	py := 74.0
	if d.Shield {
		circle(screen, px+10, py+10, 10, color.RGBA{70, 170, 255, 255})
		drawShieldIcon(screen, px+10, py+10)
		px += 30
	}
	if d.DoubleJumpFrames > 0 {
		circle(screen, px+10, py+10, 10, color.RGBA{90, 235, 130, 255})
		triangleUp(screen, px+10, py+3, 10, 6, color.RGBA{255, 255, 255, 255})
		triangleUp(screen, px+10, py+9, 10, 6, color.RGBA{255, 255, 255, 255})
		timerBar(screen, px-10, py+23, d.DoubleJumpFrames, player.DoubleJumpDuration, color.RGBA{90, 235, 130, 255})
		px += 50
	}
	if d.SpeedFrames > 0 {
		circle(screen, px+10, py+10, 10, color.RGBA{255, 205, 60, 255})
		rect(screen, px+9, py+3, 4, 8, color.RGBA{255, 255, 255, 255})
		rect(screen, px+6, py+9, 8, 3, color.RGBA{255, 255, 255, 255})
		rect(screen, px+7, py+11, 4, 8, color.RGBA{255, 255, 255, 255})
		timerBar(screen, px-10, py+23, d.SpeedFrames, player.SpeedBoostDuration, color.RGBA{255, 205, 60, 255})
	}

	// Weapon hint, bottom left.
	DrawTextShadow(screen, "F / X: "+d.Weapon, 14, 516, 1, color.RGBA{200, 215, 235, 255})
	if d.Muted {
		DrawTextShadow(screen, "MUSIC OFF (M)", 800, 516, 1, color.RGBA{200, 140, 140, 255})
	}

	// Level progress bar.
	bx, bw := 330.0, 300.0
	rect(screen, bx, 523, bw, 5, color.RGBA{0, 0, 0, 150})
	rect(screen, bx, 523, bw*clamp01(d.Progress), 5, accent)
	circle(screen, bx+bw*clamp01(d.Progress), 525.5, 5, color.RGBA{255, 255, 255, 255})
	circle(screen, bx+bw, 525.5, 4, color.RGBA{255, 200, 60, 255})

	// Boss health bar.
	if d.ShowBoss && d.BossMax > 0 {
		w := 360.0
		x := 480 - w/2
		panel(screen, x-10, 66, w+20, 34, color.RGBA{255, 80, 110, 255})
		DrawTextCentered(screen, d.BossName, 480, 70, 1, color.RGBA{255, 220, 230, 255})
		rect(screen, x, 88, w, 7, color.RGBA{40, 10, 25, 255})
		frac := clamp01(float64(d.BossHP) / float64(d.BossMax))
		rect(screen, x, 88, w*frac, 7, lerpColor(color.RGBA{255, 60, 60, 255}, color.RGBA{255, 190, 70, 255}, frac))
	}

	if d.SaveError != "" {
		ebitenutil.DebugPrintAt(screen, d.SaveError, 18, 100)
	}
}

func drawShieldIcon(screen *ebiten.Image, x, y float64) {
	white := color.RGBA{255, 255, 255, 255}
	rect(screen, x-5, y-6, 10, 6, white)
	triangleDown(screen, x, y, 10, 8, white)
}

// DrawControls shows the short control hint at the start of a level.
func DrawControls(screen *ebiten.Image) {
	DrawTextShadow(screen, "Move: A/D or arrows | Jump: Space/Up | Fire: F or X | Pause: P",
		260, 516, 1, color.RGBA{200, 215, 235, 255})
}

// pulse returns a slow 0..1 oscillation.
func pulse(speed float64) float64 { return 0.5 + 0.5*math.Sin(animFrame*speed) }
