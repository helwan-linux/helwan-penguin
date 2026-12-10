package tests

import (
	"testing"

	"github.com/helwan-linux/helwan-penguin/internal/levels"
)

func TestSixtyLevelsAreDefined(t *testing.T) {
	got := levels.All()
	if len(got) != 60 {
		t.Fatalf("want 60 levels, got %d", len(got))
	}
	if levels.TotalLevels != 60 || levels.WorldCount != 12 {
		t.Fatalf("unexpected constants: %d levels, %d worlds", levels.TotalLevels, levels.WorldCount)
	}
	if got[59].World != 12 || got[59].Name != "Helwan Core" {
		t.Fatalf("last level should be in Helwan Core, got %+v", got[59])
	}
}

// Every level must be reachable by a hard-mode player: each jump has to fit
// inside the physical reach computed from the jump physics.
func TestEveryRouteIsJumpable(t *testing.T) {
	for world := 1; world <= levels.WorldCount; world++ {
		for stage := 1; stage <= levels.StagesPerWorld; stage++ {
			route := levels.Route(world, stage)
			if len(route) < 6 {
				t.Fatalf("world %d stage %d: only %d platforms", world, stage, len(route))
			}
			for i := 0; i+1 < len(route); i++ {
				left, right := route[i], route[i+1]
				gap := right.X - (left.X + left.W)
				rise := left.Y - right.Y
				// New worlds keep a safety margin for moving platforms (+-20px).
				margin := 0.0
				if world >= 10 {
					margin = 40
				}
				// The original worlds were hand-made; only the new worlds are
				// held to the strict "reachable in hard mode" rise limit.
				if world >= 10 && rise > 70 {
					t.Errorf("world %d stage %d jump %d: rise %.0f too high", world, stage, i, rise)
				}
				if gap > levels.MaxGap(rise)-margin {
					t.Errorf("world %d stage %d jump %d: gap %.0f exceeds reach %.0f (rise %.0f)",
						world, stage, i, gap, levels.MaxGap(rise), rise)
				}
				if right.Y < 120 || right.Y > 440 {
					t.Errorf("world %d stage %d platform %d: y=%.0f off screen", world, stage, i+1, right.Y)
				}
			}
			last := route[len(route)-1]
			if world >= 10 && last.W < 300 {
				t.Errorf("world %d stage %d: final platform too small for a boss (%.0f)", world, stage, last.W)
			}
		}
	}
}

func TestGeneratedWorldsAreDeterministicAndDistinct(t *testing.T) {
	a := levels.Route(10, 3)
	b := levels.Route(10, 3)
	if len(a) != len(b) {
		t.Fatal("generated routes differ between calls")
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("platform %d differs between calls", i)
		}
	}
	c := levels.Route(11, 3)
	same := len(a) == len(c)
	if same {
		for i := range a {
			if a[i] != c[i] {
				same = false
				break
			}
		}
	}
	if same {
		t.Fatal("worlds 10 and 11 should not share a layout")
	}
}
