package graphics

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

var spriteImage *ebiten.Image

// DrawBigPenguin draws the animated penguin scaled up (title screen).
func DrawBigPenguin(screen *ebiten.Image, cx, cy, scale float64, anim *PenguinAnimation) {
	if spriteImage == nil {
		spriteImage = ebiten.NewImage(48, 56)
	}
	spriteImage.Fill(color.RGBA{})
	DrawPenguin(spriteImage, 9, 9, anim)

	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(cx-24*scale, cy-28*scale)
	screen.DrawImage(spriteImage, op)
}

// DrawBanner draws a centred message card with a title and lines of text.
func DrawBanner(screen *ebiten.Image, title string, lines []string, footer string, accent color.RGBA) {
	h := 110.0 + float64(len(lines))*22
	if footer != "" {
		h += 26
	}
	w := 640.0
	x, y := 480-w/2, 270-h/2

	rect(screen, 0, 0, 960, 540, color.RGBA{0, 0, 8, 140})
	glow(screen, 480, 270, w*0.65, accent, 0.25)
	rect(screen, x-3, y-3, w+6, h+6, withAlpha(accent, 0.55))
	rect(screen, x, y, w, h, color.RGBA{10, 16, 32, 245})
	rect(screen, x, y, w, 5, accent)

	DrawTextCentered(screen, title, 480, y+22, 3, color.RGBA{255, 255, 255, 255})

	ly := y + 78
	for _, l := range lines {
		DrawTextCentered(screen, l, 480, ly, 1, color.RGBA{205, 220, 240, 255})
		ly += 22
	}
	if footer != "" {
		a := 0.55 + 0.45*pulse(0.12)
		DrawTextCentered(screen, footer, 480, y+h-30, 1, withAlpha(accent, a))
	}
}

// DrawOverlay keeps the old three-line overlay API.
func DrawOverlay(screen *ebiten.Image, title, subtitle, footer string) {
	var lines []string
	if subtitle != "" {
		lines = append(lines, subtitle)
	}
	if footer != "" {
		lines = append(lines, footer)
	}
	DrawBanner(screen, title, lines, "", color.RGBA{90, 200, 255, 255})
}

// TitleData is what the title screen needs.
type TitleData struct {
	Level, Unlocked, TotalLevels int
	WorldName, WorldDescription  string
	World                        int
	Difficulty                   string
	Stars                        int
	Muted                        bool
}

// DrawTitle draws the main menu on top of the animated background.
func DrawTitle(screen *ebiten.Image, d TitleData, anim *PenguinAnimation) {
	rect(screen, 0, 0, 960, 540, color.RGBA{0, 6, 20, 120})

	bob := math.Sin(animFrame*0.05) * 6
	glow(screen, 480, 200, 190, color.RGBA{90, 200, 255, 255}, 0.35)
	DrawBigPenguin(screen, 480, 170+bob, 2.8, anim)

	// Title with a colour sweep.
	DrawText(screen, "HELWAN PENGUIN", 480-TextWidth("HELWAN PENGUIN", 5)/2+4, 258, 5, color.RGBA{0, 0, 0, 160})
	DrawText(screen, "HELWAN PENGUIN", 480-TextWidth("HELWAN PENGUIN", 5)/2, 254, 5,
		lerpColor(color.RGBA{150, 225, 255, 255}, color.RGBA{255, 255, 255, 255}, pulse(0.05)))
	DrawTextCentered(screen, itoa(d.TotalLevels)+" LEVELS  -  12 WORLDS  -  GHOSTS, BOSSES & POWER-UPS", 480, 308, 1,
		color.RGBA{255, 215, 110, 255})

	// Level selector card.
	x, y, w, h := 230.0, 336.0, 500.0, 96.0
	rect(screen, x-2, y-2, w+4, h+4, color.RGBA{90, 200, 255, 110})
	rect(screen, x, y, w, h, color.RGBA{10, 16, 32, 235})
	arrowL := color.RGBA{255, 255, 255, 255}
	if d.Level <= 1 {
		arrowL = color.RGBA{80, 90, 110, 255}
	}
	arrowR := color.RGBA{255, 255, 255, 255}
	if d.Level >= d.Unlocked {
		arrowR = color.RGBA{80, 90, 110, 255}
	}
	DrawText(screen, "<", x+18, y+30, 4, arrowL)
	DrawText(screen, ">", x+w-38, y+30, 4, arrowR)
	DrawTextCentered(screen, "LEVEL "+itoa(d.Level), 480, y+10, 2, color.RGBA{255, 255, 255, 255})
	DrawTextCentered(screen, "WORLD "+itoa(d.World)+": "+d.WorldName, 480, y+42, 1, color.RGBA{120, 220, 255, 255})
	DrawTextCentered(screen, d.WorldDescription, 480, y+62, 1, color.RGBA{170, 185, 210, 255})

	// Hints.
	flash := 0.6 + 0.4*pulse(0.1)
	DrawTextCentered(screen, "ENTER: PLAY", 480, 446, 2, withAlpha(color.RGBA{255, 255, 255, 255}, flash))
	DrawTextCentered(screen, "LEFT/RIGHT: choose level   1/2/3: difficulty ("+d.Difficulty+")   N: new game",
		480, 480, 1, color.RGBA{190, 205, 225, 255})
	DrawTextCentered(screen, "H: help   O: about   M: music   ESC: quit   |   Stars: "+itoa(d.Stars)+"   Unlocked: "+itoa(d.Unlocked),
		480, 500, 1, color.RGBA{150, 165, 190, 255})
}

// DrawInfo draws the About and Help pages.
func DrawInfo(screen *ebiten.Image, page string) {
	rect(screen, 0, 0, 960, 540, color.RGBA{0, 0, 8, 170})
	rect(screen, 98, 38, 764, 464, color.RGBA{90, 200, 255, 120})
	rect(screen, 100, 40, 760, 460, color.RGBA{10, 16, 32, 248})

	white := color.RGBA{235, 240, 250, 255}
	dim := color.RGBA{170, 185, 210, 255}
	gold := color.RGBA{255, 215, 110, 255}

	if page == "about" {
		DrawTextCentered(screen, "ABOUT HELWAN PENGUIN", 480, 80, 3, white)
		DrawTextCentered(screen, "A platform game by Helwan Linux", 480, 170, 1, white)
		DrawTextCentered(screen, "Arch Power, Helwan Simplicity", 480, 200, 1, gold)
		DrawTextCentered(screen, "One Human Family, One Open Future.", 480, 230, 1, white)
		DrawTextCentered(screen, "60 levels  -  12 worlds  -  12 bosses", 480, 290, 1, dim)
		DrawTextCentered(screen, "Built with Go and Ebitengine. Every picture is drawn in code.", 480, 320, 1, dim)
	} else {
		DrawTextCentered(screen, "HOW TO PLAY", 480, 56, 3, white)
		rows := [][2]string{
			{"A/D or arrows", "Move"},
			{"Space / Up / W", "Jump (a late jump still works at ledges)"},
			{"F or X", "Fire your weapon: snowball, fire, water, spirit, bubble, plasma"},
			{"Jump on enemies", "Defeat them from above. Chain stomps for a COMBO"},
			{"Ghosts", "Never stomp a ghost - shoot it (3 hits). Touching one hurts"},
			{"Shy ghost", "Freezes while you look at it, chases when you look away"},
			{"Blinking ghost", "Fades out and returns somewhere else - dodge the glow"},
			{"Shooter ghost", "Fires spirit orbs at you"},
			{"Bosses", "Dodge dives and orbs, shoot while they are stunned"},
			{"Power-ups", "Shield, Double Jump, Speed Boost, Extra Attempt"},
			{"Green flag", "Checkpoint: you restart there after losing an attempt"},
			{"P / ESC", "Pause    M: music on/off    1 2 3: difficulty (in menu/pause)"},
		}
		y := 108.0
		for _, r := range rows {
			DrawText(screen, r[0], 124, y, 1, gold)
			DrawText(screen, r[1], 290, y, 1, white)
			y += 27
		}
	}
	DrawTextCentered(screen, "Press ESC or ENTER to return", 480, 468, 1, dim)
}
