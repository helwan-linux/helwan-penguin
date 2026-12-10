# Helwan Penguin

An original 2D platform game built with Go and Ebitengine, targeting Linux and Windows.

**Helwan Penguin is currently under active development.** The game is playable, but some features are still being developed and tested. Feedback, bug reports, and suggestions are welcome and can help improve the game.

## What's in the game

- **60 levels in 12 worlds** (5 levels per world, the 5th is a boss fight).
  Worlds 10-12 are new: *Haunted Mansion*, *Drowned Abyss* and *Helwan Core*.
- **Ghost families**: classic blinking ghosts (worlds 8-9), plus the new
  *shy* ghosts (freeze while you look at them, chase you when you look away),
  *blinking* ghosts (vanish and return somewhere else, with a glowing warning),
  *shooter* ghosts (fire spirit orbs) and three giant **bosses with attack
  phases** (hover and shoot, telegraph, dive, stun, enrage).
- **A weapon in every world**: snowball, fireball, water, spirit bolt, bubble
  shot and plasma (`F` or `X`).
- **Power-ups**: Shield, Double Jump, Speed Boost and Extra Attempt.
- **Checkpoints** in the middle of every level, stomp **combos**, coyote time
  and jump buffering for a tighter feel.
- **Level select** on the title screen, an in-game world intro, tutorials,
  boss health bar, level progress bar.
- **Atmosphere**: a new background, platform style and ambient particles for
  every world, a spotlight darkness in the haunted worlds, particles, screen
  shake, and **chiptune music for every world** (all synthesised by
  `tools/genaudio.py`, no third-party audio).

## Requirements

- Go 1.23 or newer.
- Ebitengine dependencies, downloaded during the first build.

## Run

```sh
go mod tidy
go run ./cmd/helwan-penguin
```

## Build on Linux

```sh
go build -o helwan-penguin ./cmd/helwan-penguin
```

## Build on Windows PowerShell

```powershell
go build -o helwan-penguin.exe ./cmd/helwan-penguin
```

## Controls

- Move: Left/Right arrows or A/D.
- Jump: Space, Up, or W (press again in the air with Double Jump boots).
- Fire: F or X.
- Pause: P or Escape. Music on/off: M. Help: H. About: O.
- Menu: Left/Right choose a level, 1/2/3 difficulty, N new game, Enter play.
- Complete a level: reach the trophy (defeat the boss first on every 5th level).
- Quit: Escape in the menu.

## Graphics and Assets

All artwork is drawn directly in code. Sound effects and music are generated
by `python3 tools/genaudio.py` (needs numpy) and embedded into the binary.

## Tests

```sh
go test ./...
```

The tests check that every one of the 60 levels can be built and jumped, and
cover the ghost behaviours, bosses, power-ups, checkpoints and a no-input
playthrough of every level.

## Feedback and Bug Reports

Feedback is welcome! If you encounter a bug, find a gameplay issue, or have an idea that could improve Helwan Penguin, please report it through the project's GitHub Issues page.

Constructive feedback helps identify problems, improve gameplay, and make future releases better.

## Development Notice

This is an evolving project, and build and runtime testing should be performed on systems with the required Ebitengine dependencies available. Features and behavior may change as development continues.
