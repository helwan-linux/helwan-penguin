package tests

import (
	"testing"

	"github.com/helwan-linux/helwan-penguin/internal/player"
)

func TestNewPlayerHasExpectedBounds(t *testing.T) {
	p := player.New(10, 20)
	if p.X != 10 || p.Y != 20 || p.Width <= 0 || p.Height <= 0 {
		t.Fatalf("unexpected player: %+v", p)
	}
}

func TestPowerupsExpireAndClear(t *testing.T) {
	p := player.New(0, 0)
	p.DoubleJumpFrames = 2
	p.SpeedFrames = 2
	p.Shield = true
	p.Update()
	p.Update()
	p.Update()
	if p.DoubleJumpFrames != 0 || p.SpeedFrames != 0 {
		t.Fatalf("timed power-ups should expire: %+v", p)
	}
	p.ClearPowerups()
	if p.Shield {
		t.Fatal("ClearPowerups should drop the shield")
	}
}
