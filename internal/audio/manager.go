package audio

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"

	"github.com/KeatonSu/super-mario-go/assets"
)

const SampleRate = 44100

// Manager separates looping BGM playback from polyphonic SFX playback.
type Manager struct {
	ctx        *audio.Context
	pcmCache   map[string][]byte
	bgmPlayer  *audio.Player
	currentBGM string
	muted      bool
	bgmVolume  float64
	sfxVolume  float64
}

// NewManager decodes all embedded OGG Vorbis clips into PCM buffers at startup.
func NewManager() (*Manager, error) {
	ctx := audio.CurrentContext()
	if ctx == nil {
		ctx = audio.NewContext(SampleRate)
	}

	m := &Manager{
		ctx:       ctx,
		pcmCache:  make(map[string][]byte),
		bgmVolume: 0.45,
		sfxVolume: 0.75,
	}

	entries, err := fs.ReadDir(assets.FS, "sounds")
	if err != nil {
		return nil, fmt.Errorf("read embedded sounds dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".ogg") {
			continue
		}
		raw, err := assets.FS.ReadFile("sounds/" + entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read sound %s: %w", entry.Name(), err)
		}
		stream, err := vorbis.DecodeWithSampleRate(SampleRate, bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("decode ogg %s: %w", entry.Name(), err)
		}
		pcm, err := io.ReadAll(stream)
		if err != nil {
			return nil, fmt.Errorf("read pcm %s: %w", entry.Name(), err)
		}
		key := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		m.pcmCache[key] = pcm
	}

	return m, nil
}

// PlayBGM starts or switches the looping background track ("bgm", "bgm2").
func (m *Manager) PlayBGM(name string) {
	if m == nil {
		return
	}
	if m.currentBGM == name && m.bgmPlayer != nil && m.bgmPlayer.IsPlaying() {
		return
	}
	m.StopBGM()

	pcm, ok := m.pcmCache[name]
	if !ok || len(pcm) == 0 {
		return
	}

	loop := audio.NewInfiniteLoop(bytes.NewReader(pcm), int64(len(pcm)))
	p, err := m.ctx.NewPlayer(loop)
	if err != nil {
		return
	}
	if m.muted {
		p.SetVolume(0)
	} else {
		p.SetVolume(m.bgmVolume)
	}
	p.Play()
	m.bgmPlayer = p
	m.currentBGM = name
}

// StopBGM cleanly halts and closes the active BGM player.
func (m *Manager) StopBGM() {
	if m == nil {
		return
	}
	if m.bgmPlayer != nil {
		m.bgmPlayer.Pause()
		_ = m.bgmPlayer.Close()
		m.bgmPlayer = nil
	}
	m.currentBGM = ""
}

// PlaySFX plays a one-shot sound effect concurrently without interrupting BGM.
func (m *Manager) PlaySFX(name string) {
	if m == nil || m.muted {
		return
	}
	pcm, ok := m.pcmCache[name]
	if !ok || len(pcm) == 0 {
		return
	}
	p := m.ctx.NewPlayerFromBytes(pcm)
	p.SetVolume(m.sfxVolume)
	p.Play()
}

// ToggleMute toggles audio muting for both BGM and SFX.
func (m *Manager) ToggleMute() bool {
	if m == nil {
		return false
	}
	m.muted = !m.muted
	if m.bgmPlayer != nil {
		if m.muted {
			m.bgmPlayer.SetVolume(0)
		} else {
			m.bgmPlayer.SetVolume(m.bgmVolume)
		}
	}
	return m.muted
}

// IsMuted reports whether audio is currently muted.
func (m *Manager) IsMuted() bool {
	if m == nil {
		return true
	}
	return m.muted
}
