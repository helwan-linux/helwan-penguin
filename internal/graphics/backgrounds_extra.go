package graphics

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// World 8: Shadow Realm
// ---------------------------------------------------------------------------

func drawShadowRealm(screen *ebiten.Image, cx, f float64) {
	drawGradientColors(screen, color.RGBA{4, 5, 22, 255}, color.RGBA{34, 22, 78, 255})
	drawSpace(screen, cx)

	// Pale ringed moon.
	glow(screen, 760, 120, 120, color.RGBA{120, 150, 255, 255}, 0.4)
	circle(screen, 760, 120, 44, color.RGBA{205, 215, 255, 255})
	circle(screen, 748, 108, 9, color.RGBA{170, 180, 235, 255})

	// Leaning tombstones and dead trees at two depths.
	for layer := 0; layer < 2; layer++ {
		par := 0.14 + 0.16*float64(layer)
		col := color.RGBA{uint8(16 + layer*10), uint8(14 + layer*8), uint8(40 + layer*14), 255}
		for i := 0; i < 11; i++ {
			x := wrap(float64(i)*121+float64(layer)*57-cx*par, 1330, 80)
			h := 46.0 + float64((i*29+layer*13)%36)
			base := 478.0 - float64(layer)*10
			rect(screen, x, base-h, 30, h, col)
			circle(screen, x+15, base-h, 15, col)
			if i%3 == 0 {
				rect(screen, x+13, base-h-24, 4, 24, col)
				rect(screen, x+6, base-h-16, 18, 4, col)
			}
		}
	}

	rect(screen, 0, 478, 960, 62, color.RGBA{14, 12, 36, 255})
	drawFog(screen, f, color.RGBA{150, 140, 230, 255}, 0.10, 400)
}

// ---------------------------------------------------------------------------
// World 9: Volcanic Fury
// ---------------------------------------------------------------------------

func drawVolcanicFury(screen *ebiten.Image, cx, f float64) {
	drawGradientColors(screen, color.RGBA{32, 8, 12, 255}, color.RGBA{225, 80, 22, 255})
	glow(screen, 480, 470, 520, color.RGBA{255, 120, 30, 255}, 0.5)
	drawVolcano(screen, cx)
	// Lava glow pulsing along the horizon.
	pulse := 0.5 + 0.5*math.Sin(f*0.04)
	rect(screen, 0, 478, 960, 62, withAlpha(color.RGBA{255, 120, 30, 255}, 0.35+0.2*pulse))
	drawFog(screen, f, color.RGBA{60, 40, 45, 255}, 0.28, 140)
}

// ---------------------------------------------------------------------------
// World 10: Haunted Mansion
// ---------------------------------------------------------------------------

func drawMansion(screen *ebiten.Image, cx, f float64) {
	drawGradientColors(screen, color.RGBA{9, 5, 26, 255}, color.RGBA{62, 28, 74, 255})

	// Moon with halo.
	glow(screen, 730, 105, 130, color.RGBA{190, 170, 255, 255}, 0.55)
	circle(screen, 730, 105, 48, color.RGBA{238, 232, 212, 255})
	circle(screen, 716, 95, 10, color.RGBA{214, 208, 190, 255})
	circle(screen, 748, 120, 7, color.RGBA{214, 208, 190, 255})

	// Drifting clouds.
	for i := 0; i < 5; i++ {
		x := wrap(float64(i)*330+f*0.12-cx*0.03, 1500, 250)
		y := 70 + float64(i%3)*55
		c := color.RGBA{30, 18, 52, 255}
		circle(screen, x, y, 34, c)
		circle(screen, x+36, y+8, 28, c)
		circle(screen, x-34, y+10, 26, c)
		rect(screen, x-36, y+6, 74, 30, c)
	}

	// Distant manor silhouettes.
	for i := 0; i < 3; i++ {
		bx := wrap(float64(i)*640-cx*0.12, 1920, 320)
		drawManor(screen, bx, 420, f, float64(i))
	}

	// Gnarled dead trees.
	tree := color.RGBA{18, 10, 30, 255}
	for i := 0; i < 8; i++ {
		x := wrap(float64(i)*190+60-cx*0.3, 1520, 90)
		h := 120.0 + float64((i*37)%70)
		rect(screen, x, 478-h, 9, h, tree)
		for k := 0; k < 6; k++ {
			rect(screen, x+9+float64(k)*5, 478-h*0.8-float64(k)*6, 5, 4, tree)
			rect(screen, x-float64(k)*5-5, 478-h*0.6-float64(k)*5, 5, 4, tree)
		}
	}

	rect(screen, 0, 478, 960, 62, color.RGBA{16, 9, 28, 255})
	drawFog(screen, f, color.RGBA{190, 170, 235, 255}, 0.13, 395)
}

func drawManor(screen *ebiten.Image, bx, baseY, f, seed float64) {
	sil := color.RGBA{24, 14, 42, 255}
	rect(screen, bx, baseY-130, 270, 130, sil)
	rect(screen, bx-24, baseY-200, 74, 200, sil)
	triangleUp(screen, bx+13, baseY-262, 110, 66, sil)
	rect(screen, bx+230, baseY-170, 60, 170, sil)
	triangleUp(screen, bx+260, baseY-228, 92, 60, sil)
	triangleUp(screen, bx+135, baseY-196, 230, 68, sil)

	// Windows flicker like candles.
	for i := 0; i < 6; i++ {
		wx := bx + 22 + float64(i)*40
		on := math.Sin(f*0.03+float64(i)*2.1+seed*1.3) > -0.35
		if on {
			a := 0.75 + 0.25*math.Sin(f*0.21+float64(i)+seed)
			rect(screen, wx, baseY-102, 16, 26, withAlpha(color.RGBA{255, 196, 84, 255}, a))
			glow(screen, wx+8, baseY-89, 28, color.RGBA{255, 170, 60, 255}, 0.4*a)
		}
	}
	rect(screen, bx-12, baseY-176, 12, 22, withAlpha(color.RGBA{255, 196, 84, 255}, 0.85))
}

// drawFog draws slow translucent fog bands near the ground.
func drawFog(screen *ebiten.Image, f float64, c color.RGBA, alpha, y float64) {
	for i := 0; i < 5; i++ {
		x := wrap(float64(i)*260-f*(0.25+0.07*float64(i)), 1500, 300)
		w := 360 + float64(i%3)*80
		a := alpha * (0.6 + 0.4*math.Sin(f*0.01+float64(i)))
		circle(screen, x+w/2, y+float64(i)*12, w*0.34, withAlpha(c, a))
		circle(screen, x+w*0.3, y+float64(i)*12+10, w*0.26, withAlpha(c, a))
	}
}

// ---------------------------------------------------------------------------
// World 11: Drowned Abyss
// ---------------------------------------------------------------------------

func drawAbyss(screen *ebiten.Image, cx, f float64) {
	drawGradientColors(screen, color.RGBA{12, 84, 128, 255}, color.RGBA{2, 12, 38, 255})

	// Slanted light shafts from the surface.
	for i := 0; i < 7; i++ {
		x := wrap(float64(i)*170-cx*0.04+math.Sin(f*0.01+float64(i))*22, 1190, 120)
		w := 34 + float64(i%3)*14
		for sl := 0; sl < 12; sl++ {
			a := 0.075 * (1 - float64(sl)/14)
			rect(screen, x+float64(sl)*7, float64(sl)*34, w, 34,
				withAlpha(color.RGBA{170, 245, 255, 255}, a))
		}
	}

	// Distant sea-floor hills.
	for i := 0; i < 9; i++ {
		x := wrap(float64(i)*150-cx*0.10, 1350, 120)
		circle(screen, x, 540, 90+float64((i*31)%50), color.RGBA{6, 34, 62, 255})
	}

	// Glowing jellyfish.
	for i := 0; i < 4; i++ {
		x := wrap(float64(i)*360-cx*0.17+math.Sin(f*0.01+float64(i))*32, 1440, 200)
		y := 140 + math.Sin(f*0.02+float64(i)*2)*46 + float64(i%2)*60
		col := color.RGBA{255, 130, 215, 255}
		if i%2 == 1 {
			col = color.RGBA{140, 160, 255, 255}
		}
		glow(screen, x, y, 52, col, 0.5)
		circle(screen, x, y, 22, withAlpha(col, 0.75))
		circle(screen, x-6, y-7, 5, color.RGBA{255, 255, 255, 120})
		rect(screen, x-22, y, 44, 6, withAlpha(col, 0.75))
		for k := 0; k < 5; k++ {
			for s := 0; s < 5; s++ {
				sway := math.Sin(f*0.07+float64(s)*0.7+float64(k)) * 3
				circle(screen, x-16+float64(k)*8+sway, y+10+float64(s)*7, 1.6, withAlpha(col, 0.6-0.1*float64(s)))
			}
		}
	}

	// Fish schools swimming across.
	for g := 0; g < 3; g++ {
		for k := 0; k < 6; k++ {
			x := wrap(float64(g)*520-f*(1.1+0.2*float64(g))-cx*0.2+float64(k)*17, 1500, 100)
			y := 210 + float64(g)*70 + math.Sin(f*0.05+float64(k))*8 + float64(k%3)*9
			c := color.RGBA{255, uint8(180 + g*20), 90, 255}
			circle(screen, x, y, 4.5, c)
			triangleUp(screen, x+7, y-3, 6, 6, c)
		}
	}

	// Swaying kelp.
	for i := 0; i < 14; i++ {
		x := wrap(float64(i)*88+20-cx*0.32, 1230, 60)
		for k := 0; k < 10; k++ {
			sway := math.Sin(f*0.04+float64(k)*0.55+float64(i)) * (2 + float64(k)*0.5)
			circle(screen, x+sway, 478-float64(k)*14, 4.2, color.RGBA{16, 120, 100, 255})
		}
	}

	rect(screen, 0, 478, 960, 62, color.RGBA{6, 40, 58, 255})
}

// ---------------------------------------------------------------------------
// World 12: Helwan Core
// ---------------------------------------------------------------------------

func drawCore(screen *ebiten.Image, cx, f float64) {
	drawGradientColors(screen, color.RGBA{2, 8, 14, 255}, color.RGBA{3, 38, 34, 255})

	// The reactor core: pulsing rings and orbiting nodes.
	cxr := 700 - math.Mod(cx*0.03, 40)
	cyr := 215.0
	pulse := 0.85 + 0.15*math.Sin(f*0.05)
	for r := 190.0; r > 20; r -= 26 {
		circle(screen, cxr, cyr, r*pulse, withAlpha(color.RGBA{30, 255, 170, 255}, 0.05+0.03*(190-r)/190))
	}
	for i := 0; i < 12; i++ {
		a := f*0.012 + float64(i)*math.Pi/6
		circle(screen, cxr+math.Cos(a)*104, cyr+math.Sin(a)*104, 4, color.RGBA{120, 255, 200, 255})
		a2 := -f*0.02 + float64(i)*math.Pi/6
		circle(screen, cxr+math.Cos(a2)*66, cyr+math.Sin(a2)*66, 3, color.RGBA{60, 220, 255, 255})
	}
	glow(screen, cxr, cyr, 70, color.RGBA{150, 255, 220, 255}, 0.9)
	circle(screen, cxr, cyr, 20, color.RGBA{225, 255, 245, 255})

	// Circuit traces drifting past.
	trace := color.RGBA{16, 90, 70, 255}
	for i := 0; i < 7; i++ {
		y := 70 + float64(i)*52
		x0 := wrap(float64(i)*173-cx*0.22, 1100, 140)
		rect(screen, x0, y, 240, 2, trace)
		rect(screen, x0+240, y, 2, 34, trace)
		rect(screen, x0+240, y+34, 90, 2, trace)
		circle(screen, x0+330, y+35, 4, color.RGBA{60, 230, 160, 255})
		pulseX := math.Mod(f*2+float64(i)*70, 330)
		glow(screen, x0+pulseX, y+1, 8, color.RGBA{110, 255, 190, 255}, 0.9)
	}

	// Falling binary code.
	for col := 0; col < 30; col++ {
		x := float64(col)*33 + float64(col%4)*5
		speed := 1.4 + float64((col*7)%5)*0.45
		head := math.Mod(f*speed+float64(col*131), 700) - 120
		for seg := 0; seg < 7; seg++ {
			y := head - float64(seg)*16
			if y < -10 || y > 540 {
				continue
			}
			a := (1 - float64(seg)/7) * 0.55
			c := withAlpha(color.RGBA{60, 255, 170, 255}, a)
			if (col*13+seg*7+int(f/9))%3 == 0 {
				rect(screen, x, y, 4, 9, c)
			} else {
				rect(screen, x, y, 5, 2, c)
				rect(screen, x, y+7, 5, 2, c)
				rect(screen, x, y, 2, 9, c)
			}
		}
	}

	// Perspective floor grid.
	for k := 0; k < 9; k++ {
		y := 478 + math.Pow(float64(k), 1.5)*2.4
		if y < 540 {
			rect(screen, 0, y, 960, 1, color.RGBA{30, 150, 110, 120})
		}
	}
	for k := -12; k < 28; k++ {
		x := wrap(float64(k)*54-cx*0.4, 1500, 200)
		rect(screen, x, 478, 1, 62, color.RGBA{30, 150, 110, 90})
	}
}

// ---------------------------------------------------------------------------
// Ambient particles for every world
// ---------------------------------------------------------------------------

type ambientStyle struct {
	count     int
	dx, dy    float64 // drift per frame
	size      float64
	col       color.RGBA
	shape     int // 0 dot, 1 glow dot, 2 streak, 3 bubble, 4 square
	parallax  float64
	sway      float64
	twinkle   bool
	maxHeight float64
}

func ambientFor(world int) (ambientStyle, bool) {
	switch world {
	case 2:
		return ambientStyle{count: 26, dx: -0.5, dy: 0.45, size: 2.2, col: color.RGBA{190, 240, 120, 255}, shape: 0, parallax: 0.6, sway: 14}, true
	case 3:
		return ambientStyle{count: 36, dx: 0.1, dy: -0.9, size: 2.2, col: color.RGBA{255, 150, 40, 255}, shape: 1, parallax: 0.5, sway: 12}, true
	case 4:
		return ambientStyle{count: 24, dx: -3.4, dy: 0.1, size: 22, col: color.RGBA{250, 220, 150, 255}, shape: 2, parallax: 0.9}, true
	case 5:
		return ambientStyle{count: 22, dx: -0.7, dy: 0.12, size: 40, col: color.RGBA{225, 235, 245, 255}, shape: 2, parallax: 0.5}, true
	case 6, 7:
		return ambientStyle{count: 30, dx: 0, dy: -0.15, size: 2, col: color.RGBA{225, 200, 255, 255}, shape: 1, parallax: 0.4, twinkle: true}, true
	case 8:
		return ambientStyle{count: 22, dx: 0.3, dy: -0.25, size: 5, col: color.RGBA{120, 220, 255, 255}, shape: 1, parallax: 0.5, sway: 26, twinkle: true}, true
	case 9:
		return ambientStyle{count: 42, dx: 0.35, dy: -1.1, size: 2, col: color.RGBA{255, 130, 40, 255}, shape: 1, parallax: 0.55, sway: 10}, true
	case 10:
		return ambientStyle{count: 30, dx: 0.12, dy: -0.18, size: 2.2, col: color.RGBA{255, 215, 120, 255}, shape: 1, parallax: 0.6, sway: 22, twinkle: true}, true
	case 11:
		return ambientStyle{count: 34, dx: 0.1, dy: -0.8, size: 4, col: color.RGBA{190, 245, 255, 255}, shape: 3, parallax: 0.55, sway: 12}, true
	case 12:
		return ambientStyle{count: 28, dx: 0, dy: -0.6, size: 4, col: color.RGBA{90, 255, 190, 255}, shape: 4, parallax: 0.5, twinkle: true}, true
	}
	return ambientStyle{}, false
}

func drawAmbient(screen *ebiten.Image, f, cx float64, worldNumber int) {
	st, ok := ambientFor(worldNumber)
	if !ok {
		return
	}

	for i := 0; i < st.count; i++ {
		seedX := float64((i*173 + 41) % 997)
		seedY := float64((i*89 + 13) % 541)
		size := st.size * (0.6 + float64(i%4)*0.25)

		x := wrap(seedX*0.97+f*st.dx*(0.6+float64(i%3)*0.3)-cx*st.parallax*0.3, 960, 0)
		y := wrap(seedY+f*st.dy*(0.6+float64(i%3)*0.3), 560, 10)
		if st.sway > 0 {
			x += math.Sin(f*0.02+float64(i)) * st.sway
		}

		a := 0.85
		if st.twinkle {
			a = 0.35 + 0.65*(0.5+0.5*math.Sin(f*0.05+float64(i)*1.7))
		}
		c := withAlpha(st.col, a)

		switch st.shape {
		case 1:
			glow(screen, x, y, size*4, st.col, a*0.7)
			circle(screen, x, y, size, c)
		case 2:
			rect(screen, x, y, size, 1.4, withAlpha(st.col, 0.35))
		case 3:
			circle(screen, x, y, size, withAlpha(st.col, 0.28))
			circle(screen, x-size*0.3, y-size*0.3, size*0.28, withAlpha(st.col, 0.8))
		case 4:
			rect(screen, x, y, size, size, withAlpha(st.col, a*0.8))
		default:
			circle(screen, x, y, size, c)
		}
	}
}
