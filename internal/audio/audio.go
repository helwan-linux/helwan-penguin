package audio

import (
	"bytes"
	"embed"
	"io/fs"

	ebitenaudio "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

//go:embed *.wav
var soundFiles embed.FS

const (
	effectVolume = 0.45
	musicVolume  = 0.28
)

var effectNames = []string{
	"jump", "collect", "hit", "stomp", "boss", "win", "level",
	"shoot", "water", "powerup", "shield", "airjump", "ghost",
	"slam", "orb", "checkpoint", "select",
}

// Manager owns the built-in sound effects and the music loops; no external
// sound files or services are needed.
type Manager struct {
	context *ebitenaudio.Context
	players map[string]*ebitenaudio.Player

	music        *ebitenaudio.Player
	musicName    string
	musicEnabled bool
}

func NewManager() *Manager {
	m := &Manager{
		context:      ebitenaudio.NewContext(44100),
		players:      make(map[string]*ebitenaudio.Player),
		musicEnabled: true,
	}
	for _, name := range effectNames {
		data, err := fs.ReadFile(soundFiles, name+".wav")
		if err != nil {
			continue
		}
		stream, err := wav.DecodeWithSampleRate(m.context.SampleRate(), bytes.NewReader(data))
		if err != nil {
			continue
		}
		player, err := ebitenaudio.NewPlayer(m.context, stream)
		if err != nil {
			continue
		}
		player.SetVolume(effectVolume)
		m.players[name] = player
	}
	return m
}

func (m *Manager) Play(name string) {
	if m == nil {
		return
	}
	p := m.players[name]
	if p == nil {
		return
	}
	if p.IsPlaying() {
		p.Pause()
	}
	if err := p.Rewind(); err != nil {
		return
	}
	p.Play()
}

// PlayMusic starts the looping track with the given name (for example
// "world3" or "menu"). Asking for the track that is already playing does
// nothing. Missing tracks are ignored.
func (m *Manager) PlayMusic(name string) {
	if m == nil || name == m.musicName {
		return
	}

	if m.music != nil {
		m.music.Pause()
		_ = m.music.Close()
		m.music = nil
	}
	m.musicName = name

	data, err := fs.ReadFile(soundFiles, "music_"+name+".wav")
	if err != nil {
		return
	}
	stream, err := wav.DecodeWithSampleRate(m.context.SampleRate(), bytes.NewReader(data))
	if err != nil {
		return
	}
	loop := ebitenaudio.NewInfiniteLoop(stream, stream.Length())
	player, err := ebitenaudio.NewPlayer(m.context, loop)
	if err != nil {
		return
	}
	player.SetVolume(musicVolume)
	m.music = player
	if m.musicEnabled {
		player.Play()
	}
}

// ToggleMusic switches the music on or off and reports whether it is on.
func (m *Manager) ToggleMusic() bool {
	if m == nil {
		return false
	}
	m.musicEnabled = !m.musicEnabled
	if m.music != nil {
		if m.musicEnabled {
			m.music.Play()
		} else {
			m.music.Pause()
		}
	}
	return m.musicEnabled
}

// MusicEnabled reports whether the music is switched on.
func (m *Manager) MusicEnabled() bool {
	return m != nil && m.musicEnabled
}
