package tests

import (
	"testing"

	"github.com/helwan-linux/helwan-penguin/internal/player"
	"github.com/helwan-linux/helwan-penguin/internal/world"
)

func TestEveryLevelBuilds(t *testing.T) {
	for level := 1; level <= world.TotalLevels; level++ {
		w := world.NewLevel(level)
		if len(w.Platforms) < 6 {
			t.Fatalf("level %d has too few platforms", level)
		}
		if w.EndX <= w.Platforms[0].X {
			t.Fatalf("level %d has no goal", level)
		}
		bossLevel := level%5 == 0
		hasBoss := false
		for _, e := range w.Enemies {
			if e.Boss {
				hasBoss = true
				if e.Health <= 0 || e.MaxHealth <= 0 {
					t.Fatalf("level %d boss has no health", level)
				}
			}
		}
		if bossLevel && !hasBoss {
			t.Fatalf("level %d should end with a boss", level)
		}
		if !bossLevel && hasBoss {
			t.Fatalf("level %d should not have a boss", level)
		}
		if w.Checkpoint.Enabled {
			cp := w.Platforms[w.Checkpoint.Platform]
			if cp.Kind != world.PlatformNormal {
				t.Fatalf("level %d: checkpoint platform must be solid", level)
			}
			for _, h := range w.Hazards {
				if h.X < cp.X+cp.W && h.X+h.W > cp.X && h.Y > cp.Y-60 && h.Y < cp.Y+5 {
					t.Fatalf("level %d: hazard on the checkpoint platform", level)
				}
			}
			for _, e := range w.Enemies {
				if !e.Boss && e.StartX > cp.X && e.StartX < cp.X+cp.W {
					t.Fatalf("level %d: enemy on the checkpoint platform", level)
				}
			}
		}
		// The simulation must run without panicking.
		pl := player.New(55, w.Platforms[0].Y-38)
		for i := 0; i < 600; i++ {
			w.Update(&pl)
		}
	}
}

func TestNewWorldsUseNewGhostFamilies(t *testing.T) {
	seen := map[world.GhostKind]bool{}
	for level := 46; level <= 60; level++ {
		w := world.NewLevel(level)
		for _, e := range w.Enemies {
			if !e.Ghost {
				t.Fatalf("level %d: worlds 10-12 contain only ghosts", level)
			}
			seen[e.GhostKind] = true
		}
	}
	for _, kind := range []world.GhostKind{world.GhostClassic, world.GhostShy,
		world.GhostBlinker, world.GhostShooter, world.GhostBoss} {
		if !seen[kind] {
			t.Errorf("ghost kind %d never appears in worlds 10-12", kind)
		}
	}
}

func TestShyGhostFreezesWhenWatched(t *testing.T) {
	w := world.NewLevel(46) // first level of Haunted Mansion
	var idx = -1
	for i, e := range w.Enemies {
		if e.GhostKind == world.GhostShy {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("no shy ghost in level 46")
	}
	ghost := w.Enemies[idx]

	// Player stands to the left of the ghost.
	pl := player.New(ghost.X-150, ghost.Y)

	// Facing the ghost: it must not move.
	w.PlayerFacing = 1
	before := w.Enemies[idx].X
	for i := 0; i < 60; i++ {
		w.Update(&pl)
	}
	if w.Enemies[idx].X != before {
		t.Fatalf("watched ghost moved from %.1f to %.1f", before, w.Enemies[idx].X)
	}
	if !w.Enemies[idx].Frozen {
		t.Fatal("watched ghost should be frozen")
	}

	// Looking away: it chases.
	w.PlayerFacing = -1
	for i := 0; i < 60; i++ {
		w.Update(&pl)
	}
	if w.Enemies[idx].X >= before {
		t.Fatalf("unwatched ghost should approach the player (%.1f -> %.1f)", before, w.Enemies[idx].X)
	}
}

func TestShooterFiresAndOrbsHurt(t *testing.T) {
	w := world.NewLevel(49)
	var shooter *world.Enemy
	for i := range w.Enemies {
		if w.Enemies[i].GhostKind == world.GhostShooter {
			shooter = &w.Enemies[i]
			break
		}
	}
	if shooter == nil {
		t.Fatal("level 49 should contain a shooter ghost")
	}

	pl := player.New(shooter.X-200, shooter.BaseY+120)
	for i := 0; i < 400 && len(w.EnemyShots) == 0; i++ {
		w.Update(&pl)
	}
	if len(w.EnemyShots) == 0 {
		t.Fatal("shooter never fired")
	}

	shot := w.EnemyShots[0]
	if !w.ShotHitsPlayer(shot.X, shot.Y, 4, 4) {
		t.Fatal("orb should hit something at its own position")
	}
	if w.ShotHitsPlayer(shot.X, shot.Y, 4, 4) {
		t.Fatal("a consumed orb must not hit twice")
	}
}

func TestBossTakesDamageAndDies(t *testing.T) {
	w := world.NewLevel(50)
	boss := w.ActiveBoss()
	if boss == nil {
		t.Fatal("level 50 needs a boss")
	}
	if boss.MaxHealth < 8 {
		t.Fatalf("boss too weak: %d", boss.MaxHealth)
	}
	pl := player.New(0, 0)

	var bi int
	for i := range w.Enemies {
		if w.Enemies[i].Boss {
			bi = i
		}
	}

	defeated := false
	for step := 0; step < 4000 && !defeated; step++ {
		w.Update(&pl)
		e := &w.Enemies[bi]
		if e.Active && e.Invuln == 0 {
			// Fire a shot straight into the boss.
			w.Projectiles = append(w.Projectiles, world.Projectile{
				X: e.X + 2, Y: e.Y + 4, Width: 18, Height: 10, VX: 0, Active: true, Life: 10,
			})
		}
		for _, ev := range w.Events {
			if ev.Kind == world.EventBossDefeated {
				defeated = true
			}
		}
		w.Events = w.Events[:0]
	}
	if !defeated {
		t.Fatal("boss never died")
	}
	if !w.BossDefeated() {
		t.Fatal("BossDefeated should report true")
	}
}

func TestPowerupsCheckpointAndRespawn(t *testing.T) {
	w := world.NewLevel(7)
	if len(w.Powerups) == 0 {
		t.Fatal("level 7 should contain power-ups")
	}
	if !w.Checkpoint.Enabled {
		t.Fatal("level 7 should have a checkpoint")
	}

	pu := w.Powerups[0]
	pl := player.New(pu.X-15, pu.Y-19)
	w.ResolvePlayer(&pl)

	got := false
	for _, ev := range w.Events {
		if ev.Kind == world.EventPowerup {
			got = true
		}
	}
	if !got || !w.Powerups[0].Taken {
		t.Fatal("power-up was not collected")
	}

	fresh := world.NewLevel(7)
	x, _, at := fresh.RespawnPoint()
	if at || x != 55 {
		t.Fatal("before the checkpoint the player restarts at the beginning")
	}

	pl = player.New(w.Checkpoint.X, w.Checkpoint.Y-38)
	w.ResolvePlayer(&pl)
	_, y, at := w.RespawnPoint()
	if !at || y != w.Checkpoint.Y-38 {
		t.Fatal("after the checkpoint the player restarts on it")
	}
}

func TestEveryWorldHasAWeapon(t *testing.T) {
	for n := 1; n <= 12; n++ {
		if world.WeaponName(n) == "" || world.BossName(n) == "" {
			t.Fatalf("world %d lacks a weapon or boss name", n)
		}
		w := world.NewLevel((n-1)*5 + 2)
		if !w.FireProjectile(10, 10, 1) || len(w.Projectiles) != 1 {
			t.Fatalf("world %d cannot fire", n)
		}
	}
}
