package asset

import (
	"fmt"
	"image"
	_ "image/png"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/KeatonSu/super-mario-go/assets"
)

// Manager preloads and caches all PNG sprites into GPU-backed ebiten.Images.
type Manager struct {
	images map[string]*ebiten.Image
}

// NewManager loads every PNG in assets/images once at startup (eliminating per-frame disk I/O).
func NewManager() (*Manager, error) {
	m := &Manager{
		images: make(map[string]*ebiten.Image),
	}

	entries, err := fs.ReadDir(assets.FS, "images")
	if err != nil {
		return nil, fmt.Errorf("read embedded images dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".png") {
			continue
		}
		f, err := assets.FS.Open("images/" + entry.Name())
		if err != nil {
			return nil, fmt.Errorf("open image %s: %w", entry.Name(), err)
		}
		img, _, err := image.Decode(f)
		_ = f.Close()
		if err != nil {
			return nil, fmt.Errorf("decode image %s: %w", entry.Name(), err)
		}

		key := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		m.images[key] = ebiten.NewImageFromImage(img)
	}

	return m, nil
}

// Get returns a cached sprite by base filename (without .png extension).
func (m *Manager) Get(name string) *ebiten.Image {
	if m == nil {
		return nil
	}
	return m.images[name]
}

// MustGet returns the cached sprite or nil if unavailable.
func (m *Manager) Digit(n int) *ebiten.Image {
	if n < 0 || n > 9 {
		n = 0
	}
	return m.Get(fmt.Sprintf("%d", n))
}
