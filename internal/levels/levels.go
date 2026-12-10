package levels

const (
	// WorldCount is the number of worlds in the game.
	WorldCount = 12
	// StagesPerWorld is the number of levels in each world; the last one is a boss.
	StagesPerWorld = 5
	// TotalLevels is the total number of levels in the game.
	TotalLevels = WorldCount * StagesPerWorld
)

type LevelInfo struct {
	Number      int
	World       int
	Name        string
	Description string
}

type PlatformSpec struct {
	X float64
	Y float64
	W float64
}

func All() []LevelInfo {
	worlds := []struct {
		name        string
		description string
	}{
		{"Snowy Beginnings", "Snow and frozen ground"},
		{"Frozen Peaks", "High icy mountains"},
		{"Wild Jungle", "Dangerous jungle paths"},
		{"Lost Desert", "Ancient ruins and hot dunes"},
		{"Sky Islands", "Floating islands above the clouds"},
		{"Shadow Castle", "Dark halls and deadly traps"},
		{"Crystal Dimension", "The final crystal world"},
		{"Shadow Realm", "Invisible ghosts and dark magic"},
		{"Volcanic Fury", "Lava, falling rocks and volcanic eruptions"},
		{"Haunted Mansion", "Shy ghosts, blinking phantoms and spirit shooters"},
		{"Drowned Abyss", "Floaty deep-sea gravity, glowing currents and sea spirits"},
		{"Helwan Core", "The final fortress: every ghost, every trap, one last boss"},
	}

	result := make([]LevelInfo, 0, TotalLevels)

	for world := 1; world <= WorldCount; world++ {
		for stage := 1; stage <= StagesPerWorld; stage++ {
			result = append(result, LevelInfo{
				Number:      (world-1)*5 + stage,
				World:       world,
				Name:        worlds[world-1].name,
				Description: worlds[world-1].description,
			})
		}
	}

	return result
}

func Route(worldNumber, stage int) []PlatformSpec {
	if worldNumber < 1 {
		worldNumber = 1
	}
	if worldNumber > WorldCount {
		worldNumber = WorldCount
	}
	if stage < 1 {
		stage = 1
	}
	if stage > StagesPerWorld {
		stage = StagesPerWorld
	}

	var layouts [][]PlatformSpec

	switch worldNumber {
	case 1:
		layouts = world01Layouts()
	case 2:
		layouts = world02Layouts()
	case 3:
		layouts = world03Layouts()
	case 4:
		layouts = world04Layouts()
	case 5:
		layouts = world05Layouts()
	case 6:
		layouts = world06Layouts()
	case 7:
		layouts = world07Layouts()
	case 8:
		layouts = world08Layouts()
	case 9:
		layouts = world09Layouts()
	default:
		// Worlds 10-12 are generated from fixed seeds, so every player gets
		// the same levels, and the layouts are verified by the test-suite.
		return generateRoute(worldNumber, stage)
	}

	return append([]PlatformSpec(nil), layouts[stage-1]...)
}
