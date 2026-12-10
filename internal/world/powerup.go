package world

// PowerupKind identifies a pick-up that changes how the penguin plays.
type PowerupKind int

const (
	PowerupShield PowerupKind = iota
	PowerupDoubleJump
	PowerupSpeed
	PowerupLife
)

// Powerup is a floating bubble the penguin can collect.
type Powerup struct {
	X, Y  float64
	Kind  PowerupKind
	Taken bool
}

// PowerupName returns the player-facing name of a power-up.
func PowerupName(kind PowerupKind) string {
	switch kind {
	case PowerupShield:
		return "SHIELD: absorbs one hit"
	case PowerupDoubleJump:
		return "DOUBLE JUMP: press jump again in the air"
	case PowerupSpeed:
		return "SPEED BOOST!"
	case PowerupLife:
		return "EXTRA ATTEMPT!"
	}
	return ""
}

var powerupCycle = []PowerupKind{
	PowerupShield, PowerupDoubleJump, PowerupSpeed,
	PowerupShield, PowerupLife, PowerupDoubleJump,
}

// makePowerups scatters a few pick-ups, deterministically for each level.
func (w *World) makePowerups(stage int) {
	w.Powerups = nil

	if w.Level == 1 || len(w.Platforms) < 5 {
		return
	}

	count := 1
	if stage >= 2 {
		count++
	}
	if w.Number >= 8 {
		count++
	}

	used := map[int]bool{}
	inner := len(w.Platforms) - 2

	for k := 0; k < count; k++ {
		idx := (w.Level*3+k*5)%inner + 1
		for used[idx] || idx == w.Checkpoint.Platform {
			idx = idx%inner + 1
		}
		used[idx] = true

		p := w.Platforms[idx]
		kind := powerupCycle[(w.Level*2+k*3)%len(powerupCycle)]

		y := p.Y - 36
		if p.Kind == PlatformMoving && p.MoveVertical {
			y -= 12
		}

		w.Powerups = append(w.Powerups, Powerup{
			X:    p.X + p.W*0.3,
			Y:    y,
			Kind: kind,
		})
	}
}
