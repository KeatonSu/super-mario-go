package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/KeatonSu/super-mario-go/internal/asset"
)

type PowerUpKind string

const (
	PowerUpMushroom PowerUpKind = "mushroom"
	PowerUpFlower   PowerUpKind = "flower"
	PowerUpStar     PowerUpKind = "star"
	PowerUpOneUp    PowerUpKind = "oneup"
)

// PowerUp represents an emerging and moving/bouncing collectible item.
type PowerUp struct {
	Kind      PowerUpKind
	X, Y      float64
	VX, VY    float64
	W, H      float64
	Emerging  bool
	TargetY   float64
	Collected bool
}

func NewPowerUp(kind PowerUpKind, blockX, blockY float64) *PowerUp {
	return &PowerUp{
		Kind:     kind,
		X:        blockX,
		Y:        blockY,
		W:        16,
		H:        16,
		Emerging: true,
		TargetY:  blockY - 16,
	}
}

func (p *PowerUp) Bounds() Rect {
	return Rect{X: p.X + 1, Y: p.Y + 1, W: p.W - 2, H: p.H - 2}
}

func (p *PowerUp) Update(w *World) {
	if p.Collected {
		return
	}
	if p.Emerging {
		p.Y -= 0.55
		if p.Y <= p.TargetY {
			p.Y = p.TargetY
			p.Emerging = false
			switch p.Kind {
			case PowerUpMushroom, PowerUpOneUp:
				p.VX = 1.15
			case PowerUpStar:
				p.VX = 1.5
				p.VY = -3.8
			case PowerUpFlower:
				p.VX = 0
			}
		}
		return
	}

	if p.Kind == PowerUpFlower {
		return
	}

	// Horizontal movement with wall reversal.
	p.X += p.VX
	if hit, tileRect := w.CollidesSolid(p.Bounds()); hit {
		if p.VX > 0 {
			p.X = tileRect.X - p.W + 1
		} else {
			p.X = tileRect.X + tileRect.W - 1
		}
		p.VX = -p.VX
	}

	// Vertical movement with gravity (and bouncing for Star).
	p.VY += 0.28
	if p.VY > 5.5 {
		p.VY = 5.5
	}
	p.Y += p.VY
	if hit, tileRect := w.CollidesSolid(p.Bounds()); hit {
		if p.VY > 0 {
			p.Y = tileRect.Y - p.H + 1
			if p.Kind == PowerUpStar {
				p.VY = -4.6
			} else {
				p.VY = 0
			}
		} else {
			p.Y = tileRect.Y + tileRect.H - 1
			p.VY = 0
		}
	}

	if p.Y > float64(ScreenHeight)+48 {
		p.Collected = true
	}
}

func (p *PowerUp) Draw(screen *ebiten.Image, assets *asset.Manager, camX float64, tick int) {
	if p.Collected {
		return
	}
	var key string
	switch p.Kind {
	case PowerUpMushroom:
		key = "mushroom"
	case PowerUpFlower:
		key = "fireFlower"
	case PowerUpStar:
		key = "star"
	case PowerUpOneUp:
		key = "oneUp"
	}
	img := assets.Get(key)
	if img == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(p.X-camX, p.Y)
	if p.Kind == PowerUpStar && (tick/4)%2 == 0 {
		op.ColorScale.Scale(1.2, 1.15, 0.85, 1)
	}
	screen.DrawImage(img, op)
}

// Fireball is thrown by Fire Mario, bouncing along floors and defeating enemies.
type Fireball struct {
	X, Y   float64
	VX, VY float64
	Alive  bool
	Age    int
}

func NewFireball(x, y float64, facingRight bool) *Fireball {
	vx := 4.4
	if !facingRight {
		vx = -4.4
	}
	return &Fireball{
		X:     x,
		Y:     y,
		VX:    vx,
		VY:    1.2,
		Alive: true,
	}
}

func (f *Fireball) Bounds() Rect {
	return Rect{X: f.X, Y: f.Y, W: 8, H: 8}
}

func (f *Fireball) Update(w *World) {
	if !f.Alive {
		return
	}
	f.Age++
	if f.Age > 180 {
		f.Alive = false
		return
	}

	// Horizontal step.
	f.X += f.VX
	if hit, _ := w.CollidesSolid(f.Bounds()); hit {
		f.Alive = false
		return
	}

	// Vertical step with bounce.
	f.VY += 0.34
	if f.VY > 5.0 {
		f.VY = 5.0
	}
	f.Y += f.VY
	if hit, tileRect := w.CollidesSolid(f.Bounds()); hit {
		if f.VY > 0 {
			f.Y = tileRect.Y - 8
			f.VY = -3.8
		} else {
			f.Alive = false
			return
		}
	}

	// Offscreen cull.
	if f.Y > float64(ScreenHeight)+32 || f.X < w.Camera.X-32 || f.X > w.Camera.X+float64(ScreenWidth)+32 {
		f.Alive = false
	}
}

func (f *Fireball) Draw(screen *ebiten.Image, camX float64, tick int) {
	if !f.Alive {
		return
	}
	cx := float32(f.X - camX + 4)
	cy := float32(f.Y + 4)
	outer := color.RGBA{R: 255, G: 96, B: 20, A: 255}
	inner := color.RGBA{R: 255, G: 235, B: 90, A: 255}
	if (tick/3)%2 == 1 {
		outer, inner = inner, outer
	}
	vector.FillCircle(screen, cx, cy, 4, outer, false)
	vector.FillCircle(screen, cx, cy, 2, inner, false)
}

// CoinPop is the visual coin popping out of a hit question block.
type CoinPop struct {
	X, Y  float64
	VY    float64
	Timer int
}

func NewCoinPop(x, y float64) *CoinPop {
	return &CoinPop{X: x, Y: y - 12, VY: -4.2, Timer: 26}
}

func (c *CoinPop) Update() bool {
	c.Y += c.VY
	c.VY += 0.30
	c.Timer--
	return c.Timer > 0
}

func (c *CoinPop) Draw(screen *ebiten.Image, assets *asset.Manager, camX float64) {
	img := assets.Get("coin1")
	if img == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(c.X-camX, c.Y)
	screen.DrawImage(img, op)
}

// BrickDebris represents one of four flying brick shards when Super/Fire Mario smashes a brick.
type BrickDebris struct {
	X, Y   float64
	VX, VY float64
	Color  color.RGBA
	Timer  int
}

func SpawnBrickDebris(x, y float64, underground bool) []BrickDebris {
	col := color.RGBA{R: 200, G: 76, B: 12, A: 255}
	if underground {
		col = color.RGBA{R: 56, G: 132, B: 168, A: 255}
	}
	return []BrickDebris{
		{X: x + 2, Y: y + 2, VX: -1.8, VY: -5.2, Color: col, Timer: 45},
		{X: x + 10, Y: y + 2, VX: 1.8, VY: -5.2, Color: col, Timer: 45},
		{X: x + 2, Y: y + 10, VX: -1.3, VY: -3.5, Color: col, Timer: 45},
		{X: x + 10, Y: y + 10, VX: 1.3, VY: -3.5, Color: col, Timer: 45},
	}
}

func (d *BrickDebris) Update() bool {
	d.X += d.VX
	d.Y += d.VY
	d.VY += 0.30
	d.Timer--
	return d.Timer > 0 && d.Y < float64(ScreenHeight)+32
}

func (d *BrickDebris) Draw(screen *ebiten.Image, camX float64) {
	vector.FillRect(screen, float32(d.X-camX), float32(d.Y), 6, 6, d.Color, false)
	vector.FillRect(screen, float32(d.X-camX+1), float32(d.Y+1), 4, 2, color.RGBA{R: 255, G: 210, B: 160, A: 180}, false)
}

// FloatingScore shows rising score popups (e.g., 200, 1000, 1UP) using pixel digits.
type FloatingScore struct {
	X, Y  float64
	Value int
	OneUp bool
	Timer int
}

func (fs *FloatingScore) Update() bool {
	fs.Y -= 0.55
	fs.Timer--
	return fs.Timer > 0
}
