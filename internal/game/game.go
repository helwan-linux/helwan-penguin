package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	gameaudio "github.com/helwan-linux/helwan-penguin/internal/audio"
	"github.com/helwan-linux/helwan-penguin/internal/graphics"
	"github.com/helwan-linux/helwan-penguin/internal/levels"
	"github.com/helwan-linux/helwan-penguin/internal/player"
	"github.com/helwan-linux/helwan-penguin/internal/progress"
	"github.com/helwan-linux/helwan-penguin/internal/world"
)

const (
	screenWidth, screenHeight = 960, 540
	maxAttempts               = 5 // Normal-mode attempts; see attemptLimit.
	maxLevel                  = levels.TotalLevels
	introLength               = 170
)

type Game struct {
	player     player.Player
	world      world.World
	camera     Camera
	state      State
	background *graphics.WorldBackground
	animation  graphics.PenguinAnimation
	sound      *gameaudio.Manager
	particles  graphics.ParticleSystem
	score      int
	attempts   int
	difficulty string // "easy", "normal", or "hard"
	save       progress.Progress
	saveError  string
	infoPage   string
	infoReturn State

	tutorial      bool
	tutorialWorld int
	message       string
	messageFrames int

	frame           float64
	menuLevel       int
	levelInfo       []levels.LevelInfo
	combo           int
	fireCooldown    int
	shake           float64
	damageFlash     float64
	introFrames     int
	levelStartScore int
}

func New() *Game {
	saved, err := progress.Load()
	if err != nil {
		saved = progress.Default()
	}
	if saved.UnlockedLevel < 1 {
		saved.UnlockedLevel = 1
	}
	if saved.UnlockedLevel > maxLevel {
		saved.UnlockedLevel = maxLevel
	}

	g := &Game{
		state:      StateMenu,
		background: graphics.NewWorldBackground(),
		animation:  graphics.NewPenguinAnimation(),
		sound:      gameaudio.NewManager(),
		save:       saved,
		difficulty: "normal",
		levelInfo:  levels.All(),
	}
	g.startLevel(1)
	g.state = StateMenu
	g.tutorial = false
	g.menuLevel = saved.UnlockedLevel
	return g
}

// attemptLimit returns the number of attempts available for each level.
func (g *Game) attemptLimit() int {
	switch g.difficulty {
	case "easy":
		return 10
	case "hard":
		return 3
	default:
		return maxAttempts
	}
}

func (g *Game) enemySpeedMultiplier() float64 {
	switch g.difficulty {
	case "easy":
		return 0.65
	case "hard":
		return 1.30
	default:
		return 1.0
	}
}

func (g *Game) setDifficulty(difficulty string) {
	switch difficulty {
	case "easy", "normal", "hard":
		if g.difficulty == difficulty {
			return
		}
		g.difficulty = difficulty
	default:
		return
	}

	// Apply the selected mode immediately, even when changing it from Pause.
	g.player.SetDifficulty(g.difficulty)
	g.attempts = g.attemptLimit()
}

func (g *Game) difficultyLabel() string {
	switch g.difficulty {
	case "easy":
		return "EASY"
	case "hard":
		return "HARD"
	default:
		return "NORMAL"
	}
}

func (g *Game) startLevel(level int) {
	if level < 1 {
		level = 1
	}
	if level > maxLevel {
		level = maxLevel
	}

	g.attempts = g.attemptLimit()
	g.levelStartScore = g.score
	g.resetCurrentLevel(level)

	g.tutorial = false
	worldNumber := (level-1)/levels.StagesPerWorld + 1
	if level%levels.StagesPerWorld == 1 {
		if title, _ := tutorialFor(worldNumber); title != "" {
			g.tutorial = true
			g.tutorialWorld = worldNumber
		}
	}
}

func (g *Game) resetCurrentLevel(level int) {
	g.world = world.NewLevel(level)
	if len(g.world.Platforms) == 0 {
		g.world = world.NewLevel(1)
	}
	g.player = player.New(55, g.world.Platforms[0].Y-38)
	g.player.SetDifficulty(g.difficulty)
	g.camera = Camera{}
	g.animation = graphics.NewPenguinAnimation()
	g.particles.Clear()
	g.state = StatePlaying
	g.message = ""
	g.messageFrames = 0
	g.combo = 0
	g.fireCooldown = 0
	g.shake = 0
	g.damageFlash = 0
	g.introFrames = introLength
}

func (g *Game) startNewGame() {
	g.save = progress.Default()
	g.score = 0
	g.tutorial = false
	g.tutorialWorld = 0
	g.menuLevel = 1
	g.saveProgress()
	g.startLevel(1)
}

// loseAttempt takes one attempt away. The penguin restarts at the last
// checkpoint if it reached one, otherwise at the start of the level.
func (g *Game) loseAttempt() {
	g.playSound("hit")
	g.shake = 14
	g.damageFlash = 1
	g.particles.Burst(g.player.X+15, g.player.Y+19, 22,
		color.RGBA{R: 240, G: 245, B: 255, A: 255}, 4.5, 36, 3.5, 0.12)

	if g.attempts > 0 {
		g.attempts--
	}
	if g.attempts <= 0 {
		g.attempts = 0
		g.state = StateGameOver
		return
	}

	x, y, atCheckpoint := g.world.RespawnPoint()
	if !atCheckpoint {
		flash := g.damageFlash
		g.resetCurrentLevel(g.world.Level)
		g.damageFlash = flash
		return
	}

	g.world.PrepareRespawn()
	g.player = player.New(x, y)
	g.player.SetDifficulty(g.difficulty)
	g.player.Invulnerable = player.HitInvulnerability
	g.camera = Camera{}
	g.camera.Follow(g.player.X, g.player.Y)
	g.animation = graphics.NewPenguinAnimation()
	g.combo = 0
	g.fireCooldown = 0
	g.state = StatePlaying
	g.showMessage("BACK AT THE CHECKPOINT")
}

// hurt is called when something dangerous touches the penguin. It returns
// true when an attempt was lost (the caller must stop processing the frame).
func (g *Game) hurt() bool {
	if g.player.Invulnerable > 0 {
		return false
	}

	if g.player.Shield {
		g.player.Shield = false
		g.player.Invulnerable = player.HitInvulnerability
		g.player.VY = -8
		g.player.OnGround = false
		g.playSound("shield")
		g.shake = 8
		g.particles.Burst(g.player.X+15, g.player.Y+19, 26,
			color.RGBA{R: 110, G: 200, B: 255, A: 255}, 4, 34, 3, 0.05)
		g.particles.Text(g.player.X+15, g.player.Y-12, "SHIELD!", color.RGBA{R: 120, G: 210, B: 255, A: 255})
		return false
	}

	g.loseAttempt()
	return true
}

var previousKeys = make(map[ebiten.Key]bool)

func justPressed(key ebiten.Key) bool {
	return ebiten.IsKeyPressed(key) && !previousKeys[key]
}

func updateKeyHistory() {
	keys := []ebiten.Key{
		ebiten.KeyEnter,
		ebiten.KeyEscape,
		ebiten.KeyP,
		ebiten.KeySpace,
		ebiten.KeyN,
		ebiten.KeyO,
		ebiten.KeyH,
		ebiten.KeyF,
		ebiten.KeyX,
		ebiten.KeyM,
		ebiten.KeyQ,
		ebiten.KeyA,
		ebiten.KeyD,
		ebiten.KeyArrowLeft,
		ebiten.KeyArrowRight,
		ebiten.Key1,
		ebiten.Key2,
		ebiten.Key3,
	}
	for _, key := range keys {
		previousKeys[key] = ebiten.IsKeyPressed(key)
	}
}

func (g *Game) saveProgress() {
	if err := progress.Save(g.save); err != nil {
		g.saveError = "Could not save progress"
		return
	}
	g.saveError = ""
}

func (g *Game) playSound(name string) {
	if g.sound != nil {
		g.sound.Play(name)
	}
}

func (g *Game) openInfo(page string) {
	g.infoReturn = g.state
	g.infoPage = page
}

func (g *Game) showMessage(message string) {
	g.message = message
	g.messageFrames = 150
}

func (g *Game) fireWeapon() {
	direction := float64(g.animation.Facing)
	if direction == 0 {
		direction = 1
	}

	x := g.player.X + g.player.Width/2
	if direction < 0 {
		x -= 18
	}

	y := g.player.Y + g.player.Height*0.45

	if g.world.FireProjectile(x, y, direction) {
		switch g.world.Number {
		case 9, 11:
			g.playSound("water")
		default:
			g.playSound("shoot")
		}
		g.fireCooldown = g.world.WeaponCooldown()
	}
}

func (g *Game) completeLevel() {
	level := g.world.Level
	stars := g.world.CollectedCount()

	// A little bonus for finishing with attempts to spare.
	g.score += g.attempts * 25

	if !g.save.IsCompleted(level) {
		progress.MarkCompleted(&g.save, level, stars)
		if g.save.UnlockedLevel > maxLevel {
			g.save.UnlockedLevel = maxLevel
		}
		g.saveProgress()
	}
	if g.menuLevel < g.save.UnlockedLevel {
		g.menuLevel = g.save.UnlockedLevel
	}

	g.particles.Burst(g.player.X+15, g.player.Y, 40,
		color.RGBA{R: 255, G: 210, B: 70, A: 255}, 5, 50, 3.5, 0.1)

	if level >= maxLevel {
		g.playSound("win")
		g.state = StateGameWon
	} else {
		g.playSound("level")
		g.state = StateLevelComplete
	}
}

// syncMusic keeps the background music matching the current screen.
func (g *Game) syncMusic() {
	if g.sound == nil {
		return
	}
	if g.state == StateMenu {
		g.sound.PlayMusic("menu")
		return
	}
	g.sound.PlayMusic("world" + itoa(g.world.Number))
}

func (g *Game) menuWorld() int {
	return (g.menuLevel-1)/levels.StagesPerWorld + 1
}

func (g *Game) Update() error {
	defer updateKeyHistory()

	g.frame++
	graphics.SetFrame(g.frame)

	if g.background != nil {
		g.background.Update()
	}
	g.particles.Update()
	g.syncMusic()

	if g.shake > 0 {
		g.shake--
	}
	if g.damageFlash > 0 {
		g.damageFlash -= 0.06
	}

	if g.messageFrames > 0 {
		g.messageFrames--
		if g.messageFrames == 0 {
			g.message = ""
		}
	}

	if g.infoPage != "" {
		if justPressed(ebiten.KeyEscape) ||
			justPressed(ebiten.KeyEnter) ||
			justPressed(ebiten.KeyO) ||
			justPressed(ebiten.KeyH) {
			g.infoPage = ""
			g.state = g.infoReturn
		}
		return nil
	}

	if justPressed(ebiten.KeyM) && g.sound != nil {
		g.sound.ToggleMusic()
	}

	if justPressed(ebiten.KeyO) {
		g.openInfo("about")
		return nil
	}
	if justPressed(ebiten.KeyH) {
		g.openInfo("help")
		return nil
	}

	if justPressed(ebiten.KeyP) {
		if g.state == StatePlaying {
			g.state = StatePaused
			return nil
		}
		if g.state == StatePaused {
			g.state = StatePlaying
			return nil
		}
	}

	if justPressed(ebiten.KeyEscape) {
		switch g.state {
		case StatePlaying:
			g.state = StatePaused
		case StatePaused:
			g.state = StatePlaying
		case StateMenu:
			return ebiten.Termination
		default:
			g.state = StateMenu
		}
		return nil
	}

	switch g.state {
	case StateMenu:
		if justPressed(ebiten.Key1) {
			g.setDifficulty("easy")
			return nil
		}
		if justPressed(ebiten.Key2) {
			g.setDifficulty("normal")
			return nil
		}
		if justPressed(ebiten.Key3) {
			g.setDifficulty("hard")
			return nil
		}
		if justPressed(ebiten.KeyN) {
			g.startNewGame()
			return nil
		}
		if justPressed(ebiten.KeyArrowLeft) || justPressed(ebiten.KeyA) {
			if g.menuLevel > 1 {
				g.menuLevel--
				g.playSound("select")
			}
			return nil
		}
		if justPressed(ebiten.KeyArrowRight) || justPressed(ebiten.KeyD) {
			if g.menuLevel < g.save.UnlockedLevel {
				g.menuLevel++
				g.playSound("select")
			}
			return nil
		}
		if justPressed(ebiten.KeyEnter) ||
			justPressed(ebiten.KeySpace) {
			level := g.menuLevel
			if level < 1 {
				level = 1
			}
			if level > g.save.UnlockedLevel {
				level = g.save.UnlockedLevel
			}
			g.startLevel(level)
		}
		return nil

	case StatePaused:
		// Difficulty can be changed at any time from the P pause menu.
		if justPressed(ebiten.Key1) {
			g.setDifficulty("easy")
			return nil
		}
		if justPressed(ebiten.Key2) {
			g.setDifficulty("normal")
			return nil
		}
		if justPressed(ebiten.Key3) {
			g.setDifficulty("hard")
			return nil
		}
		if justPressed(ebiten.KeyN) {
			g.startNewGame()
			return nil
		}
		if justPressed(ebiten.KeyQ) {
			g.menuLevel = g.world.Level
			if g.menuLevel > g.save.UnlockedLevel {
				g.menuLevel = g.save.UnlockedLevel
			}
			g.state = StateMenu
			return nil
		}
		if justPressed(ebiten.KeyEnter) {
			g.state = StatePlaying
		}
		return nil

	case StateGameWon:
		if justPressed(ebiten.KeyEnter) || justPressed(ebiten.KeySpace) {
			g.state = StateMenu
		}
		return nil

	case StateLevelComplete:
		if justPressed(ebiten.KeyEnter) {
			if g.world.Level < maxLevel {
				next := g.world.Level + 1
				if g.save.IsUnlocked(next) {
					g.startLevel(next)
				} else {
					g.state = StateMenu
				}
			} else {
				g.state = StateMenu
			}
		}
		return nil

	case StateGameOver:
		if justPressed(ebiten.KeyEnter) {
			g.score = g.levelStartScore
			g.startLevel(g.world.Level)
		}
		return nil
	}

	// World tutorials pause gameplay until the player confirms.
	if g.tutorial {
		if justPressed(ebiten.KeyEnter) ||
			justPressed(ebiten.KeySpace) {
			g.tutorial = false
		}
		return nil
	}

	if g.introFrames > 0 {
		g.introFrames--
	}

	g.updateGameplay()
	return nil
}

// updateGameplay runs one frame of the level.
func (g *Game) updateGameplay() {
	g.world.PlayerFacing = float64(g.animation.Facing)

	previousEnemyX := make([]float64, len(g.world.Enemies))
	for i := range g.world.Enemies {
		previousEnemyX[i] = g.world.Enemies[i].X
	}

	g.world.Update(&g.player)

	// Scale horizontal enemy movement for the selected difficulty.
	// Easy mode slows enemies; hard mode makes them move faster.
	enemySpeed := g.enemySpeedMultiplier()
	if enemySpeed != 1 {
		for i := range g.world.Enemies {
			if i >= len(previousEnemyX) {
				break
			}
			e := &g.world.Enemies[i]
			delta := e.X - previousEnemyX[i]
			// Teleports and dives are left alone.
			if math.Abs(delta) > 12 {
				continue
			}
			e.X = previousEnemyX[i] + delta*enemySpeed
		}
	}

	if (justPressed(ebiten.KeyF) || justPressed(ebiten.KeyX)) && g.fireCooldown == 0 {
		g.fireWeapon()
	}
	if g.fireCooldown > 0 {
		g.fireCooldown--
	}

	previousBottom := g.player.Y + g.player.Height
	oldPlayerX := g.player.X
	g.player.Update()

	// Gas slows horizontal movement for five seconds.
	movementMultiplier := g.world.MovementMultiplier()
	if movementMultiplier < 1 {
		g.player.X = oldPlayerX +
			(g.player.X-oldPlayerX)*movementMultiplier
	}

	if g.player.JustJumped {
		g.playSound("jump")
		g.particles.Burst(g.player.X+15, g.player.Y+38, 5,
			color.RGBA{R: 235, G: 240, B: 250, A: 255}, 1.4, 18, 2.5, 0.02)
	}
	if g.player.JustAirJumped {
		g.playSound("airjump")
		g.particles.Burst(g.player.X+15, g.player.Y+38, 14,
			color.RGBA{R: 90, G: 235, B: 130, A: 255}, 2.6, 24, 3, 0.04)
	}

	// World physics tweaks.
	switch g.world.Number {
	case 6:
		g.player.VY *= 0.94
	case 11:
		// Floaty under water.
		g.player.VY -= g.player.Gravity * 0.3
	}

	if g.player.SpeedFrames > 0 && g.player.VX != 0 {
		g.particles.Trail(g.player.X+15, g.player.Y+30,
			color.RGBA{R: 255, G: 215, B: 90, A: 255}, 4, 16)
	}

	wasFalling := g.player.VY >= 0
	starsBefore := g.world.CollectedCount()
	g.world.ResolvePlayer(&g.player)
	g.world.ApplyHazardEffects(&g.player)

	if g.player.OnGround {
		g.combo = 0
	}

	if g.handleEvents() {
		return
	}

	if g.world.HazardAt(g.player.X, g.player.Y,
		g.player.Width, g.player.Height) {
		if g.hurt() {
			return
		}
	}

	// Touching a green stone in world 9 is fatal.
	if g.world.StoneAt(g.player.X, g.player.Y,
		g.player.Width, g.player.Height) {
		if g.hurt() {
			return
		}
	}

	if g.world.ShotHitsPlayer(g.player.X, g.player.Y,
		g.player.Width, g.player.Height) {
		if g.hurt() {
			return
		}
	}

	starsAfter := g.world.CollectedCount()
	if starsAfter > starsBefore {
		g.score += (starsAfter - starsBefore) * 50
		g.playSound("collect")
		g.particles.Burst(g.player.X+15, g.player.Y+10, 10,
			color.RGBA{R: 255, G: 215, B: 80, A: 255}, 2.6, 24, 3, 0.03)
		g.particles.Text(g.player.X+15, g.player.Y-10, "+50",
			color.RGBA{R: 255, G: 225, B: 120, A: 255})
	}

	for i := range g.world.Enemies {
		e := &g.world.Enemies[i]
		if !e.Active || e.Stone {
			continue
		}

		// Invisible ghosts cannot be hit or hurt the player.
		if e.Ghost && e.Invisible {
			continue
		}

		overlapsX := g.player.X+g.player.Width > e.X &&
			g.player.X < e.X+e.Width
		overlapsY := g.player.Y+g.player.Height > e.Y &&
			g.player.Y < e.Y+e.Height

		if !overlapsX || !overlapsY {
			continue
		}

		// Touching a visible ghost hurts; they must be shot.
		if e.Ghost {
			if g.hurt() {
				return
			}
			continue
		}

		stomped := wasFalling && previousBottom <= e.Y+10
		if stomped {
			g.playSound("stomp")
			g.combo++

			base := 100
			if e.Boss || e.Kind == world.EnemyArmored {
				e.Health--
				if e.Health <= 0 {
					e.Active = false
					if e.Boss {
						base = 500
						g.playSound("boss")
						g.shake = 30
					} else {
						base = 150
					}
				}
			}

			points := base * g.combo
			g.score += points
			label := "+" + itoa(points)
			if g.combo > 1 {
				label += " x" + itoa(g.combo)
			}
			g.particles.Text(e.X+e.Width/2, e.Y-6, label,
				color.RGBA{R: 255, G: 235, B: 130, A: 255})
			g.particles.Burst(e.X+e.Width/2, e.Y+e.Height/2, 14,
				color.RGBA{R: 255, G: 255, B: 255, A: 255}, 3.4, 28, 3, 0.1)

			g.player.VY = -7.5
			g.player.OnGround = false
		} else {
			if g.hurt() {
				return
			}
		}
	}

	moving := ebiten.IsKeyPressed(ebiten.KeyA) ||
		ebiten.IsKeyPressed(ebiten.KeyD) ||
		ebiten.IsKeyPressed(ebiten.KeyArrowLeft) ||
		ebiten.IsKeyPressed(ebiten.KeyArrowRight)
	jumping := g.player.VY < 0 && !g.player.OnGround
	falling := g.player.VY > 0 && !g.player.OnGround
	g.animation.Update(moving, jumping, falling)

	if ebiten.IsKeyPressed(ebiten.KeyA) ||
		ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		g.animation.Facing = -1
	} else if ebiten.IsKeyPressed(ebiten.KeyD) ||
		ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		g.animation.Facing = 1
	}

	// Trails behind every player projectile.
	for _, p := range g.world.Projectiles {
		if p.Active {
			g.particles.Trail(p.X+p.Width/2, p.Y+p.Height/2,
				graphics.ProjectileColor(p.Kind), 3.2, 14)
		}
	}

	if g.player.Y > screenHeight+120 {
		g.loseAttempt()
		return
	}

	if g.player.X >= g.world.EndX {
		if g.world.Level%levels.StagesPerWorld == 0 && !g.world.BossDefeated() {
			g.player.X = g.world.EndX - g.player.Width
			if g.messageFrames == 0 {
				g.showMessage("DEFEAT THE BOSS TO CONTINUE!")
			}
		} else {
			g.completeLevel()
			return
		}
	}

	g.camera.Follow(g.player.X, g.player.Y)
}

// handleEvents reacts to what happened inside the world this frame.
// It returns true if an attempt was lost.
func (g *Game) handleEvents() bool {
	events := g.world.Events
	g.world.Events = g.world.Events[:0]

	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	gold := color.RGBA{R: 255, G: 225, B: 120, A: 255}

	for _, ev := range events {
		switch ev.Kind {
		case world.EventEnemyHit, world.EventGhostHit:
			g.playSound("stomp")
			g.particles.Burst(ev.X, ev.Y, 8, white, 2.8, 20, 3, 0.05)

		case world.EventBossHit:
			g.playSound("stomp")
			g.shake = math.Max(g.shake, 6)
			g.particles.Burst(ev.X, ev.Y, 14, color.RGBA{R: 255, G: 200, B: 255, A: 255}, 3.6, 26, 3.5, 0.05)
			g.particles.Text(ev.X, ev.Y-40, itoa(ev.Value)+" LEFT", gold)

		case world.EventEnemyDefeated, world.EventGhostDefeated:
			g.score += ev.Value
			if ev.Kind == world.EventGhostDefeated {
				g.playSound("ghost")
			} else {
				g.playSound("stomp")
			}
			g.particles.Burst(ev.X, ev.Y, 22, color.RGBA{R: 190, G: 150, B: 255, A: 255}, 4, 34, 3.5, 0.02)
			g.particles.Text(ev.X, ev.Y-18, "+"+itoa(ev.Value), gold)

		case world.EventBossDefeated:
			g.score += ev.Value
			g.playSound("boss")
			g.shake = 40
			g.particles.Burst(ev.X, ev.Y, 70, color.RGBA{R: 255, G: 210, B: 90, A: 255}, 6.5, 60, 4.5, 0.06)
			g.particles.Burst(ev.X, ev.Y, 40, color.RGBA{R: 200, G: 120, B: 255, A: 255}, 5, 50, 4, 0.02)
			g.particles.Text(ev.X, ev.Y-30, "+"+itoa(ev.Value), gold)
			g.showMessage(world.BossName(g.world.Number) + " DEFEATED!")

		case world.EventBossSlam:
			g.playSound("slam")
			g.shake = math.Max(g.shake, 18)
			g.particles.Burst(ev.X, ev.Y, 24, color.RGBA{R: 210, G: 200, B: 220, A: 255}, 4, 30, 3.5, 0.1)

		case world.EventOrbFired:
			if math.Abs(ev.X-g.player.X) < 520 {
				g.playSound("orb")
			}

		case world.EventCheckpoint:
			g.playSound("checkpoint")
			g.showMessage("CHECKPOINT!")
			g.particles.Burst(ev.X, ev.Y-40, 24, color.RGBA{R: 90, G: 240, B: 140, A: 255}, 3.8, 40, 3, 0.03)

		case world.EventPowerup:
			g.applyPowerup(world.PowerupKind(ev.Value), ev.X, ev.Y)
		}
	}

	return false
}

func (g *Game) applyPowerup(kind world.PowerupKind, x, y float64) {
	switch kind {
	case world.PowerupShield:
		g.player.Shield = true
	case world.PowerupDoubleJump:
		g.player.DoubleJumpFrames = player.DoubleJumpDuration
	case world.PowerupSpeed:
		g.player.SpeedFrames = player.SpeedBoostDuration
	case world.PowerupLife:
		if g.attempts < g.attemptLimit()+2 {
			g.attempts++
		}
	}

	g.playSound("powerup")
	g.score += 25
	g.showMessage(world.PowerupName(kind))
	g.particles.Burst(x, y, 20, graphics.PowerupColor(kind), 3.6, 34, 3.2, 0.02)
}

func (g *Game) hudData() graphics.HUDData {
	info := g.levelInfo[g.world.Level-1]
	progressFraction := 0.0
	if g.world.EndX > 0 {
		progressFraction = g.player.X / g.world.EndX
	}

	d := graphics.HUDData{
		World:            g.world.Number,
		Level:            g.world.Level,
		TotalLevels:      maxLevel,
		WorldName:        info.Name,
		Attempts:         g.attempts,
		MaxAttempts:      g.attemptLimit(),
		Stars:            g.world.CollectedCount(),
		Score:            g.score,
		Combo:            g.combo,
		SaveError:        g.saveError,
		Weapon:           world.WeaponName(g.world.Number),
		Muted:            g.sound != nil && !g.sound.MusicEnabled(),
		Shield:           g.player.Shield,
		DoubleJumpFrames: g.player.DoubleJumpFrames,
		SpeedFrames:      g.player.SpeedFrames,
		Progress:         progressFraction,
		Difficulty:       g.difficultyLabel(),
	}

	if boss := g.world.ActiveBoss(); boss != nil &&
		math.Abs(boss.X-g.player.X) < 1000 {
		d.ShowBoss = true
		d.BossName = world.BossName(g.world.Number)
		d.BossHP = boss.Health
		d.BossMax = boss.MaxHealth
	}

	return d
}

func (g *Game) Draw(screen *ebiten.Image) {
	graphics.SetFrame(g.frame)

	if g.state == StateMenu {
		g.drawMenu(screen)
		g.drawInfoOverlay(screen)
		return
	}

	// Screen shake only moves the world, never the HUD.
	camX := g.camera.X
	if g.shake > 0 {
		camX += math.Sin(g.frame*2.7) * math.Min(g.shake, 14) * 0.5
	}

	if g.background != nil {
		g.background.Draw(screen, camX, g.world.Number)
	} else {
		screen.Fill(color.RGBA{R: 166, G: 218, B: 245, A: 255})
	}

	for _, p := range g.world.Platforms {
		graphics.DrawPlatform(screen, p, camX, g.world.Number)
	}

	graphics.DrawCheckpoint(screen, g.world.Checkpoint, camX)

	for _, h := range g.world.Hazards {
		graphics.DrawHazard(screen, h, camX, g.world.Frame)
	}

	for _, c := range g.world.Collectibles {
		graphics.DrawCollectible(screen, c, camX)
	}

	for _, pu := range g.world.Powerups {
		graphics.DrawPowerup(screen, pu, camX)
	}

	graphics.DrawGoal(screen, g.world, camX, maxLevel)

	for _, e := range g.world.Enemies {
		graphics.DrawEnemy(screen, e, camX)
	}

	for _, projectile := range g.world.Projectiles {
		graphics.DrawProjectile(screen, projectile, camX)
	}
	for _, shot := range g.world.EnemyShots {
		graphics.DrawProjectile(screen, shot, camX)
	}

	// The penguin blinks while invulnerable.
	if g.player.Invulnerable == 0 || int(g.frame)%6 < 3 {
		graphics.DrawPenguin(screen,
			float32(g.player.X-camX),
			float32(g.player.Y),
			&g.animation)
	}
	if g.player.Shield {
		graphics.DrawShieldAura(screen, g.player.X-camX, g.player.Y)
	}

	g.particles.Draw(screen, camX)

	graphics.DrawWorldOverlay(screen, g.world.Number,
		(g.world.Level-1)%levels.StagesPerWorld,
		g.player.X-camX+15, g.player.Y+19, g.frame)

	graphics.DrawDamageFlash(screen, g.damageFlash)
	graphics.DrawHUD(screen, g.hudData())

	if g.world.Number == 9 && g.world.GasFrames > 0 {
		graphics.DrawTextCentered(screen, "VOLCANIC GAS: SLOW MOVEMENT",
			480, 108, 1, color.RGBA{R: 255, G: 200, B: 120, A: 255})
	}

	if g.message != "" {
		a := math.Min(1, float64(g.messageFrames)/25)
		graphics.DrawTextCentered(screen, g.message, 480, 124, 2,
			graphics.Fade(color.RGBA{R: 255, G: 245, B: 200, A: 255}, a))
	}

	if g.state == StatePlaying && !g.tutorial && g.introFrames > 0 {
		g.drawIntro(screen)
	}

	if g.infoPage != "" {
		graphics.DrawInfo(screen, g.infoPage)
		return
	}

	accent := color.RGBA{R: 90, G: 200, B: 255, A: 255}

	switch g.state {
	case StatePaused:
		graphics.DrawBanner(screen, "PAUSED", []string{
			"Mode: " + g.difficultyLabel() + "   Attempts: " + itoa(g.attempts),
			"1: Easy   2: Normal   3: Hard   M: Music",
			"N: New Game   Q: Back to menu   H: Help",
		}, "P / ENTER: Resume", accent)

	case StateLevelComplete:
		graphics.DrawBanner(screen, "LEVEL COMPLETE!", []string{
			"Stars: " + itoa(g.world.CollectedCount()) + "/" + itoa(len(g.world.Collectibles)) +
				"     Score: " + itoa(g.score),
		}, "Press ENTER to continue", color.RGBA{R: 90, G: 235, B: 140, A: 255})

	case StateGameOver:
		graphics.DrawBanner(screen, "NO ATTEMPTS LEFT", []string{
			"Difficulty: " + g.difficultyLabel(),
			"Checkpoints keep your progress inside a level.",
		}, "ENTER: retry this level   N: new game", color.RGBA{R: 255, G: 90, B: 110, A: 255})

	case StateGameWon:
		graphics.DrawBanner(screen, "CONGRATULATIONS!", []string{
			"You beat the Core Guardian and finished HELWAN PENGUIN!",
			"All " + itoa(maxLevel) + " levels complete.   Final score: " + itoa(g.score),
		}, "Press ENTER", color.RGBA{R: 255, G: 215, B: 90, A: 255})

	default:
		if g.introFrames > introLength-120 {
			graphics.DrawControls(screen)
		}
	}

	if g.tutorial {
		title, lines := tutorialFor(g.tutorialWorld)
		graphics.DrawBanner(screen, title, lines, "ENTER to start",
			color.RGBA{R: 255, G: 200, B: 90, A: 255})
	}
}

// drawIntro shows the world and level name when a level begins.
func (g *Game) drawIntro(screen *ebiten.Image) {
	a := math.Min(1, float64(g.introFrames)/40)
	if g.introFrames > introLength-20 {
		a = float64(introLength-g.introFrames) / 20
	}

	info := g.levelInfo[g.world.Level-1]
	stage := (g.world.Level-1)%levels.StagesPerWorld + 1

	white := graphics.Fade(color.RGBA{R: 255, G: 255, B: 255, A: 255}, a)
	cyan := graphics.Fade(color.RGBA{R: 120, G: 220, B: 255, A: 255}, a)

	graphics.DrawTextCentered(screen, "WORLD "+itoa(g.world.Number)+"-"+itoa(stage), 480, 170, 2, cyan)
	graphics.DrawTextCentered(screen, info.Name, 480, 200, 4, white)
	if stage == levels.StagesPerWorld {
		graphics.DrawTextCentered(screen, "BOSS: "+world.BossName(g.world.Number), 480, 262, 2,
			graphics.Fade(color.RGBA{R: 255, G: 110, B: 130, A: 255}, a))
	}
}

func (g *Game) drawMenu(screen *ebiten.Image) {
	menuWorld := g.menuWorld()
	if g.background != nil {
		g.background.Draw(screen, g.frame*0.7, menuWorld)
	}
	info := g.levelInfo[g.menuLevel-1]
	graphics.DrawTitle(screen, graphics.TitleData{
		Level:            g.menuLevel,
		Unlocked:         g.save.UnlockedLevel,
		TotalLevels:      maxLevel,
		WorldName:        info.Name,
		WorldDescription: info.Description,
		World:            menuWorld,
		Difficulty:       g.difficultyLabel(),
		Stars:            g.save.TotalStars,
	}, &g.animation)
	g.animation.Update(true, false, false)
}

func (g *Game) drawInfoOverlay(screen *ebiten.Image) {
	if g.infoPage != "" {
		graphics.DrawInfo(screen, g.infoPage)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}
