package graphics

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// Particle is a small piece of an effect.
type Particle struct {
	X, Y, VX, VY float64
	Life, Max    float64
	Size         float64
	Gravity      float64
	Color        color.RGBA
}

// Popup is a short floating message such as "+100".
type Popup struct {
	X, Y  float64
	Text  string
	Life  float64
	Color color.RGBA
}

// ParticleSystem owns every particle and popup in the level.
type ParticleSystem struct {
	particles []Particle
	popups    []Popup
}

const maxParticles = 700

// Clear removes everything.
func (ps *ParticleSystem) Clear() {
	ps.particles = ps.particles[:0]
	ps.popups = ps.popups[:0]
}

// Burst spawns n particles flying in all directions.
func (ps *ParticleSystem) Burst(x, y float64, n int, c color.RGBA, speed, life, size, gravity float64) {
	for i := 0; i < n && len(ps.particles) < maxParticles; i++ {
		angle := rand.Float64() * 2 * math.Pi
		v := speed * (0.35 + rand.Float64()*0.65)
		l := life * (0.6 + rand.Float64()*0.4)
		ps.particles = append(ps.particles, Particle{
			X: x, Y: y,
			VX: math.Cos(angle) * v, VY: math.Sin(angle) * v,
			Life: l, Max: l,
			Size:    size * (0.6 + rand.Float64()*0.6),
			Gravity: gravity,
			Color:   c,
		})
	}
}

// Trail spawns one slowly fading particle (for projectiles and dust).
func (ps *ParticleSystem) Trail(x, y float64, c color.RGBA, size, life float64) {
	if len(ps.particles) >= maxParticles {
		return
	}
	ps.particles = append(ps.particles, Particle{
		X: x + (rand.Float64()-0.5)*3, Y: y + (rand.Float64()-0.5)*3,
		VX: (rand.Float64() - 0.5) * 0.4, VY: (rand.Float64() - 0.5) * 0.4,
		Life: life, Max: life, Size: size, Color: c,
	})
}

// Text adds a floating popup.
func (ps *ParticleSystem) Text(x, y float64, text string, c color.RGBA) {
	if len(ps.popups) > 24 {
		ps.popups = ps.popups[1:]
	}
	ps.popups = append(ps.popups, Popup{X: x, Y: y, Text: text, Life: 55, Color: c})
}

// Update advances all particles by one frame.
func (ps *ParticleSystem) Update() {
	live := ps.particles[:0]
	for _, p := range ps.particles {
		p.Life--
		if p.Life <= 0 {
			continue
		}
		p.VY += p.Gravity
		p.X += p.VX
		p.Y += p.VY
		live = append(live, p)
	}
	ps.particles = live

	pops := ps.popups[:0]
	for _, p := range ps.popups {
		p.Life--
		if p.Life <= 0 {
			continue
		}
		p.Y -= 0.7
		pops = append(pops, p)
	}
	ps.popups = pops
}

// Draw renders particles and popups. cameraX converts world to screen.
func (ps *ParticleSystem) Draw(screen *ebiten.Image, cameraX float64) {
	for _, p := range ps.particles {
		a := p.Life / p.Max
		s := p.Size * (0.4 + 0.6*a)
		rect(screen, p.X-cameraX-s/2, p.Y-s/2, s, s, withAlpha(p.Color, a))
	}
	for _, p := range ps.popups {
		a := math.Min(1, p.Life/20)
		DrawTextShadow(screen, p.Text, p.X-cameraX-TextWidth(p.Text, 1)/2, p.Y, 1,
			withAlpha(p.Color, a))
	}
}
