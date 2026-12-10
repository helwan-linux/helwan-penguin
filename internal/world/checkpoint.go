package world

// Checkpoint is a flag in the middle of a level. After the player loses an
// attempt they restart here instead of at the beginning of the level.
type Checkpoint struct {
	X, Y     float64 // X is the flag position, Y the platform surface.
	Active   bool
	Enabled  bool
	Platform int
}
