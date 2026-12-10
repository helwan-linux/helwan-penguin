package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// Plays every level for a while with no input. This catches crashes in the
// update and draw code of every world, enemy kind and boss.
func TestEveryLevelRunsAndDraws(t *testing.T) {
	g := New()
	screen := ebiten.NewImage(screenWidth, screenHeight)

	for level := 1; level <= maxLevel; level++ {
		g.startLevel(level)
		g.tutorial = false
		for i := 0; i < 900; i++ {
			if err := g.Update(); err != nil {
				t.Fatalf("level %d: %v", level, err)
			}
			if i%30 == 0 {
				g.Draw(screen)
			}
			if g.state == StateGameOver {
				g.startLevel(level)
				g.tutorial = false
			}
		}
	}
}

func TestMenuAndTutorialsDraw(t *testing.T) {
	g := New()
	screen := ebiten.NewImage(screenWidth, screenHeight)
	for i := 0; i < 120; i++ {
		_ = g.Update()
		g.Draw(screen)
	}
	for w := 1; w <= 12; w++ {
		if title, lines := tutorialFor(w); title != "" && len(lines) == 0 {
			t.Fatalf("world %d tutorial has no text", w)
		}
	}
	g.openInfo("help")
	g.Draw(screen)
	g.openInfo("about")
	g.Draw(screen)
}
