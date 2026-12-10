package world

import "math"

// GhostKind selects how a ghost behaves.
type GhostKind int

const (
	// GhostClassic blinks between visible and invisible (worlds 8 and 9).
	GhostClassic GhostKind = iota
	// GhostShy chases the penguin, but freezes while the penguin looks at it.
	GhostShy
	// GhostBlinker vanishes and reappears somewhere else, with a warning.
	GhostBlinker
	// GhostShooter floats in place and fires spirit orbs.
	GhostShooter
	// GhostBoss is a giant ghost with attack phases.
	GhostBoss
)

// Boss attack modes.
const (
	bossHover = iota
	bossTelegraph
	bossDive
	bossStunned
	bossRise
)

// Exported boss modes, used by the renderer.
const (
	BossModeHover     = bossHover
	BossModeTelegraph = bossTelegraph
	BossModeDive      = bossDive
	BossModeStunned   = bossStunned
	BossModeRise      = bossRise
)

// ProjectileKind selects the look of a projectile.
type ProjectileKind int

const (
	ProjectileSnow ProjectileKind = iota
	ProjectileFire
	ProjectileWater
	ProjectileSpirit
	ProjectileBubble
	ProjectilePlasma
	ProjectileOrb // hostile
)

// EventKind tells the game loop what just happened inside the world.
type EventKind int

const (
	EventShotFired EventKind = iota
	EventEnemyHit
	EventEnemyDefeated
	EventGhostHit
	EventGhostDefeated
	EventBossHit
	EventBossDefeated
	EventBossSlam
	EventOrbFired
	EventPowerup
	EventCheckpoint
)

// Event is a one-frame notification used for sounds, particles and score.
type Event struct {
	Kind  EventKind
	X, Y  float64
	Value int
}

func (w *World) emit(kind EventKind, x, y float64, value int) {
	w.Events = append(w.Events, Event{Kind: kind, X: x, Y: y, Value: value})
}

// BossName returns the display name of the boss of a world.
func BossName(worldNumber int) string {
	names := []string{
		"FROST BRUTE", "ICE TITAN", "JUNGLE BEAST", "SAND PHARAOH",
		"SKY SENTINEL", "CASTLE WARDEN", "CRYSTAL GOLEM", "SHADOW KING",
		"MAGMA SPECTER", "PHANTOM LORD", "ABYSS WRAITH", "CORE GUARDIAN",
	}
	if worldNumber < 1 || worldNumber > len(names) {
		return "BOSS"
	}
	return names[worldNumber-1]
}

// WeaponName describes the penguin's weapon in a world.
func WeaponName(worldNumber int) string {
	switch {
	case worldNumber == 8:
		return "FIREBALL"
	case worldNumber == 9:
		return "WATER SPRAY"
	case worldNumber == 10:
		return "SPIRIT BOLT"
	case worldNumber == 11:
		return "BUBBLE SHOT"
	case worldNumber >= 12:
		return "PLASMA"
	}
	return "SNOWBALL"
}

func weaponKind(worldNumber int) ProjectileKind {
	switch {
	case worldNumber == 8:
		return ProjectileFire
	case worldNumber == 9:
		return ProjectileWater
	case worldNumber == 10:
		return ProjectileSpirit
	case worldNumber == 11:
		return ProjectileBubble
	case worldNumber >= 12:
		return ProjectilePlasma
	}
	return ProjectileSnow
}

func approach(value, target, step float64) float64 {
	if value < target {
		return math.Min(value+step, target)
	}
	return math.Max(value-step, target)
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

// ghostPool lists the ghost kinds that appear in a stage of worlds 10-12.
func ghostPool(worldNumber, stage int) []GhostKind {
	switch worldNumber {
	case 10:
		switch {
		case stage == 0:
			return []GhostKind{GhostShy}
		case stage == 1:
			return []GhostKind{GhostShy, GhostClassic}
		case stage == 2:
			return []GhostKind{GhostShy, GhostBlinker, GhostClassic}
		default:
			return []GhostKind{GhostShy, GhostBlinker, GhostShooter}
		}
	case 11:
		switch {
		case stage == 0:
			return []GhostKind{GhostBlinker}
		case stage == 1:
			return []GhostKind{GhostBlinker, GhostShooter}
		default:
			return []GhostKind{GhostShooter, GhostShy, GhostBlinker, GhostClassic}
		}
	default:
		if stage == 0 {
			return []GhostKind{GhostShooter, GhostShy}
		}
		return []GhostKind{GhostShy, GhostBlinker, GhostShooter, GhostClassic}
	}
}

func ghostHealth(kind GhostKind) int {
	switch kind {
	case GhostBlinker:
		return 2
	case GhostBoss:
		return 8
	}
	return GhostHitPoints
}

// makeSpiritEnemies fills worlds 10-12 with the new ghost families.
func (w *World) makeSpiritEnemies(stage int) {
	w.Enemies = nil

	pool := ghostPool(w.Number, stage)
	inner := w.Platforms[1 : len(w.Platforms)-1]
	bossLevel := w.Level%StagesPerWorld == 0

	for i, p := range inner {
		if i%2 == 1 && stage < 2 {
			continue
		}
		// Boss levels keep the route lighter so the arena is the star.
		if bossLevel && i%2 == 1 {
			continue
		}
		// The checkpoint platform stays safe for a clean respawn.
		if i+1 == w.Checkpoint.Platform {
			continue
		}

		kind := pool[(i+stage*2)%len(pool)]
		width, height := 34.0, 36.0
		y := p.Y - height
		speed := 0.5 + float64(stage)*0.08 + float64(w.Number-9)*0.07
		patrol := p.W * 0.3

		switch kind {
		case GhostShy:
			speed = 0.8 + float64(stage)*0.1 + float64(w.Number-10)*0.08
			y = p.Y - height - 20
			patrol = 0
		case GhostBlinker:
			patrol = math.Max(p.W*0.55, 60)
			y = p.Y - height - 6
		case GhostShooter:
			y = p.Y - height - 84
			patrol = p.W * 0.2
		}

		health := ghostHealth(kind)

		w.Enemies = append(w.Enemies, Enemy{
			X:          p.X + p.W*0.5 - width/2,
			Y:          y,
			Width:      width,
			Height:     height,
			Active:     true,
			Kind:       EnemyGhost,
			GhostKind:  kind,
			Health:     health,
			MaxHealth:  health,
			Ghost:      true,
			StartX:     p.X + p.W*0.5,
			Patrol:     patrol,
			Speed:      speed,
			Direction:  1,
			BaseY:      y,
			Phase:      float64(i+stage) * 0.7,
			Visibility: float64(i*37 + stage*19),
			Timer:      float64(i * 41),
			Cooldown:   70 + (i*23)%60,
			FireRate:   150 - stage*10,
			Alpha:      1,
		})
	}

	if bossLevel {
		w.spawnBoss()
	}
}

func (w *World) spawnBoss() {
	p := w.Platforms[len(w.Platforms)-1]
	health := 8
	switch w.Number {
	case 11:
		health = 11
	case 12:
		health = 15
	}

	width, height := 70.0, 66.0
	baseY := p.Y - height - 56

	w.Enemies = append(w.Enemies, Enemy{
		X:           p.X + p.W*0.55,
		Y:           baseY,
		Width:       width,
		Height:      height,
		Active:      true,
		Boss:        true,
		Kind:        EnemyGhost,
		GhostKind:   GhostBoss,
		Ghost:       true,
		Health:      health,
		MaxHealth:   health,
		StartX:      p.X + p.W*0.5,
		Patrol:      p.W * 0.32,
		Speed:       1.1 + float64(w.Number-10)*0.12,
		Direction:   -1,
		BaseY:       baseY,
		BossVariant: w.Number,
		GroundY:     p.Y,
		ArenaMin:    p.X + 10,
		ArenaMax:    p.X + p.W - 10,
		Phase:       0,
		Alpha:       1,
		Cooldown:    80,
		ModeTimer:   200,
	})
}

// think advances one enemy. px, pbottom are the penguin's centre and feet.
func (e *Enemy) think(w *World, px, pbottom float64) {
	if !e.Active {
		return
	}

	if e.Invuln > 0 {
		e.Invuln--
	}

	if e.Ghost && !e.Stone {
		switch e.GhostKind {
		case GhostShy:
			e.updateShy(w, px, pbottom)
			return
		case GhostBlinker:
			e.updateBlinker()
			return
		case GhostShooter:
			e.updateShooter(w, px, pbottom)
			return
		case GhostBoss:
			e.updateBoss(w, px, pbottom)
			return
		}
	}

	e.Update()
}

func (e *Enemy) updateShy(w *World, px, pbottom float64) {
	e.Phase += 0.05
	e.Timer++
	e.Invisible = false

	if e.HitFlash > 0 {
		e.HitFlash--
	}

	cx := e.X + e.Width/2
	dx := px - cx
	// The ghost is watched when the penguin faces towards it.
	watched := w.PlayerFacing*(cx-px) > 0 && math.Abs(dx) < 520
	e.Frozen = watched

	if watched {
		e.Alpha = approach(e.Alpha, 0.5, 0.08)
		e.Y += math.Sin(e.Phase*2) * 0.15
		return
	}

	e.Alpha = approach(e.Alpha, 1, 0.08)

	if math.Abs(dx) < 430 {
		e.Direction = sign(dx)
		e.X += e.Direction * e.Speed
	}

	const leash = 260.0
	if e.X < e.StartX-leash {
		e.X = e.StartX - leash
	} else if e.X > e.StartX+leash {
		e.X = e.StartX + leash
	}

	targetY := pbottom - e.Height
	targetY = math.Max(e.BaseY-70, math.Min(e.BaseY+22, targetY))
	e.Y += (targetY-e.Y)*0.03 + math.Sin(e.Phase*2)*0.2
}

func (e *Enemy) updateBlinker() {
	e.Timer++
	e.Phase += 0.05

	if e.HitFlash > 0 {
		e.HitFlash--
	}

	cycle := int(e.Timer) % 150

	switch {
	case cycle < 100:
		e.Invisible = false
		e.Alpha = 1
		if e.Patrol > 0 {
			e.X += e.Speed * e.Direction * 0.6
			if e.X < e.StartX-e.Patrol {
				e.X = e.StartX - e.Patrol
				e.Direction = 1
			} else if e.X > e.StartX+e.Patrol {
				e.X = e.StartX + e.Patrol
				e.Direction = -1
			}
		}
		e.Y = e.BaseY + math.Sin(e.Phase*2)*4

	default:
		if cycle == 100 {
			// Jump to the next spot; stay intangible so it can be dodged.
			round := float64(int(e.Timer) / 150)
			e.X = e.StartX + math.Sin(e.Phase*0.5+round*2.3)*e.Patrol - e.Width/2
			e.Y = e.BaseY - float64(int(round)%2)*34
		}
		// Intangible and faint until the warning ends.
		e.Invisible = cycle < 140
		e.Alpha = 0.2 + 0.8*float64(cycle-100)/50
		if e.Alpha > 1 {
			e.Alpha = 1
		}
	}
}

func (e *Enemy) updateShooter(w *World, px, pbottom float64) {
	e.Phase += 0.05
	e.Timer++
	e.Invisible = false
	e.Alpha = 1

	if e.HitFlash > 0 {
		e.HitFlash--
	}

	e.Y = e.BaseY + math.Sin(e.Phase)*8

	if e.Patrol > 0 {
		e.X += e.Speed * e.Direction * 0.5
		if e.X < e.StartX-e.Patrol {
			e.X = e.StartX - e.Patrol
			e.Direction = 1
		} else if e.X > e.StartX+e.Patrol {
			e.X = e.StartX + e.Patrol
			e.Direction = -1
		}
	}

	if e.Cooldown > 0 {
		e.Cooldown--
		return
	}

	cx := e.X + e.Width/2
	if math.Abs(px-cx) > 470 {
		return
	}

	w.spawnOrb(cx, e.Y+e.Height*0.5, px, pbottom-19, 2.3)
	e.Cooldown = e.FireRate
	if e.Cooldown < 60 {
		e.Cooldown = 60
	}
}

func (e *Enemy) updateBoss(w *World, px, pbottom float64) {
	e.Phase += 0.045
	e.Timer++
	e.Invisible = false
	e.Alpha = 1

	if e.HitFlash > 0 {
		e.HitFlash--
	}

	ratio := float64(e.Health) / math.Max(1, float64(e.MaxHealth))
	rage := 1.0
	if ratio <= 0.5 {
		rage = 1.3
	}
	if ratio <= 0.25 {
		rage = 1.6
	}

	floorY := e.GroundY - e.Height
	cx := e.X + e.Width/2

	switch e.Mode {
	case bossHover:
		e.X += e.Speed * rage * e.Direction
		if e.X < e.StartX-e.Patrol {
			e.X = e.StartX - e.Patrol
			e.Direction = 1
		} else if e.X+e.Width > e.StartX+e.Patrol {
			e.X = e.StartX + e.Patrol - e.Width
			e.Direction = -1
		}
		e.Y = e.BaseY + math.Sin(e.Phase*1.3)*14

		e.Cooldown--
		if e.Cooldown <= 0 {
			e.bossFire(w, cx, px, pbottom, ratio)
			e.Cooldown = int(100 / rage)
		}

		e.ModeTimer--
		if e.ModeTimer <= 0 {
			e.Mode = bossTelegraph
			e.ModeTimer = 38
		}

	case bossTelegraph:
		e.ModeTimer--
		if e.ModeTimer <= 0 {
			e.Mode = bossDive
			e.DiveX = math.Max(e.ArenaMin, math.Min(e.ArenaMax-e.Width, px-e.Width/2))
		}

	case bossDive:
		step := 6.5 * rage
		if math.Abs(e.DiveX-e.X) <= step {
			e.X = e.DiveX
		} else {
			e.X += sign(e.DiveX-e.X) * step
		}
		e.Y += 7 * rage
		if e.Y >= floorY {
			e.Y = floorY
			e.Mode = bossStunned
			e.ModeTimer = int(80 / math.Sqrt(rage))
			w.emit(EventBossSlam, e.X+e.Width/2, e.GroundY, 0)
		}

	case bossStunned:
		e.ModeTimer--
		if e.ModeTimer <= 0 {
			e.Mode = bossRise
		}

	case bossRise:
		e.Y -= 3.2
		if e.Y <= e.BaseY {
			e.Y = e.BaseY
			e.Mode = bossHover
			e.ModeTimer = int(230 / rage)
		}
	}
}

func (e *Enemy) bossFire(w *World, cx, px, pbottom, ratio float64) {
	cy := e.Y + e.Height*0.55
	aim := math.Atan2(pbottom-19-cy, px-cx)

	switch {
	case ratio <= 0.25:
		for _, off := range []float64{-0.5, -0.25, 0, 0.25, 0.5} {
			w.spawnOrbAngle(cx, cy, aim+off, 2.6)
		}
	case ratio <= 0.5:
		for _, off := range []float64{-0.35, 0, 0.35} {
			w.spawnOrbAngle(cx, cy, aim+off, 2.5)
		}
	default:
		w.spawnOrbAngle(cx, cy, aim, 2.4)
	}
}

func (w *World) spawnOrb(x, y, tx, ty, speed float64) {
	w.spawnOrbAngle(x, y, math.Atan2(ty-y, tx-x), speed)
}

func (w *World) spawnOrbAngle(x, y, angle, speed float64) {
	w.EnemyShots = append(w.EnemyShots, Projectile{
		X:       x - 7,
		Y:       y - 7,
		Width:   14,
		Height:  14,
		VX:      math.Cos(angle) * speed,
		VY:      math.Sin(angle) * speed,
		Active:  true,
		Hostile: true,
		Kind:    ProjectileOrb,
		Life:    330,
	})
	w.emit(EventOrbFired, x, y, 0)
}

func (w *World) updateEnemyShots() {
	for i := range w.EnemyShots {
		s := &w.EnemyShots[i]
		if !s.Active {
			continue
		}

		s.X += s.VX
		s.Y += s.VY
		s.Life--

		if s.Life <= 0 || s.Y > 620 || s.Y < -80 ||
			s.X < -80 || s.X > w.EndX+400 {
			s.Active = false
		}
	}

	active := w.EnemyShots[:0]
	for _, s := range w.EnemyShots {
		if s.Active {
			active = append(active, s)
		}
	}
	w.EnemyShots = active
}

// damageEnemy applies one point of damage from a player projectile.
func (w *World) damageEnemy(e *Enemy, damage int) {
	e.Health -= damage
	e.HitFlash = 8
	cx, cy := e.X+e.Width/2, e.Y+e.Height/2

	if e.Boss {
		e.Invuln = 18
	}

	if e.Health > 0 {
		switch {
		case e.Boss:
			w.emit(EventBossHit, cx, cy, e.Health)
		case e.Ghost:
			w.emit(EventGhostHit, cx, cy, e.Health)
		default:
			w.emit(EventEnemyHit, cx, cy, e.Health)
		}
		return
	}

	// World 9 ghosts turn into deadly green stones when defeated.
	if e.Ghost && w.Number == 9 {
		oldHeight := e.Height
		e.Stone = true
		e.Ghost = false
		e.Kind = EnemyArmored
		e.Width = 28
		e.Height = 22
		e.Y = e.Y + oldHeight - e.Height
		e.Speed = 0
		e.Patrol = 0
		e.Invisible = false
		w.emit(EventGhostDefeated, cx, cy, 150)
		return
	}

	e.Active = false

	switch {
	case e.Boss:
		w.emit(EventBossDefeated, cx, cy, 1000)
	case e.Ghost:
		w.emit(EventGhostDefeated, cx, cy, 150)
	default:
		w.emit(EventEnemyDefeated, cx, cy, 100)
	}
}

// ShotHitsPlayer reports (and consumes) a hostile orb touching the player.
func (w *World) ShotHitsPlayer(x, y, width, height float64) bool {
	for i := range w.EnemyShots {
		s := &w.EnemyShots[i]
		if !s.Active {
			continue
		}
		if x+width > s.X && x < s.X+s.Width &&
			y+height > s.Y && y < s.Y+s.Height {
			s.Active = false
			return true
		}
	}
	return false
}

// ActiveBoss returns the living boss, if the level has one.
func (w World) ActiveBoss() *Enemy {
	for i := range w.Enemies {
		e := w.Enemies[i]
		if e.Boss && e.Active && !e.Stone {
			boss := e
			return &boss
		}
	}
	return nil
}
