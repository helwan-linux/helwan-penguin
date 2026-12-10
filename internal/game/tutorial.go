package game

// tutorialFor returns the introduction card shown at the first level of a
// world. It returns an empty title for worlds without one.
func tutorialFor(worldNumber int) (string, []string) {
	switch worldNumber {
	case 1:
		return "WELCOME, PENGUIN!", []string{
			"Move: A/D or arrows   Jump: Space / Up   Fire: F or X",
			"Jump on enemies from above, grab stars, reach the trophy.",
			"Reach the green flag to save your progress inside a level.",
		}
	case 2:
		return "WORLD 2: POWER-UPS", []string{
			"Bubbles with symbols are power-ups:",
			"SHIELD blocks one hit   DOUBLE JUMP: jump again in the air",
			"SPEED BOOST runs faster   HEART gives an extra attempt",
		}
	case 8:
		return "WORLD 8: SHADOW REALM", []string{
			"Ghosts blink in and out. Never jump on a visible ghost!",
			"F / X: Fireball. Every ghost needs 3 hits.",
		}
	case 9:
		return "WORLD 9: VOLCANIC FURY", []string{
			"F / X: Water spray. Ghosts need 3 hits.",
			"Defeated ghosts turn into deadly green stones. Gas slows you down.",
		}
	case 10:
		return "WORLD 10: HAUNTED MANSION", []string{
			"It is dark in here. Shy ghosts FREEZE while you look at them",
			"and chase you when you look away. Shoot them: F / X.",
		}
	case 11:
		return "WORLD 11: DROWNED ABYSS", []string{
			"Gravity is floaty under water. Bubble jets lift you up.",
			"Blinking ghosts show a faint glow where they will return.",
		}
	case 12:
		return "WORLD 12: HELWAN CORE", []string{
			"The final fortress. Every ghost family guards the core.",
			"Beat the Core Guardian to win the game.",
		}
	}
	return "", nil
}
